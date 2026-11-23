#!/bin/sh
set -eu
cd "$(dirname "$0")"
# Bootstrap only the standard-library driver, on the build machine's own OS/arch.
export OMG_TARGET_OS="${GOOS:-}" OMG_TARGET_ARCH="${GOARCH:-}"
unset GOOS GOARCH GOFLAGS GOEXPERIMENT GOAMD64 GOARM64
export GOENV=off GO111MODULE=off GOTOOLCHAIN=local CGO_ENABLED=0
exec "${GO:-go}" run ./scripts/build.go "$@"
