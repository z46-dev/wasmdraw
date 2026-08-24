#!/usr/bin/env bash

set -euo pipefail

repository_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repository_root"

GOOS=js GOARCH=wasm go build -o ./ctx2d/example/public/main.wasm ./ctx2d/example/src
GOOS=js GOARCH=wasm go build -o ./webgl/example/public/main.wasm ./webgl/example/src
GOOS=js GOARCH=wasm go build -o ./webgl2/example/public/main.wasm ./webgl2/example/src
