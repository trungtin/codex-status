#!/bin/sh
set -eu

go test ./... -coverprofile=coverage.out

go tool cover -func=coverage.out

go tool cover -html=coverage.out -o coverage.html

echo "coverage report: coverage.html"
