#!/usr/bin/env sh
set -eu

PREFIX="${PREFIX:-$HOME/.local}"
BINDIR="$PREFIX/bin"

mkdir -p "$BINDIR"
go build -o "$BINDIR/codex-auth-tui" .
ln -sf "$BINDIR/codex-auth-tui" "$BINDIR/codauth"
xattr -d com.apple.quarantine "$BINDIR/codex-auth-tui" 2>/dev/null || true
xattr -d com.apple.provenance "$BINDIR/codex-auth-tui" 2>/dev/null || true

printf 'Installed codex-auth-tui and codauth to %s\n' "$BINDIR"
printf 'If needed, add this to your shell profile:\n'
printf '  export PATH="%s:$PATH"\n' "$BINDIR"
