package llm

import (
	"context"
	"errors"
	"log"
	"math/rand"
	"net"
	"time"
)

// RetryConfig configures retry behavior for LLM requests
type RetryConfig struct {
	MaxAttempts   int           // Total attempts (including initial)
	BaseDelay     time.Duration // Initial delay before first retry
	BackoffFactor float64       // Multiplier for each subsequent retry
	JitterPercent float64       // Random jitter (0.30 = ±30%)
}

// DefaultRetryConfig returns production-ready retry settings
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:   3,
		BaseDelay:     500 * time.Millisecond,
		BackoffFactor: 2.0,
		JitterPercent: 0.30,
	}
}

// isRetryableStatus returns true for transient HTTP status codes
func isRetryableStatus(statusCode int) bool {
	switch statusCode {
	case 429, 500, 502, 503, 504:
		return true
	default:
		return false
	}
}

// isNetworkError returns true for transient network errors
func isNetworkError(err error) bool {
	if err == nil {
		return false
	}
	// Check for timeout errors (most common transient failure)
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	// Check for connection refused, reset, etc.
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return true
	}
	return false
}

// calculateDelay returns the delay for a given attempt with jitter
func calculateDelay(cfg RetryConfig, attempt int) time.Duration {
	delay := float64(cfg.BaseDelay)
	for i := 1; i < attempt; i++ {
		delay *= cfg.BackoffFactor
	}
	// Apply jitter: ±JitterPercent
	jitter := delay * cfg.JitterPercent * (2*rand.Float64() - 1)
	return time.Duration(delay + jitter)
}

// RetryableFunc is a function that returns a result, HTTP status code, and error
type RetryableFunc[T any] func() (T, int, error)

// WithRetry executes fn with retry logic according to cfg
func WithRetry[T any](ctx context.Context, cfg RetryConfig, provider string, fn RetryableFunc[T]) (T, error) {
	var lastErr error
	var zero T
	startTime := time.Now()

	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		// Check context before each attempt
		if ctx.Err() != nil {
			return zero, ctx.Err()
		}

		result, statusCode, err := fn()

		if err == nil {
			if attempt > 1 {
				log.Printf("[%s] Request succeeded on attempt %d/%d (total: %v)",
					provider, attempt, cfg.MaxAttempts, time.Since(startTime))
			}
			return result, nil
		}

		lastErr = err

		// Determine if we should retry
		shouldRetry := isRetryableStatus(statusCode) || isNetworkError(err)

		if !shouldRetry {
			log.Printf("[%s] Non-retryable error (status %d): %v",
				provider, statusCode, err)
			return zero, err
		}

		// Don't sleep after the last attempt
		if attempt < cfg.MaxAttempts {
			delay := calculateDelay(cfg, attempt)
			log.Printf("[%s] Attempt %d/%d failed (status %d): %v. Retrying in %v",
				provider, attempt, cfg.MaxAttempts, statusCode, err, delay)

			select {
			case <-time.After(delay):
				// Continue to next attempt
			case <-ctx.Done():
				return zero, ctx.Err()
			}
		}
	}

	log.Printf("[%s] Request failed after %d attempts (total: %v) retry_exhausted=true: %v",
		provider, cfg.MaxAttempts, time.Since(startTime), lastErr)

	return zero, lastErr
}
