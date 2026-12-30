#!/bin/sh
# Go without installing it: runs the go command in a container, as you.
cd "$(dirname "$0")/.." || exit 1
mkdir -p "$HOME/.cache/judoshiai-go"
exec docker run --rm -u "$(id -u):$(id -g)" -e HOME=/cache -e GOCACHE=/cache/build -e GOPATH=/cache/go \
  -e GOOS -e GOARCH -e CGO_ENABLED="${CGO_ENABLED:-0}" -v "$HOME/.cache/judoshiai-go:/cache" -v "$PWD:/src" -w /src golang:1.26 go "$@"
