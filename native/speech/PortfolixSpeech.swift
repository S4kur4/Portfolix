import Foundation
@preconcurrency import AVFoundation
@preconcurrency import Speech

// MARK: - Thread-Safe Snapshot State (polled from Go via purego C ABI)

private struct SpeechSnapshot: Encodable {
    var active: Bool
    var finishing: Bool
    var done: Bool
    var level: Float
    var seq: UInt64
    var text: String
    var error: String
}

private final class SpeechBridgeStore: @unchecked Sendable {
    static let shared = SpeechBridgeStore()

    private let lock = NSLock()
    private var snapshot = SpeechSnapshot(
        active: false,
        finishing: false,
        done: true,
        level: 0,
        seq: 0,
        text: "",
        error: ""
    )

    func resetForStart() {
        lock.lock()
        snapshot.active = true
        snapshot.finishing = false
        snapshot.done = false
        snapshot.level = 0
        snapshot.text = ""
        snapshot.error = ""
        snapshot.seq &+= 1
        lock.unlock()
    }

    func updateLevel(_ level: Float) {
        lock.lock()
        if snapshot.active && !snapshot.done {
            // Smooth attack / gentle release so waveform bars look organic
            let clamped = max(0, min(1, level))
            if clamped >= snapshot.level {
                snapshot.level = snapshot.level * 0.35 + clamped * 0.65
            } else {
                snapshot.level = snapshot.level * 0.72 + clamped * 0.28
            }
        }
        lock.unlock()
    }

    func updateText(_ text: String) {
        lock.lock()
        if !snapshot.done && snapshot.text != text {
            snapshot.text = text
            snapshot.seq &+= 1
        }
        lock.unlock()
    }

    func markFinishing() {
        lock.lock()
        if !snapshot.done {
            snapshot.active = false
            snapshot.finishing = true
            snapshot.level = 0
            snapshot.seq &+= 1
        }
        lock.unlock()
    }

    func finish(finalText: String? = nil, error: String? = nil) {
        lock.lock()
        if let finalText, !finalText.isEmpty {
            snapshot.text = finalText
        }
        if let error, !error.isEmpty {
            snapshot.error = error
        }
        snapshot.active = false
        snapshot.finishing = false
        snapshot.done = true
        snapshot.level = 0
        snapshot.seq &+= 1
        lock.unlock()
    }

    func encodeJSON() -> Data {
        lock.lock()
        let copy = snapshot
        lock.unlock()
        return (try? JSONEncoder().encode(copy)) ?? Data("{}".utf8)
    }
}

// MARK: - Modern macOS 26+ SpeechAnalyzer Session

@available(macOS 26.0, *)
private enum ModernSpeechError: Error {
    case unsupportedLocale
    case assetsUnavailable
    case noMicrophone
    case unsupportedAudioFormat
}

@available(macOS 26.0, *)
private final class ModernAudioSink: @unchecked Sendable {
    private final class SupplyFlag: @unchecked Sendable {
        var supplied = false
    }

    private let outputFormat: AVAudioFormat
    private let converter: AVAudioConverter?
    private let continuation: AsyncStream<AnalyzerInput>.Continuation?
    private var framesSinceLevel = 0

    init(
        inputFormat: AVAudioFormat,
        outputFormat: AVAudioFormat,
        continuation: AsyncStream<AnalyzerInput>.Continuation?
    ) throws {
        self.outputFormat = outputFormat
        self.continuation = continuation
        if inputFormat == outputFormat {
            self.converter = nil
        } else {
            guard let conv = AVAudioConverter(from: inputFormat, to: outputFormat) else {
                throw ModernSpeechError.unsupportedAudioFormat
            }
            self.converter = conv
        }
    }

    func installTap(on inputNode: AVAudioInputNode, format: AVAudioFormat) {
        inputNode.installTap(onBus: 0, bufferSize: 512, format: format) { [self] buffer, _ in
            self.handle(buffer)
        }
    }

    private func handle(_ buffer: AVAudioPCMBuffer) {
        emitLevel(from: buffer)
        guard let converter else {
            continuation?.yield(AnalyzerInput(buffer: buffer))
            return
        }
        let ratio = outputFormat.sampleRate / max(buffer.format.sampleRate, 1)
        let cap = AVAudioFrameCount(ceil(Double(buffer.frameLength) * ratio)) + 32
        guard let converted = AVAudioPCMBuffer(pcmFormat: outputFormat, frameCapacity: cap) else { return }
        let flag = SupplyFlag()
        var err: NSError?
        let status = converter.convert(to: converted, error: &err) { _, inStatus in
            guard !flag.supplied else {
                inStatus.pointee = .noDataNow
                return nil
            }
            flag.supplied = true
            inStatus.pointee = .haveData
            return buffer
        }
        guard err == nil, status != .error, converted.frameLength > 0 else { return }
        continuation?.yield(AnalyzerInput(buffer: converted))
    }

    private func emitLevel(from buffer: AVAudioPCMBuffer) {
        framesSinceLevel += Int(buffer.frameLength)
        let interval = max(1, Int(buffer.format.sampleRate / 30))
        guard framesSinceLevel >= interval, let ch = buffer.floatChannelData?[0] else { return }
        framesSinceLevel %= interval
        var sumSq: Float = 0
        let n = Int(buffer.frameLength)
        guard n > 0 else { return }
        for i in 0..<n {
            let s = ch[i]
            sumSq += s * s
        }
        let rms = sqrt(sumSq / Float(n))
        let normalized = max(0, min(1, (rms - 0.008) * 14.0))
        SpeechBridgeStore.shared.updateLevel(normalized)
    }
}

@available(macOS 26.0, *)
@MainActor
private final class ModernSpeechSession {
    private let engine: AVAudioEngine
    private let analyzer: SpeechAnalyzer
    private let transcriber: DictationTranscriber
    private var inputContinuation: AsyncStream<AnalyzerInput>.Continuation?
    private var resultTask: Task<Void, Never>?
    private var finishTask: Task<Void, Never>?
    private var hasTap = false
    private var finalizedText = ""
    private var volatileText = ""
    private var didStop = false
    private let onTranscript: @MainActor @Sendable (String) -> Void
    private let onComplete: @MainActor @Sendable (String) -> Void
    private let onFailure: @MainActor @Sendable (Error) -> Void

    private init(
        engine: AVAudioEngine,
        analyzer: SpeechAnalyzer,
        transcriber: DictationTranscriber,
        continuation: AsyncStream<AnalyzerInput>.Continuation,
        onTranscript: @escaping @MainActor @Sendable (String) -> Void,
        onComplete: @escaping @MainActor @Sendable (String) -> Void,
        onFailure: @escaping @MainActor @Sendable (Error) -> Void
    ) {
        self.engine = engine
        self.analyzer = analyzer
        self.transcriber = transcriber
        self.inputContinuation = continuation
        self.onTranscript = onTranscript
        self.onComplete = onComplete
        self.onFailure = onFailure
    }

    static func start(
        locale: Locale,
        onTranscript: @escaping @MainActor @Sendable (String) -> Void,
        onComplete: @escaping @MainActor @Sendable (String) -> Void,
        onFailure: @escaping @MainActor @Sendable (Error) -> Void
    ) async throws -> ModernSpeechSession {
        let selectedLocale = await DictationTranscriber.supportedLocale(equivalentTo: locale) ?? locale
        let transcriber = DictationTranscriber(locale: selectedLocale, preset: .progressiveShortDictation)
        let modules: [any SpeechModule] = [transcriber]
        let status = await AssetInventory.status(forModules: modules)
        guard status != .unsupported else { throw ModernSpeechError.unsupportedLocale }
        if status != .installed {
            guard let req = try await AssetInventory.assetInstallationRequest(supporting: modules) else {
                throw ModernSpeechError.assetsUnavailable
            }
            try await req.downloadAndInstall()
            guard await AssetInventory.status(forModules: modules) == .installed else {
                throw ModernSpeechError.assetsUnavailable
            }
        }

        let engine = AVAudioEngine()
        let naturalFormat = engine.inputNode.outputFormat(forBus: 0)
        guard naturalFormat.sampleRate > 0, naturalFormat.channelCount > 0 else {
            throw ModernSpeechError.noMicrophone
        }
        guard let analyzerFormat = await SpeechAnalyzer.bestAvailableAudioFormat(
            compatibleWith: modules,
            considering: naturalFormat
        ) else {
            throw ModernSpeechError.unsupportedAudioFormat
        }

        let analyzer = SpeechAnalyzer(
            modules: modules,
            options: .init(priority: .userInitiated, modelRetention: .lingering)
        )
        let (inputSeq, continuation) = AsyncStream<AnalyzerInput>.makeStream()
        let session = ModernSpeechSession(
            engine: engine,
            analyzer: analyzer,
            transcriber: transcriber,
            continuation: continuation,
            onTranscript: onTranscript,
            onComplete: onComplete,
            onFailure: onFailure
        )
        session.startResultLoop()
        do {
            try await analyzer.start(inputSequence: inputSeq)
            let sink = try ModernAudioSink(
                inputFormat: naturalFormat,
                outputFormat: analyzerFormat,
                continuation: continuation
            )
            sink.installTap(on: engine.inputNode, format: naturalFormat)
            session.hasTap = true
            engine.prepare()
            try engine.start()
            return session
        } catch {
            session.cancel()
            throw error
        }
    }

    private func startResultLoop() {
        resultTask = Task { [weak self, transcriber] in
            do {
                for try await result in transcriber.results {
                    guard let self, !self.didStop else { return }
                    let piece = String(result.text.characters)
                    if result.isFinal {
                        self.finalizedText += piece
                        self.volatileText = ""
                    } else {
                        self.volatileText = piece
                    }
                    self.onTranscript(self.finalizedText + self.volatileText)
                }
            } catch is CancellationError {
                return
            } catch {
                guard let self, !self.didStop else { return }
                self.fail(error)
            }
        }
    }

    func finish() {
        guard !didStop, finishTask == nil else { return }
        stopAudio()
        inputContinuation?.finish()
        inputContinuation = nil
        finishTask = Task { [weak self, analyzer] in
            do {
                try await analyzer.finalizeAndFinishThroughEndOfInput()
                guard let self, !self.didStop else { return }
                if let resultTask = self.resultTask { await resultTask.value }
                guard !self.didStop else { return }
                self.didStop = true
                self.onComplete(self.finalizedText + self.volatileText)
            } catch is CancellationError {
                return
            } catch {
                guard let self, !self.didStop else { return }
                self.fail(error)
            }
        }
    }

    func cancel() {
        guard !didStop else { return }
        didStop = true
        stopAudio()
        inputContinuation?.finish()
        inputContinuation = nil
        resultTask?.cancel()
        resultTask = nil
        finishTask?.cancel()
        finishTask = nil
        Task { [analyzer] in await analyzer.cancelAndFinishNow() }
    }

    private func fail(_ error: Error) {
        didStop = true
        stopAudio()
        inputContinuation?.finish()
        inputContinuation = nil
        resultTask?.cancel()
        resultTask = nil
        finishTask?.cancel()
        finishTask = nil
        Task { [analyzer] in await analyzer.cancelAndFinishNow() }
        onFailure(error)
    }

    private func stopAudio() {
        if engine.isRunning { engine.stop() }
        if hasTap { engine.inputNode.removeTap(onBus: 0) }
        hasTap = false
    }
}

// MARK: - Legacy SFSpeechRecognizer Audio Sink (macOS 13+ & Fallback)

private final class LegacyAudioSink: @unchecked Sendable {
    private let request: SFSpeechAudioBufferRecognitionRequest
    private var framesSinceLevel = 0

    init(request: SFSpeechAudioBufferRecognitionRequest) {
        self.request = request
    }

    func installTap(on inputNode: AVAudioInputNode, format: AVAudioFormat) {
        inputNode.installTap(onBus: 0, bufferSize: 512, format: format) { [self] buffer, _ in
            self.request.append(buffer)
            self.emitLevel(from: buffer)
        }
    }

    private func emitLevel(from buffer: AVAudioPCMBuffer) {
        framesSinceLevel += Int(buffer.frameLength)
        let interval = max(1, Int(buffer.format.sampleRate / 30))
        guard framesSinceLevel >= interval, let ch = buffer.floatChannelData?[0] else { return }
        framesSinceLevel %= interval
        var sumSq: Float = 0
        let n = Int(buffer.frameLength)
        guard n > 0 else { return }
        for i in 0..<n {
            let s = ch[i]
            sumSq += s * s
        }
        let rms = sqrt(sumSq / Float(n))
        let normalized = max(0, min(1, (rms - 0.008) * 14.0))
        SpeechBridgeStore.shared.updateLevel(normalized)
    }
}

// MARK: - Main-Actor Controller Managing Lifecycle, Permissions & Fallback

@MainActor
private final class PortfolixSpeechController {
    static let shared = PortfolixSpeechController()

    private var sessionID = UUID()
    private var isEnglish = false
    private var startTask: Task<Void, Never>?
    private var timeoutTask: Task<Void, Never>?
    private var finalizeTask: Task<Void, Never>?
    private var latestText = ""

    // Modern macOS 26+ engine (stored as AnyObject for macOS 13 deployment target compatibility)
    private var modernObj: AnyObject?

    // Legacy macOS 13+ SFSpeechRecognizer engine
    private var engine: AVAudioEngine?
    private var recognizer: SFSpeechRecognizer?
    private var request: SFSpeechAudioBufferRecognitionRequest?
    private var task: SFSpeechRecognitionTask?
    private var hasTap = false
    private var receivedFinal = false

    func start(localeID: String, contextTerms: [String]) {
        cancelInternal(markDone: false)
        let id = UUID()
        sessionID = id
        isEnglish = localeID.lowercased().hasPrefix("en")
        latestText = ""
        receivedFinal = false
        SpeechBridgeStore.shared.resetForStart()

        let locale = Locale(identifier: localeID.isEmpty ? "zh-CN" : localeID)

        startTask = Task { @MainActor [weak self] in
            guard let self, self.sessionID == id else { return }

            let micOK = await Self.requestMicrophoneAccess()
            guard self.sessionID == id else { return }
            guard micOK else {
                self.fail(
                    zh: "请在「系统设置 → 隐私与安全性 → 麦克风」中允许 Portfolix 访问麦克风。",
                    en: "Allow microphone access for Portfolix in System Settings → Privacy & Security."
                )
                return
            }

            if #available(macOS 26.0, *) {
                do {
                    let modern = try await ModernSpeechSession.start(
                        locale: locale,
                        onTranscript: { [weak self] text in
                            guard let self, self.sessionID == id else { return }
                            self.latestText = text
                            SpeechBridgeStore.shared.updateText(text)
                        },
                        onComplete: { [weak self] text in
                            guard let self, self.sessionID == id else { return }
                            if !text.isEmpty { self.latestText = text }
                            self.finishCleanly()
                        },
                        onFailure: { [weak self] _ in
                            guard let self, self.sessionID == id else { return }
                            // If modern engine fails before capturing speech, fall back to SFSpeechRecognizer
                            if self.latestText.isEmpty {
                                self.modernObj = nil
                                Task { @MainActor [weak self] in
                                    await self?.startLegacyAfterAuth(id: id, locale: locale, contextTerms: contextTerms)
                                }
                            } else {
                                self.finishCleanly()
                            }
                        }
                    )
                    guard self.sessionID == id else {
                        modern.cancel()
                        return
                    }
                    self.modernObj = modern
                    self.armMaxDurationTimeout(id: id)
                    return
                } catch {
                    guard self.sessionID == id else { return }
                    // Fall through to SFSpeechRecognizer fallback
                }
            }

            await self.startLegacyAfterAuth(id: id, locale: locale, contextTerms: contextTerms)
        }
    }

    func stop() {
        let id = sessionID
        startTask?.cancel()
        startTask = nil
        timeoutTask?.cancel()
        timeoutTask = nil
        SpeechBridgeStore.shared.markFinishing()

        if #available(macOS 26.0, *), let modern = modernObj as? ModernSpeechSession {
            modern.finish()
            armFinalizeGuard(id: id)
            return
        }

        if let req = request {
            stopLegacyAudio()
            req.endAudio()
            armFinalizeGuard(id: id)
            return
        }

        finishCleanly()
    }

    func cancel() {
        cancelInternal(markDone: true)
    }

    private func startLegacyAfterAuth(id: UUID, locale: Locale, contextTerms: [String]) async {
        let speechOK = await Self.requestSpeechAuthorization()
        guard sessionID == id else { return }
        guard speechOK else {
            fail(
                zh: "请在「系统设置 → 隐私与安全性 → 语音识别」中允许 Portfolix 使用语音识别。",
                en: "Allow Speech Recognition for Portfolix in System Settings → Privacy & Security."
            )
            return
        }

        guard let rec = SFSpeechRecognizer(locale: locale), rec.isAvailable else {
            fail(
                zh: "当前系统语音识别暂不可用，请检查「系统设置 → 键盘 → 听写」语言设置。",
                en: "System speech recognition is unavailable. Check System Settings → Keyboard → Dictation."
            )
            return
        }

        let eng = AVAudioEngine()
        let inputNode = eng.inputNode
        let format = inputNode.outputFormat(forBus: 0)
        guard format.sampleRate > 0, format.channelCount > 0 else {
            fail(
                zh: "未检测到可用的麦克风输入设备。",
                en: "No active microphone input device was found."
            )
            return
        }

        let req = SFSpeechAudioBufferRecognitionRequest()
        req.shouldReportPartialResults = true
        req.taskHint = .dictation
        if rec.supportsOnDeviceRecognition {
            req.requiresOnDeviceRecognition = true
        }
        if !contextTerms.isEmpty {
            req.contextualStrings = contextTerms
        }

        self.recognizer = rec
        self.engine = eng
        self.request = req

        let sink = LegacyAudioSink(request: req)
        sink.installTap(on: inputNode, format: format)
        hasTap = true

        task = rec.recognitionTask(with: req) { [weak self] result, error in
            let text = result?.bestTranscription.formattedString
            let isFinal = result?.isFinal == true
            let errDesc = error?.localizedDescription
            Task { @MainActor [weak self] in
                guard let self, self.sessionID == id else { return }
                if let text, !text.isEmpty {
                    self.latestText = text
                    SpeechBridgeStore.shared.updateText(text)
                }
                if isFinal {
                    self.receivedFinal = true
                    self.finishCleanly()
                } else if let errDesc, !self.receivedFinal {
                    if !self.latestText.isEmpty {
                        self.finishCleanly()
                    } else {
                        self.fail(
                            zh: "语音识别中断：\(errDesc)",
                            en: "Speech recognition interrupted: \(errDesc)"
                        )
                    }
                }
            }
        }

        do {
            eng.prepare()
            try eng.start()
            armMaxDurationTimeout(id: id)
        } catch {
            fail(
                zh: "无法启动麦克风，请检查输入设备权限后重试。",
                en: "Could not start the microphone. Check input device permissions and retry."
            )
        }
    }

    private func armMaxDurationTimeout(id: UUID) {
        timeoutTask?.cancel()
        timeoutTask = Task { @MainActor [weak self] in
            try? await Task.sleep(for: .seconds(120))
            guard !Task.isCancelled, let self, self.sessionID == id else { return }
            self.stop()
        }
    }

    private func armFinalizeGuard(id: UUID) {
        finalizeTask?.cancel()
        finalizeTask = Task { @MainActor [weak self] in
            try? await Task.sleep(for: .milliseconds(1500))
            guard !Task.isCancelled, let self, self.sessionID == id else { return }
            self.finishCleanly()
        }
    }

    private func finishCleanly() {
        let final = latestText
        cleanupResources()
        SpeechBridgeStore.shared.finish(finalText: final)
    }

    private func fail(zh: String, en: String) {
        cleanupResources()
        SpeechBridgeStore.shared.finish(error: isEnglish ? en : zh)
    }

    private func cancelInternal(markDone: Bool) {
        sessionID = UUID()
        cleanupResources()
        if markDone {
            SpeechBridgeStore.shared.finish()
        }
    }

    private func cleanupResources() {
        startTask?.cancel()
        startTask = nil
        timeoutTask?.cancel()
        timeoutTask = nil
        finalizeTask?.cancel()
        finalizeTask = nil
        if #available(macOS 26.0, *), let modern = modernObj as? ModernSpeechSession {
            modern.cancel()
        }
        modernObj = nil
        stopLegacyAudio()
        request?.endAudio()
        request = nil
        task?.cancel()
        task = nil
        recognizer = nil
    }

    private func stopLegacyAudio() {
        if let eng = engine {
            if eng.isRunning { eng.stop() }
            if hasTap { eng.inputNode.removeTap(onBus: 0) }
        }
        hasTap = false
        engine = nil
    }

    private nonisolated static func requestMicrophoneAccess() async -> Bool {
        switch AVCaptureDevice.authorizationStatus(for: .audio) {
        case .authorized:
            return true
        case .notDetermined:
            return await AVCaptureDevice.requestAccess(for: .audio)
        default:
            return false
        }
    }

    private nonisolated static func requestSpeechAuthorization() async -> Bool {
        switch SFSpeechRecognizer.authorizationStatus() {
        case .authorized:
            return true
        case .notDetermined:
            return await withCheckedContinuation { cont in
                SFSpeechRecognizer.requestAuthorization { status in
                    cont.resume(returning: status == .authorized)
                }
            }
        default:
            return false
        }
    }
}

// MARK: - Exported C ABI for Go (purego, CGO_ENABLED=0)

@_cdecl("portfolix_speech_is_available")
public func portfolix_speech_is_available() -> Int32 {
    return 1
}

@_cdecl("portfolix_speech_start")
public func portfolix_speech_start(
    _ localePtr: UnsafePointer<CChar>?,
    _ contextPtr: UnsafePointer<CChar>?
) -> Int32 {
    let locale = localePtr.map { String(cString: $0) } ?? "zh-CN"
    let rawCtx = contextPtr.map { String(cString: $0) } ?? ""
    let terms = rawCtx
        .split(whereSeparator: \.isNewline)
        .map { String($0).trimmingCharacters(in: .whitespacesAndNewlines) }
        .filter { !$0.isEmpty }
    Task { @MainActor in
        PortfolixSpeechController.shared.start(localeID: locale, contextTerms: terms)
    }
    return 1
}

@_cdecl("portfolix_speech_stop")
public func portfolix_speech_stop() -> Int32 {
    Task { @MainActor in
        PortfolixSpeechController.shared.stop()
    }
    return 1
}

@_cdecl("portfolix_speech_cancel")
public func portfolix_speech_cancel() -> Int32 {
    Task { @MainActor in
        PortfolixSpeechController.shared.cancel()
    }
    return 1
}

@_cdecl("portfolix_speech_poll")
public func portfolix_speech_poll(
    _ outBuf: UnsafeMutablePointer<CChar>?,
    _ outCap: Int32
) -> Int32 {
    let data = SpeechBridgeStore.shared.encodeJSON()
    let needed = Int32(data.count)
    guard let outBuf, outCap >= needed else {
        return -needed
    }
    data.withUnsafeBytes { raw in
        if let base = raw.baseAddress, needed > 0 {
            memcpy(outBuf, base, Int(needed))
        }
    }
    return needed
}
