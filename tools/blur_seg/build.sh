#!/usr/bin/env sh

GOOS=linux GOARCH=amd64 go build -o blur-seg.bin blur-seg.go

GOOS=windows GOARCH=amd64 go build -o blur-seg.exe blur-seg.go
