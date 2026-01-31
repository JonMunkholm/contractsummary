package llm

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

func TestIsRetryableStatus(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		want       bool
	}{
		// Retryable status codes
		{"rate limit 429", 429, true},
		{"internal server error 500", 500, true},
		{"bad gateway 502", 502, true},
		{"service unavailable 503", 503, true},
		{"gateway timeout 504", 504, true},

		// Non-retryable status codes
		{"success 200", 200, false},
		{"bad request 400", 400, false},
		{"unauthorized 401", 401, false},
		{"forbidden 403", 403, false},
		{"not found 404", 404, false},
		{"conflict 409", 409, false},
		{"unprocessable entity 422", 422, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isRetryableStatus(tt.statusCode)
			if got != tt.want {
				t.Errorf("isRetryableStatus(%d) = %v, want %v", tt.statusCode, got, tt.want)
			}
		})
	}
}

func TestIsNetworkError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"nil error", nil, false},
		{"regular error", errors.New("some error"), false},
		{"timeout error", &mockTimeoutError{timeout: true}, true},
		{"non-timeout network error", &mockTimeoutError{timeout: false}, false},
		{"op error", &net.OpError{Op: "dial", Err: errors.New("connection refused")}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isNetworkError(tt.err)
			if got != tt.want {
				t.Errorf("isNetworkError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

// mockTimeoutError implements net.Error for testing
type mockTimeoutError struct {
	timeout bool
}

func (e *mockTimeoutError) Error() string   { return "mock network error" }
func (e *mockTimeoutError) Timeout() bool   { return e.timeout }
func (e *mockTimeoutError) Temporary() bool { return false }

func TestCalculateDelay(t *testing.T) {
	cfg := RetryConfig{
		MaxAttempts:   3,
		BaseDelay:     100 * time.Millisecond,
		BackoffFactor: 2.0,
		JitterPercent: 0.0, // No jitter for predictable testing
	}

	tests := []struct {
		name     string
		attempt  int
		expected time.Duration
	}{
		{"first retry", 1, 100 * time.Millisecond},
		{"second retry", 2, 200 * time.Millisecond},
		{"third retry", 3, 400 * time.Millisecond},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateDelay(cfg, tt.attempt)
			if got != tt.expected {
				t.Errorf("calculateDelay(cfg, %d) = %v, want %v", tt.attempt, got, tt.expected)
			}
		})
	}
}

func TestCalculateDelayWithJitter(t *testing.T) {
	cfg := RetryConfig{
		MaxAttempts:   3,
		BaseDelay:     100 * time.Millisecond,
		BackoffFactor: 2.0,
		JitterPercent: 0.30, // ±30% jitter
	}

	// Run multiple times to verify jitter is applied
	for i := 0; i < 10; i++ {
		delay := calculateDelay(cfg, 1)
		// With 30% jitter, delay should be between 70ms and 130ms
		min := 70 * time.Millisecond
		max := 130 * time.Millisecond
		if delay < min || delay > max {
			t.Errorf("calculateDelay with jitter = %v, want between %v and %v", delay, min, max)
		}
	}
}

func TestWithRetry_ImmediateSuccess(t *testing.T) {
	ctx := context.Background()
	cfg := DefaultRetryConfig()
	calls := 0

	result, err := WithRetry(ctx, cfg, "test", func() (string, int, error) {
		calls++
		return "success", 200, nil
	})

	if err != nil {
		t.Errorf("WithRetry returned error: %v", err)
	}
	if result != "success" {
		t.Errorf("WithRetry returned %q, want %q", result, "success")
	}
	if calls != 1 {
		t.Errorf("function called %d times, want 1", calls)
	}
}

func TestWithRetry_RetryOnTransientError(t *testing.T) {
	ctx := context.Background()
	cfg := RetryConfig{
		MaxAttempts:   3,
		BaseDelay:     1 * time.Millisecond, // Short delay for testing
		BackoffFactor: 2.0,
		JitterPercent: 0.0,
	}
	calls := 0

	result, err := WithRetry(ctx, cfg, "test", func() (string, int, error) {
		calls++
		if calls < 3 {
			return "", 503, errors.New("service unavailable")
		}
		return "success", 200, nil
	})

	if err != nil {
		t.Errorf("WithRetry returned error: %v", err)
	}
	if result != "success" {
		t.Errorf("WithRetry returned %q, want %q", result, "success")
	}
	if calls != 3 {
		t.Errorf("function called %d times, want 3", calls)
	}
}

func TestWithRetry_ExhaustsRetries(t *testing.T) {
	ctx := context.Background()
	cfg := RetryConfig{
		MaxAttempts:   3,
		BaseDelay:     1 * time.Millisecond,
		BackoffFactor: 2.0,
		JitterPercent: 0.0,
	}
	calls := 0

	_, err := WithRetry(ctx, cfg, "test", func() (string, int, error) {
		calls++
		return "", 503, errors.New("service unavailable")
	})

	if err == nil {
		t.Error("WithRetry should return error after exhausting retries")
	}
	if calls != 3 {
		t.Errorf("function called %d times, want 3", calls)
	}
}

func TestWithRetry_NoRetryOnNonRetryableError(t *testing.T) {
	ctx := context.Background()
	cfg := RetryConfig{
		MaxAttempts:   3,
		BaseDelay:     1 * time.Millisecond,
		BackoffFactor: 2.0,
		JitterPercent: 0.0,
	}
	calls := 0

	_, err := WithRetry(ctx, cfg, "test", func() (string, int, error) {
		calls++
		return "", 400, errors.New("bad request")
	})

	if err == nil {
		t.Error("WithRetry should return error for non-retryable status")
	}
	if calls != 1 {
		t.Errorf("function called %d times, want 1 (no retry for 400)", calls)
	}
}

func TestWithRetry_RespectsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cfg := RetryConfig{
		MaxAttempts:   5,
		BaseDelay:     100 * time.Millisecond,
		BackoffFactor: 2.0,
		JitterPercent: 0.0,
	}
	calls := 0

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	_, err := WithRetry(ctx, cfg, "test", func() (string, int, error) {
		calls++
		return "", 503, errors.New("service unavailable")
	})

	if !errors.Is(err, context.Canceled) {
		t.Errorf("WithRetry returned %v, want context.Canceled", err)
	}
	// Should have made 1-2 calls before cancellation
	if calls < 1 || calls > 2 {
		t.Errorf("function called %d times, expected 1-2 before cancellation", calls)
	}
}

func TestWithRetry_RetryOn429RateLimit(t *testing.T) {
	ctx := context.Background()
	cfg := RetryConfig{
		MaxAttempts:   3,
		BaseDelay:     1 * time.Millisecond,
		BackoffFactor: 2.0,
		JitterPercent: 0.0,
	}
	calls := 0

	result, err := WithRetry(ctx, cfg, "test", func() (string, int, error) {
		calls++
		if calls < 2 {
			return "", 429, errors.New("rate limited")
		}
		return "success", 200, nil
	})

	if err != nil {
		t.Errorf("WithRetry returned error: %v", err)
	}
	if result != "success" {
		t.Errorf("WithRetry returned %q, want %q", result, "success")
	}
	if calls != 2 {
		t.Errorf("function called %d times, want 2", calls)
	}
}

func TestWithRetry_RetryOnNetworkTimeout(t *testing.T) {
	ctx := context.Background()
	cfg := RetryConfig{
		MaxAttempts:   3,
		BaseDelay:     1 * time.Millisecond,
		BackoffFactor: 2.0,
		JitterPercent: 0.0,
	}
	calls := 0

	result, err := WithRetry(ctx, cfg, "test", func() (string, int, error) {
		calls++
		if calls < 2 {
			return "", 0, &mockTimeoutError{timeout: true}
		}
		return "success", 200, nil
	})

	if err != nil {
		t.Errorf("WithRetry returned error: %v", err)
	}
	if result != "success" {
		t.Errorf("WithRetry returned %q, want %q", result, "success")
	}
	if calls != 2 {
		t.Errorf("function called %d times, want 2", calls)
	}
}
