#!/usr/bin/env bash
# helper: build the macdoc-ask Swift helper (helper/ask, ADR 0019).
#
# Usage:
#   scripts/helper.sh [OUTDIR]          one binary for this Mac's architecture: OUTDIR/macdoc-ask (default bin)
#   scripts/helper.sh --release OUTDIR  one binary per architecture: OUTDIR/arm64/macdoc-ask and OUTDIR/amd64/macdoc-ask
#
# It needs swiftc and a macOS 26 or later SDK (the Foundation Models
# framework). The framework is linked weakly and the deployment target is
# macOS 26, so the helper never loads on an older system; `macdoc ask` checks
# the macOS version first and says so. The helper uses no Swift macros, so the
# Command Line Tools are enough (no Xcode).
set -euo pipefail
cd "$(dirname "$0")/.."

SWIFTC=${SWIFTC:-swiftc}
SRC=helper/ask/main.swift
MIN=26.0

build() { # build ARCH OUT
	mkdir -p "$(dirname "$2")"
	"$SWIFTC" -O -parse-as-library -target "$1-apple-macos$MIN" \
		-Xlinker -weak_framework -Xlinker FoundationModels \
		"$SRC" -o "$2"
	echo "helper: built $2 ($1)"
}

case "${1:-}" in
--release)
	out=${2:?usage: helper.sh --release OUTDIR}
	build arm64 "$out/arm64/macdoc-ask"
	build x86_64 "$out/amd64/macdoc-ask"
	;;
*)
	case "$(uname -m)" in
	arm64) arch=arm64 ;;
	*) arch=x86_64 ;;
	esac
	build "$arch" "${1:-bin}/macdoc-ask"
	;;
esac
