#!/usr/bin/env bash
# Install Notewiz for the current user. Safe to run as a GitHub guest:
#   curl -fsSL https://raw.githubusercontent.com/scottfeldman/notewiz/master/install.sh | bash
set -euo pipefail

need() {
	if ! command -v "$1" >/dev/null 2>&1; then
		echo "Notewiz needs $1." >&2
		exit 1
	fi
}

need curl
need tar
need go
need gcc
need pkg-config

if ! pkg-config --exists alsa freetype2; then
	echo "Notewiz needs the ALSA and FreeType development files." >&2
	exit 1
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

curl -fsSL https://github.com/scottfeldman/notewiz/archive/refs/heads/master.tar.gz | tar -xz -C "$tmp"
src="$tmp/notewiz-master"
cd "$src"

# Gio asks for Vulkan headers that Omarchy does not ship. The OpenGL path is enough.
go build -tags novulkan -o notewiz ./cmd/notewiz

install -Dm755 notewiz "$HOME/.local/bin/notewiz"
install -Dm644 share/notewiz.desktop "$HOME/.local/share/applications/notewiz.desktop"
install -Dm644 share/notewiz.svg "$HOME/.local/share/icons/hicolor/scalable/apps/notewiz.svg"

if command -v update-desktop-database >/dev/null 2>&1; then
	update-desktop-database "$HOME/.local/share/applications" >/dev/null 2>&1 || true
fi

echo "Notewiz is installed. Open the Omarchy app launcher and run Notewiz."
