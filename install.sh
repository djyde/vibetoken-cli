#!/bin/sh
# Install the imgplug CLI from GitHub Releases.
#
#   curl -fsSL https://vt-cli.lutaonan.com/install.sh | bash
#
# Environment:
#   IMGPLUG_VERSION      release tag to install, such as v0.1.0 (default: latest)
#   IMGPLUG_INSTALL_DIR  where to put the binary (default: $HOME/.local/bin)
#   IMGPLUG_DOWNLOAD_URL base URL holding the release files, for a mirror
#                          (default: the GitHub release for IMGPLUG_VERSION)
#
# The archive's SHA-256 is checked against the release's checksums.txt.

set -eu

REPO="djyde/vibetoken-cli"
BIN="imgplug"
VERSION="${IMGPLUG_VERSION:-latest}"
INSTALL_DIR="${IMGPLUG_INSTALL_DIR:-$HOME/.local/bin}"

err() {
	printf 'error: %s\n' "$*" >&2
	exit 1
}

need() {
	command -v "$1" >/dev/null 2>&1 || err "$1 is required"
}

download() { # url dest
	if command -v curl >/dev/null 2>&1; then
		curl -fsSL --retry 3 -o "$2" "$1"
	elif command -v wget >/dev/null 2>&1; then
		wget -q -O "$2" "$1"
	else
		err "curl or wget is required"
	fi
}

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d' ' -f1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d' ' -f1
	else
		err "sha256sum or shasum is required to verify the download"
	fi
}

main() {
	need uname
	need tar

	case "$(uname -s)" in
	Linux) os=linux ;;
	Darwin) os=darwin ;;
	MINGW* | MSYS* | CYGWIN*) err "on Windows, run in PowerShell: irm https://vt-cli.lutaonan.com/install.ps1 | iex" ;;
	*) err "unsupported OS: $(uname -s)" ;;
	esac

	case "$(uname -m)" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) err "unsupported CPU architecture: $(uname -m)" ;;
	esac
	# Rosetta 2 reports x86_64; prefer the native build on Apple silicon.
	if [ "$os" = darwin ] && [ "$arch" = amd64 ] && [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || echo 0)" = 1 ]; then
		arch=arm64
	fi

	if [ -n "${IMGPLUG_DOWNLOAD_URL:-}" ]; then
		base="${IMGPLUG_DOWNLOAD_URL%/}"
	elif [ "$VERSION" = latest ]; then
		base="https://github.com/$REPO/releases/latest/download"
	else
		base="https://github.com/$REPO/releases/download/$VERSION"
	fi
	archive="${BIN}_${os}_${arch}.tar.gz"

	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT INT TERM

	printf 'Downloading %s (%s)...\n' "$archive" "$VERSION"
	download "$base/$archive" "$tmp/$archive" || err "download failed: $base/$archive"
	download "$base/checksums.txt" "$tmp/checksums.txt" || err "download failed: $base/checksums.txt"

	expected="$(awk -v f="$archive" '$2 == f || $2 == "*"f { print $1 }' "$tmp/checksums.txt")"
	[ -n "$expected" ] || err "$archive is not listed in checksums.txt"
	actual="$(sha256 "$tmp/$archive")"
	[ "$expected" = "$actual" ] || err "checksum mismatch for $archive (expected $expected, got $actual)"

	tar -xzf "$tmp/$archive" -C "$tmp" "$BIN"
	mkdir -p "$INSTALL_DIR"
	if [ -w "$INSTALL_DIR" ]; then
		install -m 0755 "$tmp/$BIN" "$INSTALL_DIR/$BIN" 2>/dev/null || { cp "$tmp/$BIN" "$INSTALL_DIR/$BIN" && chmod 0755 "$INSTALL_DIR/$BIN"; }
	else
		printf 'Installing to %s requires sudo.\n' "$INSTALL_DIR"
		sudo install -m 0755 "$tmp/$BIN" "$INSTALL_DIR/$BIN"
	fi

	printf 'Installed %s\n' "$("$INSTALL_DIR/$BIN" version 2>/dev/null || echo "$INSTALL_DIR/$BIN")"
	case ":$PATH:" in
	*":$INSTALL_DIR:"*) ;;
	*)
		printf '\n%s is not on your PATH. Add it with:\n\n' "$INSTALL_DIR"
		printf '  echo '\''export PATH="%s:$PATH"'\'' >> ~/.%src\n\n' "$INSTALL_DIR" "$(basename "${SHELL:-sh}")"
		;;
	esac
	printf 'Next: imgplug provider add vibetoken\n'
}

main "$@"
