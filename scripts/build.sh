#!/bin/sh
# apps/<name> を Wasm にビルドし、Workers 用の JS と一緒に apps/<name>/build に出力する。
set -eu
cd "$(dirname "$0")/.."

out="apps/$1/build"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

# コンパイルに失敗したときに前回の出力を残すよう、先に Go をビルドする
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -trimpath -o "$tmp/app.wasm" "./apps/$1"
# workers-assets-gen は出力先を空にしてから書き込む
go tool workers-assets-gen -mode=go -o "$out"
mv "$tmp/app.wasm" "$out/app.wasm"
