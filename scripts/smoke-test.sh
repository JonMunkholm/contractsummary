#!/bin/bash
set -e

# Use a random high port to avoid conflicts
PORT=${PORT:-9876}

echo "Running ContractSummary smoke tests..."
echo ""

# Build
echo "1. Building application..."
go build -o /tmp/contractsummary-test ./cmd/contractsummary
echo "   ✓ Build successful"

# Start server in background on test port
echo ""
echo "2. Starting server on port $PORT..."
PORT=$PORT /tmp/contractsummary-test &
SERVER_PID=$!

# Give server time to start
sleep 2

# Function to cleanup on exit
cleanup() {
    echo ""
    echo "5. Cleaning up..."
    kill $SERVER_PID 2>/dev/null || true
    rm -f /tmp/contractsummary-test
    echo "   ✓ Cleanup complete"
}
trap cleanup EXIT

# Test health endpoint
echo ""
echo "3. Testing API endpoints..."

echo -n "   Health check: "
HEALTH=$(curl -s http://localhost:$PORT/api/health)
if echo "$HEALTH" | grep -q "ok"; then
    echo "✓ PASS"
else
    echo "✗ FAIL - Expected 'ok' in response"
    exit 1
fi

echo -n "   Status check: "
STATUS=$(curl -s http://localhost:$PORT/api/status)
if echo "$STATUS" | grep -q "document_count"; then
    echo "✓ PASS"
else
    echo "✗ FAIL - Expected 'document_count' in response"
    exit 1
fi

echo -n "   Export (no analysis): "
EXPORT_STATUS=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:$PORT/api/export/excel)
if [ "$EXPORT_STATUS" = "400" ]; then
    echo "✓ PASS (correctly returns 400)"
else
    echo "✗ FAIL - Expected 400, got $EXPORT_STATUS"
    exit 1
fi

# Test frontend is served
echo ""
echo "4. Testing frontend..."
echo -n "   Index page: "
INDEX=$(curl -s http://localhost:$PORT/)
if echo "$INDEX" | grep -q 'id="app"'; then
    echo "✓ PASS"
else
    echo "✗ FAIL - Frontend not served correctly"
    exit 1
fi

echo ""
echo "════════════════════════════════════════════"
echo "All smoke tests passed!"
echo "════════════════════════════════════════════"
