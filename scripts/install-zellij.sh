#!/usr/bin/env sh

set -eu

REPO="vufly/bearded-theme-ports"
ASSET_URL="https://github.com/${REPO}/releases/latest/download/bearded-theme-ports-zellij.zip"
TARGET_DIR="${XDG_CONFIG_HOME:-$HOME/.config}/zellij/themes"
TMP_DIR="$(mktemp -d)"
ARCHIVE_PATH="$TMP_DIR/bearded-theme-ports-zellij.zip"
EXTRACT_DIR="$TMP_DIR/extract"

cleanup() {
  rm -rf "$TMP_DIR"
}

trap cleanup EXIT INT TERM

download() {
  if command -v curl >/dev/null 2>&1; then
    curl -fL "$ASSET_URL" -o "$ARCHIVE_PATH"
    return
  fi

  if command -v wget >/dev/null 2>&1; then
    wget -O "$ARCHIVE_PATH" "$ASSET_URL"
    return
  fi

  printf 'Missing downloader: need curl or wget\n' >&2
  exit 1
}

if ! command -v unzip >/dev/null 2>&1; then
  printf 'Missing unzip command\n' >&2
  exit 1
fi

printf 'Downloading latest release from %s\n' "$ASSET_URL"
download

mkdir -p "$EXTRACT_DIR" "$TARGET_DIR"
unzip -q "$ARCHIVE_PATH" -d "$EXTRACT_DIR"
cp -R "$EXTRACT_DIR/." "$TARGET_DIR/"

printf 'Installed Zellij themes into %s\n' "$TARGET_DIR"
printf 'Activate a multiplexer theme in config.kdl with:  theme "<slug>"\n'
printf 'For zellij terminal, merge the snippet from %s/terminal/<slug>.kdl into config.kdl.\n' "$TARGET_DIR"
