@echo off
setlocal
cd /d "%~dp0" || exit /b 1
set "OMG_TARGET_OS=%GOOS%"
set "OMG_TARGET_ARCH=%GOARCH%"
for %%v in (GOOS GOARCH GOFLAGS GOEXPERIMENT GOAMD64 GOARM64) do set "%%v="
set "GOENV=off"
set "GO111MODULE=off"
set "GOTOOLCHAIN=local"
set "CGO_ENABLED=0"
if not defined GO set "GO=go"
"%GO%" run ./scripts/build.go %*
exit /b %errorlevel%
