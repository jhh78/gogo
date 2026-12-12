#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p build

CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -o build/gogo-darwin-arm64 ./src
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o build/gogo-linux-amd64 ./src
