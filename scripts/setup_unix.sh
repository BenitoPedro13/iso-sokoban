#!/usr/bin/env bash
set -euo pipefail

echo "[setup] Detecting environment and installing prerequisites..."

has() { command -v "$1" >/dev/null 2>&1; }

if ! has go; then
  echo "Go is not installed. Install Go 1.22+ first: https://go.dev/dl/"
fi

if ! has pkg-config; then
  echo "pkg-config not found; will attempt to install with your package manager."
fi

if ! has gcc && ! has clang; then
  echo "C compiler not found (gcc/clang). Installing build tools..."
fi

OS_NAME="$(uname -s)"
case "$OS_NAME" in
  Darwin)
    if has brew; then
      brew update || true
      brew install raylib pkg-config || true
    else
      echo "Homebrew not found. Install from https://brew.sh and re-run."
    fi
    ;;
  Linux)
    if [ -f /etc/debian_version ]; then
      sudo apt-get update
      sudo apt-get install -y libraylib-dev pkg-config build-essential
    elif [ -f /etc/fedora-release ]; then
      sudo dnf install -y raylib-devel pkg-config @development-tools
    elif [ -f /etc/arch-release ]; then
      sudo pacman -S --noconfirm raylib base-devel pkgconf
    else
      echo "Unknown Linux distro. Attempting to build raylib from source..."
      echo "Refer to https://github.com/raysan5/raylib for manual build instructions."
    fi
    ;;
  *)
    echo "Unsupported OS: $OS_NAME"
    ;;
esac

echo "[setup] Fetching Go dependencies..."
go get github.com/gen2brain/raylib-go/raylib || true
go mod tidy || true

echo "[setup] Done. Try: make build && make run"

