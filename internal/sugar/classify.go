package sugar

import (
	"errors"
	"fmt"
	"strings"
)

var ErrRetryable = errors.New("sugarmill retryable")

func WrapRetryable(op string, err error) error {
	if err == nil {
		return nil
	}
	if strings.TrimSpace(op) == "" {
		op = "op"
	}
	return fmt.Errorf("%s: %w", op, ErrRetryable)
}

func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	for err != nil {
		if errors.Is(err, ErrRetryable) {
			return true
		}
		err = errors.Unwrap(err)
	}
	return false
}

func ClassifyOutcome(err error) string {
	if err == nil {
		return "ok"
	}
	if IsRetryable(err) {
		return "retry"
	}
	if errors.Is(err, ErrRetryable) {
		return "retry"
	}
	return "terminal"
}
