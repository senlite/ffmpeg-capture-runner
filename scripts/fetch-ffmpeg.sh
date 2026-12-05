#!/usr/bin/env bash
# SPDX-License-Identifier: MIT
# Download the pinned ffmpeg build and reject it when the SHA-256 does not match.
set -eu
cd "$(dirname "$0")/.."

# Git Bash passes /c/Users/... paths. Go on Windows wants C:/Users/...
winpath() {
  case "$1" in
    /[a-zA-Z]/*)
      drive=$(printf '%s' "$1" | cut -c2)
      rest=$(printf '%s' "$1" | cut -c3-)
      printf '%s:%s' "$drive" "$rest"
      ;;
    *)
      printf '%s' "$1"
      ;;
  esac
}

LOCK="packaging/ffmpeg.lock.json"
DEST="tools/ffmpeg"
PLATFORM=""
while [ $# -gt 0 ]; do
  case "$1" in
    --lock)
      LOCK=$(winpath "$2")
      shift 2
      ;;
    --dest)
      DEST=$(winpath "$2")
      shift 2
      ;;
    --platform)
      PLATFORM=$2
      shift 2
      ;;
    *)
      echo "unknown argument $1" >&2
      exit 2
      ;;
  esac
done

if [ -n "$PLATFORM" ]; then
  exec go run ./scripts/fetchffmpeg --lock "$LOCK" --dest "$DEST" --platform "$PLATFORM"
fi
exec go run ./scripts/fetchffmpeg --lock "$LOCK" --dest "$DEST"
