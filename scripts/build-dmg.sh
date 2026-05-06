#!/usr/bin/env bash
# Build a .dmg installer for the .app bundle.
# Uses the built-in `hdiutil` — no extra tools needed.

set -euo pipefail

APP_NAME="${1:?usage: build-dmg.sh <APP_NAME> <VERSION> <BUILD_DIR>}"
VERSION="${2:?missing VERSION}"
BUILD_DIR="${3:?missing BUILD_DIR}"

APP_BUNDLE="$BUILD_DIR/$APP_NAME.app"
DMG_FILE="$BUILD_DIR/$APP_NAME-$VERSION.dmg"
STAGE_DIR="$BUILD_DIR/dmg-stage"

[ -d "$APP_BUNDLE" ] || { echo "error: $APP_BUNDLE not found"; exit 1; }

# Stage layout: the .app + a symlink to /Applications so users can drag-to-install.
rm -rf "$STAGE_DIR"
mkdir -p "$STAGE_DIR"
cp -R "$APP_BUNDLE" "$STAGE_DIR/"
ln -s /Applications "$STAGE_DIR/Applications"

# Remove any previous .dmg
rm -f "$DMG_FILE"

# Compress and create
hdiutil create \
  -volname "$APP_NAME" \
  -srcfolder "$STAGE_DIR" \
  -ov \
  -format UDZO \
  -fs HFS+ \
  "$DMG_FILE" \
  >/dev/null

rm -rf "$STAGE_DIR"

# Print result
size=$(du -sh "$DMG_FILE" | awk '{print $1}')
echo "  $DMG_FILE  ($size)"
