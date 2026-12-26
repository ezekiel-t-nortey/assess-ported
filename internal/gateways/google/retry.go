package google

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"google.golang.org/api/googleapi"
)

const (
	maxRetries     = 5
	initialBackoff = 1 * time.Second
	maxBackoff     = 16 * time.Second
)

func withGoogleRetry(ctx context.Context, operation string, fn func() error) error {

	var lastErr error

	for attempt := 0; attempt <= maxRetries; attempt++ {

		if err := ctx.Err(); err != nil {
			return err
		}

		err := fn()
		if err == nil {
			return nil
		}

		lastErr = err

		if !isRetryableGoogleError(err) {
			return fmt.Errorf("%s: %w", operation, err)
		}

		if attempt == maxRetries {
			break
		}

		backoff := min(initialBackoff*time.Duration(1<<attempt), maxBackoff)

		// Add jitter so repeated requests don't all hit Google simultaneously.
		jitter := time.Duration(rand.Int63n(int64(backoff / 2)))

		delay := backoff + jitter

		select {
		case <-ctx.Done():
			return ctx.Err()

		case <-time.After(delay):
		}
	}

	return fmt.Errorf(
		"%s failed after %d retries: %w",
		operation,
		maxRetries,
		lastErr,
	)
}

func isRetryableGoogleError(err error) bool {

	googleErr, ok := err.(*googleapi.Error)
	if !ok {
		return false
	}

	switch googleErr.Code {
	case
		http.StatusInternalServerError, // 500
		http.StatusBadGateway,          // 502
		http.StatusServiceUnavailable,  // 503
		http.StatusGatewayTimeout:      // 504
		return true
	}

	// Some quota/rate-limit errors should also be retried.
	switch googleErr.Code {
	case http.StatusTooManyRequests:
		return true
	}

	return false
}
