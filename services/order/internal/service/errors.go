package service

import (
	"errors"
	"fmt"

	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// translateError maps domain sentinel errors to gRPC status codes while
// keeping the domain error in the chain for tests and callers. Handlers pass
// the result through kiterrors.ToGRPC, which keeps the code and replaces the
// message with a safe public message.
func translateError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, model.ErrNotFound):
		return fmt.Errorf("%w: %w", err, status.Error(codes.NotFound, "not_found"))
	case errors.Is(err, model.ErrConflict):
		return fmt.Errorf("%w: %w", err, status.Error(codes.Aborted, "conflict"))
	case errors.Is(err, model.ErrInvalidTransition):
		return fmt.Errorf("%w: %w", err, status.Error(codes.FailedPrecondition, "failed_precondition"))
	case errors.Is(err, model.ErrInvalidArgument):
		return fmt.Errorf("%w: %w", err, status.Error(codes.InvalidArgument, "validation_failed"))
	case errors.Is(err, model.ErrUnauthenticated):
		return fmt.Errorf("%w: %w", err, status.Error(codes.Unauthenticated, "unauthenticated"))
	default:
		return err
	}
}
