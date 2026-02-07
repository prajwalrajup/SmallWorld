package retry

import (
	"context"
	"fmt"
	"log/slog"
	"time"
)

// Config holds retry configuration
type Config struct {
	MaxAttempts  int           // Maximum number of retry attempts
	InitialDelay time.Duration // Initial delay before first retry
	MaxDelay     time.Duration // Maximum delay between retries
	Multiplier   float64       // Backoff multiplier
}

// DefaultConfig returns a default retry configuration
func DefaultConfig() Config {
	return Config{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     5 * time.Second,
		Multiplier:   2.0,
	}
}

// Operation is a function that can be retried
type Operation func(ctx context.Context) error

// Do executes an operation with exponential backoff retry logic
func Do(ctx context.Context, cfg Config, logger *slog.Logger, operationName string, op Operation) error {
	if logger == nil {
		logger = slog.Default()
	}

	var lastErr error
	delay := cfg.InitialDelay

	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		// Execute the operation
		err := op(ctx)
		if err == nil {
			// Success
			if attempt > 1 {
				logger.Info("operation succeeded after retry",
					"operation", operationName,
					"attempt", attempt,
					"total_attempts", cfg.MaxAttempts)
			}
			return nil
		}

		lastErr = err

		// Check if we should retry
		if attempt >= cfg.MaxAttempts {
			logger.Error("operation failed after all retry attempts",
				"operation", operationName,
				"attempts", cfg.MaxAttempts,
				"error", err)
			return fmt.Errorf("operation %s failed after %d attempts: %w", operationName, cfg.MaxAttempts, err)
		}

		// Check if context is cancelled
		if ctx.Err() != nil {
			logger.Warn("operation cancelled during retry",
				"operation", operationName,
				"attempt", attempt,
				"error", ctx.Err())
			return fmt.Errorf("operation %s cancelled: %w", operationName, ctx.Err())
		}

		// Log retry attempt
		logger.Warn("operation failed, retrying",
			"operation", operationName,
			"attempt", attempt,
			"max_attempts", cfg.MaxAttempts,
			"delay_ms", delay.Milliseconds(),
			"error", err)

		// Wait before retrying
		select {
		case <-time.After(delay):
			// Continue to next attempt
		case <-ctx.Done():
			return fmt.Errorf("operation %s cancelled during backoff: %w", operationName, ctx.Err())
		}

		// Calculate next delay with exponential backoff
		delay = time.Duration(float64(delay) * cfg.Multiplier)
		if delay > cfg.MaxDelay {
			delay = cfg.MaxDelay
		}
	}

	return lastErr
}

// DoWithResult executes an operation that returns a result with exponential backoff retry logic
func DoWithResult[T any](ctx context.Context, cfg Config, logger *slog.Logger, operationName string, op func(ctx context.Context) (T, error)) (T, error) {
	if logger == nil {
		logger = slog.Default()
	}

	var result T
	var lastErr error
	delay := cfg.InitialDelay

	for attempt := 1; attempt <= cfg.MaxAttempts; attempt++ {
		// Execute the operation
		res, err := op(ctx)
		if err == nil {
			// Success
			if attempt > 1 {
				logger.Info("operation succeeded after retry",
					"operation", operationName,
					"attempt", attempt,
					"total_attempts", cfg.MaxAttempts)
			}
			return res, nil
		}

		lastErr = err

		// Check if we should retry
		if attempt >= cfg.MaxAttempts {
			logger.Error("operation failed after all retry attempts",
				"operation", operationName,
				"attempts", cfg.MaxAttempts,
				"error", err)
			return result, fmt.Errorf("operation %s failed after %d attempts: %w", operationName, cfg.MaxAttempts, err)
		}

		// Check if context is cancelled
		if ctx.Err() != nil {
			logger.Warn("operation cancelled during retry",
				"operation", operationName,
				"attempt", attempt,
				"error", ctx.Err())
			return result, fmt.Errorf("operation %s cancelled: %w", operationName, ctx.Err())
		}

		// Log retry attempt
		logger.Warn("operation failed, retrying",
			"operation", operationName,
			"attempt", attempt,
			"max_attempts", cfg.MaxAttempts,
			"delay_ms", delay.Milliseconds(),
			"error", err)

		// Wait before retrying
		select {
		case <-time.After(delay):
			// Continue to next attempt
		case <-ctx.Done():
			return result, fmt.Errorf("operation %s cancelled during backoff: %w", operationName, ctx.Err())
		}

		// Calculate next delay with exponential backoff
		delay = time.Duration(float64(delay) * cfg.Multiplier)
		if delay > cfg.MaxDelay {
			delay = cfg.MaxDelay
		}
	}

	return result, lastErr
}
