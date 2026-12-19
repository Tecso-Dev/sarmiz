package errors

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ToGRPC converts an error into a safe gRPC status error.
func ToGRPC(err error) error {
	if err == nil {
		return nil
	}

	code := codes.Internal
	message := "internal error"

	if statusErr, ok := status.FromError(err); ok {
		code = statusErr.Code()

		switch code {
		case codes.InvalidArgument:
			message = "validation_failed"
		case codes.Unauthenticated:
			message = "unauthenticated"
		case codes.PermissionDenied:
			message = "permission_denied"
		case codes.NotFound:
			message = "not_found"
		case codes.AlreadyExists, codes.Aborted:
			message = "conflict"
		case codes.FailedPrecondition:
			message = "failed_precondition"
		case codes.ResourceExhausted:
			message = "rate_limited"
		case codes.Unimplemented:
			message = "not_implemented"
		case codes.Unavailable, codes.DeadlineExceeded:
			message = "unavailable"
		default:
			code = codes.Internal
			message = "internal error"
		}
	}

	return status.Error(code, message)
}
