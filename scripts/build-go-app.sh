#!/bin/zsh
set -euo pipefail

ROOT_DIR=${0:A:h:h}
OUT_DIR="${PORTFOLIX_BUILD_DIR:-$ROOT_DIR/build}"
APP_VERSION="${PORTFOLIX_APP_VERSION:-0.2.0}"
BUILD_NUMBER="${PORTFOLIX_BUILD_NUMBER:-30}"
MIN_SYSTEM_VERSION="${PORTFOLIX_MIN_SYSTEM_VERSION:-13.0}"
COPYRIGHT_TEXT="Copyright © 2026 S4kur4. All rights reserved."
ARCH="${PORTFOLIX_ARCH:-$(uname -m)}"
if [[ "$ARCH" == "amd64" ]]; then
  ARCH="x86_64"
fi
GO_TARGET_ARCH="$ARCH"
if [[ "$GO_TARGET_ARCH" == "x86_64" ]]; then
  GO_TARGET_ARCH="amd64"
fi
UPDATE_FEED_URL="${PORTFOLIX_UPDATE_FEED_URL:-https://github.com/S4kur4/Portfolix/releases/latest/download/update-darwin-${GO_TARGET_ARCH}.json}"
UPDATE_PUBLIC_KEY="${PORTFOLIX_UPDATE_PUBLIC_KEY:-BX7U6Nmwk+IBB5lluFk8rJ3KFopJfeYJS7DFOR+wqZM=}"
APP_DIR="$OUT_DIR/Portfolix.app"
HELPER_APP_DIR="$APP_DIR/Contents/Library/LoginItems/PortfolixPriceUpdater.app"
BRAND_GLYPH_SOURCE="$ROOT_DIR/Resources/PortfolixBrandGlyph.svg"
ICON_SOURCE="$ROOT_DIR/Resources/Portfolix.icon"
SPEECH_SWIFT_SOURCE="$ROOT_DIR/native/speech/PortfolixSpeech.swift"
BIN_STAGE="$OUT_DIR/bin/$GO_TARGET_ARCH"
GO_CACHE="${GOCACHE:-/tmp/portfolix-gocache}"
SWIFT_MOD_CACHE="${PORTFOLIX_SWIFT_MODCACHE:-/tmp/portfolix-swift-modcache}"

mkdir -p "$BIN_STAGE" "$SWIFT_MOD_CACHE"

if [[ "${1:-}" != "--skip-build" ]]; then
  print "Building Portfolix v$APP_VERSION Go binaries (darwin/$GO_TARGET_ARCH, CGO_ENABLED=0)..."
  MAIN_LDFLAGS="-s -w"
  MAIN_LDFLAGS+=" -X github.com/egoist/mygo.production=1"
  MAIN_LDFLAGS+=" -X github.com/egoist/mygo.packageName=Portfolix"
  MAIN_LDFLAGS+=" -X github.com/egoist/mygo.packageVersion=$APP_VERSION"
  MAIN_LDFLAGS+=" -X github.com/egoist/mygo.packageIdentifier=app.portfolix.mac"
  if [[ -n "$UPDATE_FEED_URL" && -n "$UPDATE_PUBLIC_KEY" ]]; then
    MAIN_LDFLAGS+=" -X github.com/egoist/mygo.packageUpdateFeed=$UPDATE_FEED_URL"
    MAIN_LDFLAGS+=" -X github.com/egoist/mygo.packageUpdateKey=$UPDATE_PUBLIC_KEY"
  fi
  (
    cd "$ROOT_DIR"
    GOCACHE="$GO_CACHE" GOOS=darwin GOARCH="$GO_TARGET_ARCH" CGO_ENABLED=0 go build -trimpath -ldflags="$MAIN_LDFLAGS" -o "$BIN_STAGE/Portfolix" ./cmd/portfolix
    GOCACHE="$GO_CACHE" GOOS=darwin GOARCH="$GO_TARGET_ARCH" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$BIN_STAGE/PortfolixMCP" ./cmd/portfolix-mcp
    GOCACHE="$GO_CACHE" GOOS=darwin GOARCH="$GO_TARGET_ARCH" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$BIN_STAGE/PortfolixPriceUpdater" ./cmd/portfolix-price-updater
  )
  if [[ -f "$SPEECH_SWIFT_SOURCE" ]] && command -v xcrun >/dev/null 2>&1; then
    print "Building Portfolix native macOS Speech bridge ($ARCH, macOS $MIN_SYSTEM_VERSION+)..."
    xcrun swiftc -O -emit-library \
      -module-cache-path "$SWIFT_MOD_CACHE" \
      -target "${ARCH}-apple-macosx${MIN_SYSTEM_VERSION}" \
      -framework Foundation -framework AVFoundation -framework Speech \
      -Xlinker -install_name -Xlinker @executable_path/../Frameworks/libPortfolixSpeech.dylib \
      -o "$BIN_STAGE/libPortfolixSpeech.dylib" \
      "$SPEECH_SWIFT_SOURCE"
  fi
fi

rm -rf "$APP_DIR"
mkdir -p "$APP_DIR/Contents/MacOS" "$APP_DIR/Contents/Frameworks" "$APP_DIR/Contents/Resources"
mkdir -p "$HELPER_APP_DIR/Contents/MacOS" "$HELPER_APP_DIR/Contents/Resources"

cp "$BIN_STAGE/Portfolix" "$APP_DIR/Contents/MacOS/Portfolix"
cp "$BIN_STAGE/PortfolixMCP" "$APP_DIR/Contents/MacOS/PortfolixMCP"
cp "$BIN_STAGE/PortfolixPriceUpdater" "$HELPER_APP_DIR/Contents/MacOS/PortfolixPriceUpdater"
chmod +x "$APP_DIR/Contents/MacOS/Portfolix" "$APP_DIR/Contents/MacOS/PortfolixMCP" "$HELPER_APP_DIR/Contents/MacOS/PortfolixPriceUpdater"
if [[ -f "$BIN_STAGE/libPortfolixSpeech.dylib" ]]; then
  cp "$BIN_STAGE/libPortfolixSpeech.dylib" "$APP_DIR/Contents/Frameworks/libPortfolixSpeech.dylib"
  chmod +x "$APP_DIR/Contents/Frameworks/libPortfolixSpeech.dylib"
fi

if [[ -f "$BRAND_GLYPH_SOURCE" ]]; then
  cp "$BRAND_GLYPH_SOURCE" "$APP_DIR/Contents/Resources/PortfolixBrandGlyph.svg"
fi

# Compile macOS App Icon (Assets.car + Portfolix.icns) if actool is available
ICON_PLIST_XML=""
if [[ -d "$ICON_SOURCE" ]] && command -v xcrun >/dev/null 2>&1; then
  ICON_PARTIAL="$OUT_DIR/icon-partial.plist"
  if xcrun actool "$ICON_SOURCE" \
    --compile "$APP_DIR/Contents/Resources" \
    --app-icon Portfolix \
    --enable-on-demand-resources NO \
    --development-region zh_CN \
    --target-device mac \
    --minimum-deployment-target "$MIN_SYSTEM_VERSION" \
    --platform macosx \
    --output-partial-info-plist "$ICON_PARTIAL" >/dev/null 2>&1; then
    ICON_PLIST_XML="  <key>CFBundleIconFile</key>
  <string>Portfolix</string>
  <key>CFBundleIconName</key>
  <string>Portfolix</string>"
  fi
fi

cat > "$APP_DIR/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleDisplayName</key>
  <string>Portfolix</string>
  <key>CFBundleExecutable</key>
  <string>Portfolix</string>
  <key>CFBundleIdentifier</key>
  <string>app.portfolix.mac</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>Portfolix</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>$APP_VERSION</string>
  <key>CFBundleVersion</key>
  <string>$BUILD_NUMBER</string>
  <key>LSApplicationCategoryType</key>
  <string>public.app-category.finance</string>
  <key>LSMinimumSystemVersion</key>
  <string>$MIN_SYSTEM_VERSION</string>
  <key>NSHighResolutionCapable</key>
  <true/>
  <key>NSHumanReadableCopyright</key>
  <string>$COPYRIGHT_TEXT</string>
  <key>NSMicrophoneUsageDescription</key>
  <string>Portfolix 需要使用麦克风进行 AI 投研语音输入。</string>
  <key>NSSpeechRecognitionUsageDescription</key>
  <string>Portfolix 需要使用系统语音识别将你的口述内容转为文字。</string>
  <key>SUPublicEDKey</key>
  <string>$UPDATE_PUBLIC_KEY</string>
$ICON_PLIST_XML
</dict>
</plist>
PLIST

cat > "$HELPER_APP_DIR/Contents/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleExecutable</key>
  <string>PortfolixPriceUpdater</string>
  <key>CFBundleIdentifier</key>
  <string>app.portfolix.mac.PriceUpdater</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>Portfolix Price Updater</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>$APP_VERSION</string>
  <key>CFBundleVersion</key>
  <string>$BUILD_NUMBER</string>
  <key>NSHumanReadableCopyright</key>
  <string>$COPYRIGHT_TEXT</string>
  <key>LSBackgroundOnly</key>
  <true/>
  <key>LSMinimumSystemVersion</key>
  <string>$MIN_SYSTEM_VERSION</string>
</dict>
</plist>
PLIST

if command -v /usr/bin/codesign >/dev/null 2>&1; then
  if [[ -f "$APP_DIR/Contents/Frameworks/libPortfolixSpeech.dylib" ]]; then
    /usr/bin/codesign --force --sign - "$APP_DIR/Contents/Frameworks/libPortfolixSpeech.dylib"
  fi
  /usr/bin/codesign --force --sign - "$HELPER_APP_DIR"
  /usr/bin/codesign --force --sign - "$APP_DIR/Contents/MacOS/PortfolixMCP"
  if [[ -f "$ROOT_DIR/Support/Portfolix.entitlements" ]]; then
    /usr/bin/codesign --force --sign - --entitlements "$ROOT_DIR/Support/Portfolix.entitlements" "$APP_DIR"
  else
    /usr/bin/codesign --force --sign - "$APP_DIR"
  fi
fi

print "$APP_DIR"
