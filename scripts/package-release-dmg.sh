#!/usr/bin/env bash
set -euo pipefail

APP_NAME="${PORTFOLIX_APP_NAME:-Portfolix}"
BUNDLE_ID="${PORTFOLIX_BUNDLE_ID:-app.portfolix.mac}"
HELPER_BUNDLE_ID="${BUNDLE_ID}.PriceUpdater"
VERSION="${PORTFOLIX_VERSION:-0.2.0}"
BUILD_NUMBER="${PORTFOLIX_BUILD_NUMBER:-30}"
COPYRIGHT_TEXT="${PORTFOLIX_COPYRIGHT:-Copyright © 2026 S4kur4. All rights reserved.}"
MIN_SYSTEM_VERSION="${PORTFOLIX_MIN_SYSTEM_VERSION:-13.0}"
SIGN_IDENTITY="${PORTFOLIX_SIGN_IDENTITY:--}"
NOTARY_PROFILE="${PORTFOLIX_NOTARY_PROFILE:-}"
SKIP_BUILD="${PORTFOLIX_SKIP_BUILD:-0}"
DMG_FILESYSTEM="${PORTFOLIX_DMG_FILESYSTEM:-HFS+}"
ARCH="${PORTFOLIX_ARCH:-$(uname -m)}"
if [[ "$ARCH" == "all" ]]; then
  PORTFOLIX_ARCH=arm64 "$0" "$@"
  PORTFOLIX_ARCH=x86_64 "$0" "$@"
  exit 0
fi
if [[ "$ARCH" == "amd64" ]]; then
  ARCH="x86_64"
fi
GO_TARGET_ARCH="$ARCH"
if [[ "$GO_TARGET_ARCH" == "x86_64" ]]; then
  GO_TARGET_ARCH="amd64"
fi
UPDATE_FEED_URL="${PORTFOLIX_UPDATE_FEED_URL:-https://github.com/S4kur4/Portfolix/releases/latest/download/update-darwin-${GO_TARGET_ARCH}.json}"
UPDATE_PUBLIC_KEY="${PORTFOLIX_UPDATE_PUBLIC_KEY:-BX7U6Nmwk+IBB5lluFk8rJ3KFopJfeYJS7DFOR+wqZM=}"
UPDATE_PRIVATE_KEY="${PORTFOLIX_UPDATE_PRIVATE_KEY:-}"
RELEASE_BASE_URL="${PORTFOLIX_RELEASE_BASE_URL:-https://github.com/S4kur4/Portfolix/releases/download/v${VERSION}}"

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEFAULT_RELEASE_DIR="$(cd "$ROOT_DIR/.." && pwd)/release/v${VERSION}-build${BUILD_NUMBER}"
ARTIFACT_DIR="${PORTFOLIX_RELEASE_DIR:-$DEFAULT_RELEASE_DIR}"
STAGING_DIR="$ARTIFACT_DIR/staging-$ARCH"
APP_BUNDLE="$STAGING_DIR/$APP_NAME.app"
APP_CONTENTS="$APP_BUNDLE/Contents"
APP_MACOS="$APP_CONTENTS/MacOS"
APP_RESOURCES="$APP_CONTENTS/Resources"
APP_FRAMEWORKS="$APP_CONTENTS/Frameworks"
LOGIN_ITEMS="$APP_CONTENTS/Library/LoginItems"
HELPER_APP="$LOGIN_ITEMS/PortfolixPriceUpdater.app"
HELPER_CONTENTS="$HELPER_APP/Contents"
HELPER_MACOS="$HELPER_CONTENTS/MacOS"
HELPER_RESOURCES="$HELPER_CONTENTS/Resources"
ARCHIVE_BASENAME="${PORTFOLIX_ARCHIVE_BASENAME:-$APP_NAME-$VERSION-$ARCH}"
DMG_PATH="$ARTIFACT_DIR/$ARCHIVE_BASENAME.dmg"
TEMP_DMG_PATH="$ARTIFACT_DIR/$ARCHIVE_BASENAME.tmp.dmg"
UPDATE_ARCHIVE_NAME="${APP_NAME}-${VERSION}-darwin-${GO_TARGET_ARCH}.tar.gz"
UPDATE_ARCHIVE_PATH="$ARTIFACT_DIR/$UPDATE_ARCHIVE_NAME"
UPDATE_MANIFEST_PATH="$ARTIFACT_DIR/update-darwin-${GO_TARGET_ARCH}.json"
ICON_NAME="Portfolix"
ICON_SOURCE="$ROOT_DIR/Resources/$ICON_NAME.icon"
BRAND_GLYPH_SOURCE="$ROOT_DIR/Resources/PortfolixBrandGlyph.svg"
SPEECH_SWIFT_SOURCE="$ROOT_DIR/native/speech/PortfolixSpeech.swift"
BIN_STAGE="${PORTFOLIX_BIN_DIR:-$ROOT_DIR/build/bin/$GO_TARGET_ARCH}"
GO_CACHE="${GOCACHE:-/tmp/portfolix-gocache}"
SWIFT_MOD_CACHE="${PORTFOLIX_SWIFT_MODCACHE:-/tmp/portfolix-swift-modcache}"

if [[ ! -d "$ICON_SOURCE" ]]; then
  echo "missing app icon source: $ICON_SOURCE" >&2
  exit 1
fi
if [[ ! -f "$BRAND_GLYPH_SOURCE" ]]; then
  echo "missing brand glyph source: $BRAND_GLYPH_SOURCE" >&2
  exit 1
fi

rm -rf "$STAGING_DIR" "$APP_BUNDLE" "$TEMP_DMG_PATH" "$DMG_PATH" "$DMG_PATH.sha256"
trap 'rm -rf "$STAGING_DIR" "$TEMP_DMG_PATH"' EXIT
mkdir -p "$BIN_STAGE" "$SWIFT_MOD_CACHE" "$ARTIFACT_DIR"
mkdir -p "$APP_MACOS" "$APP_RESOURCES" "$APP_FRAMEWORKS" "$HELPER_MACOS" "$HELPER_RESOURCES" "$STAGING_DIR"

if [[ "$SKIP_BUILD" != "1" ]]; then
  echo "Building Portfolix v$VERSION (Build $BUILD_NUMBER) Go binaries (darwin/$GO_TARGET_ARCH, CGO_ENABLED=0)..."
  MAIN_LDFLAGS="-s -w"
  MAIN_LDFLAGS+=" -X github.com/egoist/mygo.production=1"
  MAIN_LDFLAGS+=" -X github.com/egoist/mygo.packageName=$APP_NAME"
  MAIN_LDFLAGS+=" -X github.com/egoist/mygo.packageVersion=$VERSION"
  MAIN_LDFLAGS+=" -X github.com/egoist/mygo.packageIdentifier=$BUNDLE_ID"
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
    echo "Building Portfolix native macOS Speech bridge ($ARCH, macOS $MIN_SYSTEM_VERSION+)..."
    xcrun swiftc -O -emit-library \
      -module-cache-path "$SWIFT_MOD_CACHE" \
      -target "${ARCH}-apple-macosx${MIN_SYSTEM_VERSION}" \
      -framework Foundation -framework AVFoundation -framework Speech \
      -Xlinker -install_name -Xlinker @executable_path/../Frameworks/libPortfolixSpeech.dylib \
      -o "$BIN_STAGE/libPortfolixSpeech.dylib" \
      "$SPEECH_SWIFT_SOURCE"
  fi
fi

for bin in Portfolix PortfolixMCP PortfolixPriceUpdater; do
  if [[ ! -x "$BIN_STAGE/$bin" ]]; then
    echo "missing built binary: $BIN_STAGE/$bin" >&2
    exit 1
  fi
done

cp "$BIN_STAGE/Portfolix" "$APP_MACOS/$APP_NAME"
cp "$BIN_STAGE/PortfolixMCP" "$APP_MACOS/PortfolixMCP"
cp "$BIN_STAGE/PortfolixPriceUpdater" "$HELPER_MACOS/PortfolixPriceUpdater"
chmod +x "$APP_MACOS/$APP_NAME" "$APP_MACOS/PortfolixMCP" "$HELPER_MACOS/PortfolixPriceUpdater"

if [[ -f "$BIN_STAGE/libPortfolixSpeech.dylib" ]]; then
  cp "$BIN_STAGE/libPortfolixSpeech.dylib" "$APP_FRAMEWORKS/libPortfolixSpeech.dylib"
  chmod +x "$APP_FRAMEWORKS/libPortfolixSpeech.dylib"
fi

cp "$BRAND_GLYPH_SOURCE" "$APP_RESOURCES/PortfolixBrandGlyph.svg"
ditto "$ICON_SOURCE" "$APP_RESOURCES/$ICON_NAME.icon"

xcrun actool \
  --compile "$APP_RESOURCES" \
  --platform macosx \
  --target-device mac \
  --enable-on-demand-resources NO \
  --development-region zh_CN \
  --minimum-deployment-target "$MIN_SYSTEM_VERSION" \
  --app-icon "$ICON_NAME" \
  --output-partial-info-plist "$STAGING_DIR/assetcatalog_generated_info.plist" \
  "$ICON_SOURCE" >/dev/null

if [[ ! -s "$APP_RESOURCES/Assets.car" || ! -s "$APP_RESOURCES/$ICON_NAME.icns" ]]; then
  echo "app icon compilation did not produce Assets.car and $ICON_NAME.icns" >&2
  exit 1
fi

cat >"$APP_CONTENTS/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleDisplayName</key>
  <string>$APP_NAME</string>
  <key>CFBundleExecutable</key>
  <string>$APP_NAME</string>
  <key>CFBundleIdentifier</key>
  <string>$BUNDLE_ID</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>$APP_NAME</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>$VERSION</string>
  <key>CFBundleVersion</key>
  <string>$BUILD_NUMBER</string>
  <key>CFBundleIconFile</key>
  <string>$ICON_NAME</string>
  <key>CFBundleIconName</key>
  <string>$ICON_NAME</string>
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
</dict>
</plist>
PLIST

cat >"$HELPER_CONTENTS/Info.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleDevelopmentRegion</key>
  <string>zh_CN</string>
  <key>CFBundleExecutable</key>
  <string>PortfolixPriceUpdater</string>
  <key>CFBundleIdentifier</key>
  <string>$HELPER_BUNDLE_ID</string>
  <key>CFBundleInfoDictionaryVersion</key>
  <string>6.0</string>
  <key>CFBundleName</key>
  <string>Portfolix Price Updater</string>
  <key>CFBundlePackageType</key>
  <string>APPL</string>
  <key>CFBundleShortVersionString</key>
  <string>$VERSION</string>
  <key>CFBundleVersion</key>
  <string>$BUILD_NUMBER</string>
  <key>LSBackgroundOnly</key>
  <true/>
  <key>LSMinimumSystemVersion</key>
  <string>$MIN_SYSTEM_VERSION</string>
  <key>NSHumanReadableCopyright</key>
  <string>$COPYRIGHT_TEXT</string>
</dict>
</plist>
PLIST

sign_path() {
  local path="$1"
  if [[ "$SIGN_IDENTITY" == "-" ]]; then
    /usr/bin/codesign --force --sign - "$path"
  else
    /usr/bin/codesign --force --timestamp --options runtime --sign "$SIGN_IDENTITY" "$path"
  fi
}

if [[ -f "$APP_FRAMEWORKS/libPortfolixSpeech.dylib" ]]; then
  sign_path "$APP_FRAMEWORKS/libPortfolixSpeech.dylib"
fi
sign_path "$HELPER_APP"
sign_path "$APP_MACOS/PortfolixMCP"
if [[ "$SIGN_IDENTITY" == "-" ]]; then
  /usr/bin/codesign --force --sign - --entitlements "$ROOT_DIR/Support/Portfolix.entitlements" "$APP_BUNDLE"
else
  /usr/bin/codesign --force --timestamp --options runtime --sign "$SIGN_IDENTITY" --entitlements "$ROOT_DIR/Support/Portfolix.entitlements" "$APP_BUNDLE"
fi

/usr/bin/codesign --verify --deep --strict "$APP_BUNDLE"

# Package drag-and-drop DMG (with /Applications symlink for smooth overwrite install)
DMG_STAGING_DIR="$STAGING_DIR/dmg"
mkdir -p "$DMG_STAGING_DIR"
ditto "$APP_BUNDLE" "$DMG_STAGING_DIR/$APP_NAME.app"
ln -s /Applications "$DMG_STAGING_DIR/Applications"
hdiutil create -volname "$APP_NAME" -srcfolder "$DMG_STAGING_DIR" -ov -format UDZO -fs "$DMG_FILESYSTEM" "$TEMP_DMG_PATH" >/dev/null

if [[ "$SIGN_IDENTITY" != "-" ]]; then
  /usr/bin/codesign --force --timestamp --sign "$SIGN_IDENTITY" "$TEMP_DMG_PATH"
fi

if [[ -n "$NOTARY_PROFILE" ]]; then
  xcrun notarytool submit "$TEMP_DMG_PATH" --keychain-profile "$NOTARY_PROFILE" --wait
  xcrun stapler staple "$TEMP_DMG_PATH"
fi

mv "$TEMP_DMG_PATH" "$DMG_PATH"
(
  cd "$ARTIFACT_DIR"
  shasum -a 256 "$(basename "$DMG_PATH")" > "$(basename "$DMG_PATH").sha256"
)

# Also create mygo.Updater .tar.gz archive (and signed update-darwin-<arch>.json when private key is supplied)
tar -czf "$UPDATE_ARCHIVE_PATH" -C "$STAGING_DIR" "$APP_NAME.app"
if [[ -n "$UPDATE_PRIVATE_KEY" ]]; then
  ARCHIVE_SIZE="$(stat -f%z "$UPDATE_ARCHIVE_PATH")"
  ARCHIVE_SHA256_B64="$(shasum -a 256 "$UPDATE_ARCHIVE_PATH" | awk '{print $1}')"
  echo "Note: generated $UPDATE_ARCHIVE_PATH ($ARCHIVE_SIZE bytes, sha256=$ARCHIVE_SHA256_B64)."
  echo "Sign with mygo / Ed25519 private key to publish $UPDATE_MANIFEST_PATH."
fi

echo "$DMG_PATH"
