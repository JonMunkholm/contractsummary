#!/bin/bash
set -e

echo "Building frontend..."
cd frontend
npm run build
cd ..

echo "Copying frontend to server..."
rm -rf internal/server/dist
cp -r frontend/dist internal/server/dist

echo "Building Go binary..."
go build -o contractsummary ./cmd/contractsummary

echo "Build complete: ./contractsummary"
