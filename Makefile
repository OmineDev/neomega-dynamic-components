GO ?= go
PACKAGE ?= ./repeater

.PHONY: build
build:
	GO="$(GO)" GOOS="$(GOOS)" GOARCH="$(GOARCH)" ./build.sh -package "$(PACKAGE)" -out "$(OUT)" "$(TARGET)"
