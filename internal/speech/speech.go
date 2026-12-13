package speech

import (
	"strings"
	"sync"
	"time"
	"unicode"
)

// Snapshot represents the thread-safe state polled from the native speech bridge.
type Snapshot struct {
	Active    bool    `json:"active"`
	Finishing bool    `json:"finishing"`
	Done      bool    `json:"done"`
	Level     float32 `json:"level"`
	Seq       uint64  `json:"seq"`
	Text      string  `json:"text"`
	Error     string  `json:"error"`
}

// Backend abstracts the platform native speech recognition bridge (libPortfolixSpeech.dylib on macOS).
type Backend interface {
	Start(locale string, contextTerms []string) error
	Stop()
	Cancel()
	Poll() (Snapshot, bool)
}

// StartOptions configures a voice input session.
type StartOptions struct {
	Locale       string
	ContextTerms []string
}

// Recognizer manages click-to-toggle voice input for Portfolix AI Insights.
// On macOS app builds it dynamically loads libPortfolixSpeech.dylib via purego (CGO_ENABLED=0)
// to run Apple's native on-device SpeechAnalyzer (macOS 26+) / SFSpeechRecognizer (macOS 13+).
type Recognizer struct {
	mu       sync.Mutex
	backend  Backend
	active   bool
	stopping bool
	stopCh   chan struct{}
	onTick   func(elapsedSec int, level float32)
	onText   func(transcript string, final bool)
	onStatus func(msg string)
}

// NewRecognizer creates a Recognizer wired to the platform's native speech library when available.
func NewRecognizer(
	onTick func(elapsedSec int, level float32),
	onText func(transcript string, final bool),
	onStatus func(msg string),
) *Recognizer {
	return NewRecognizerWithBackend(loadNativeBackend(), onTick, onText, onStatus)
}

// NewRecognizerWithBackend creates a Recognizer backed by an explicit Backend (useful for tests).
func NewRecognizerWithBackend(
	backend Backend,
	onTick func(elapsedSec int, level float32),
	onText func(transcript string, final bool),
	onStatus func(msg string),
) *Recognizer {
	return &Recognizer{
		backend:  backend,
		onTick:   onTick,
		onText:   onText,
		onStatus: onStatus,
	}
}

// NativeAvailable reports whether the native macOS speech bridge is loaded.
func (r *Recognizer) NativeAvailable() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.backend != nil
}

// Toggle starts or stops a click-to-toggle voice input session.
// Returns true if a recording session is now active, false if stopped/stopping.
func (r *Recognizer) Toggle(opts StartOptions) bool {
	r.mu.Lock()
	if r.active {
		if r.backend == nil {
			r.active = false
			r.stopping = false
			if r.stopCh != nil {
				close(r.stopCh)
				r.stopCh = nil
			}
			r.mu.Unlock()
			return false
		}
		if r.stopping {
			// Second click while flushing final words -> hard cancel immediately
			r.active = false
			r.stopping = false
			if r.stopCh != nil {
				close(r.stopCh)
				r.stopCh = nil
			}
			backend := r.backend
			r.mu.Unlock()
			backend.Cancel()
			if r.onText != nil {
				r.onText("", true)
			}
			return false
		}
		r.stopping = true
		backend := r.backend
		r.mu.Unlock()
		backend.Stop()
		return false
	}

	r.active = true
	r.stopping = false
	stop := make(chan struct{})
	r.stopCh = stop
	backend := r.backend
	r.mu.Unlock()

	if backend == nil {
		// Graceful fallback in headless test environments without bundled dylib
		go r.runFallbackTimer(stop)
		return true
	}

	if err := backend.Start(opts.Locale, opts.ContextTerms); err != nil {
		r.mu.Lock()
		r.active = false
		r.stopping = false
		if r.stopCh == stop {
			close(stop)
			r.stopCh = nil
		}
		r.mu.Unlock()
		if r.onStatus != nil {
			r.onStatus("无法启动系统语音识别，请检查麦克风权限后重试")
		}
		return false
	}

	go r.runNativeLoop(backend, stop)
	return true
}

// Stop gracefully stops any active session (flushing final words when native backend is active).
func (r *Recognizer) Stop() {
	r.mu.Lock()
	if !r.active {
		r.mu.Unlock()
		return
	}
	if r.backend == nil {
		r.active = false
		r.stopping = false
		if r.stopCh != nil {
			close(r.stopCh)
			r.stopCh = nil
		}
		r.mu.Unlock()
		return
	}
	r.stopping = true
	backend := r.backend
	r.mu.Unlock()
	backend.Stop()
}

// Cancel immediately aborts any active session without waiting for finalization.
func (r *Recognizer) Cancel() {
	r.mu.Lock()
	r.active = false
	r.stopping = false
	if r.stopCh != nil {
		close(r.stopCh)
		r.stopCh = nil
	}
	backend := r.backend
	r.mu.Unlock()
	if backend != nil {
		backend.Cancel()
	}
}

func (r *Recognizer) runFallbackTimer(stop <-chan struct{}) {
	start := time.Now()
	tk := time.NewTicker(1 * time.Second)
	defer tk.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tk.C:
			if r.onTick != nil {
				r.onTick(int(time.Since(start).Seconds()), 0)
			}
		}
	}
}

func (r *Recognizer) runNativeLoop(backend Backend, stop <-chan struct{}) {
	start := time.Now()
	tk := time.NewTicker(50 * time.Millisecond)
	defer tk.Stop()

	var lastText string
	var lastSec = -1
	var lastLevel float32 = -1

	for {
		select {
		case <-stop:
			return
		case <-tk.C:
			snap, ok := backend.Poll()
			if !ok {
				continue
			}
			sec := int(time.Since(start).Seconds())
			if snap.Text != "" && snap.Text != lastText {
				lastText = snap.Text
				if r.onText != nil {
					r.onText(lastText, false)
				}
			}
			if snap.Done {
				r.mu.Lock()
				if r.stopCh == stop {
					r.active = false
					r.stopping = false
					r.stopCh = nil
				}
				r.mu.Unlock()
				if snap.Error != "" && r.onStatus != nil {
					r.onStatus(snap.Error)
				}
				if r.onText != nil {
					finalText := snap.Text
					if finalText == "" {
						finalText = lastText
					}
					r.onText(finalText, true)
				}
				return
			}
			if r.onTick != nil && (sec != lastSec || absf32(snap.Level-lastLevel) >= 0.02) {
				lastSec = sec
				lastLevel = snap.Level
				r.onTick(sec, snap.Level)
			}
		}
	}
}

func absf32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// JoinDraft appends a live voice transcript onto an existing composer draft without overwriting it.
func JoinDraft(base, spoken string) string {
	spoken = strings.TrimSpace(spoken)
	if base == "" {
		return spoken
	}
	if spoken == "" {
		return base
	}
	lastRunes := []rune(base)
	firstRunes := []rune(spoken)
	last := lastRunes[len(lastRunes)-1]
	first := firstRunes[0]
	if unicode.IsSpace(last) {
		return base + spoken
	}
	// Insert a single space between ASCII word boundaries; concatenate CJK directly.
	if last < 128 && first < 128 && (unicode.IsLetter(last) || unicode.IsDigit(last)) && (unicode.IsLetter(first) || unicode.IsDigit(first)) {
		return base + " " + spoken
	}
	return base + spoken
}
