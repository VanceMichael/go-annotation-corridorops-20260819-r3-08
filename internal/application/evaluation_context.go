package application

import (
	"context"
	"errors"

	"corridorops/internal/fault"
)

type evaluationContextFailure struct {
	cause   error
	message string
}

func evaluationContextError(ctx context.Context) evaluationContextFailure {
	if ctx == nil {
		return evaluationContextFailure{cause: context.Canceled, message: "request context is missing"}
	}
	err := ctx.Err()
	if err == nil {
		return evaluationContextFailure{}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return evaluationContextFailure{cause: err, message: "request deadline exceeded"}
	}
	if errors.Is(err, context.Canceled) {
		return evaluationContextFailure{cause: err, message: "request canceled"}
	}
	return evaluationContextFailure{cause: err, message: "request context failed"}
}

func requireEvaluationContext(ctx context.Context) error {
	failure := evaluationContextError(ctx)
	if failure.cause == nil {
		return nil
	}
	return fault.Wrap(
		fault.CodeCanceled,
		"coordinator.evaluate",
		failure.message,
		failure.cause,
	)
}
