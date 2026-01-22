#!/bin/bash
set -e

VERSION=${1:-"dev"}
BUILD_DIR="dist"

echo "Building ContractSummary v${VERSION}..."
echo ""

# Build frontend
echo "Step 1/3: Building frontend..."
cd frontend
npm ci --silent
npm run build --silent
cd ..
echo "  ✓ Frontend built"

# Copy frontend to embed directory
echo ""
echo "Step 2/3: Preparing embedded assets..."
rm -rf internal/server/frontend
cp -r frontend/dist internal/server/frontend
echo "  ✓ Frontend copied to internal/server/frontend"

# Build for each platform
echo ""
echo "Step 3/3: Building binaries..."
mkdir -p ${BUILD_DIR}

# Linux AMD64
echo "  Building linux/amd64..."
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-linux-amd64 ./cmd/contractsummary

# Linux ARM64
echo "  Building linux/arm64..."
GOOS=linux GOARCH=arm64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-linux-arm64 ./cmd/contractsummary

# macOS AMD64
echo "  Building darwin/amd64..."
GOOS=darwin GOARCH=amd64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-darwin-amd64 ./cmd/contractsummary

# macOS ARM64 (Apple Silicon)
echo "  Building darwin/arm64..."
GOOS=darwin GOARCH=arm64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-darwin-arm64 ./cmd/contractsummary

# Windows AMD64
echo "  Building windows/amd64..."
GOOS=windows GOARCH=amd64 go build -ldflags "-X main.Version=${VERSION}" \
  -o ${BUILD_DIR}/contractsummary-windows-amd64.exe ./cmd/contractsummary

echo ""
echo "════════════════════════════════════════════"
echo "Build complete! Binaries in ${BUILD_DIR}/"
echo "════════════════════════════════════════════"
ls -lh ${BUILD_DIR}/
