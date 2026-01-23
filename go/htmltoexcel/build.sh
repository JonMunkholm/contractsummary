#!/bin/bash
set -e

echo "Building htmltoexcel..."

# Build for current platform
go build -o htmltoexcel .

echo "Build complete: ./htmltoexcel"
echo ""
echo "To build for other platforms:"
echo "  GOOS=darwin GOARCH=amd64 go build -o htmltoexcel-mac ."
echo "  GOOS=windows GOARCH=amd64 go build -o htmltoexcel.exe ."
echo "  GOOS=linux GOARCH=amd64 go build -o htmltoexcel-linux ."
