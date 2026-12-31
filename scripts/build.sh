#!/bin/sh
# apps/<name> を Wasm にビルドし、Workers 用の JS と一緒に apps/<name>/build に出力する。
set -eu
cd "$(dirname "$0")/.."

out="apps/$1/build"
go tool workers-assets-gen -mode=go -o "$out"
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -trimpath -o "$out/app.wasm" "./apps/$1"
