package errors

import (
	stderrors "errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestToGRPC(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		input       error
		wantCode    codes.Code
		wantMessage string
	}{
		{
			name:        "nil error",
			input:       nil,
			wantCode:    codes.OK,
			wantMessage: "",
		},
		{
			name:        "invalid argument",
			input:       status.Error(codes.InvalidArgument, "bad input"),
			wantCode:    codes.InvalidArgument,
			wantMessage: "validation_failed",
		},
		{
			name:        "unauthenticated",
			input:       status.Error(codes.Unauthenticated, "private detail"),
			wantCode:    codes.Unauthenticated,
			wantMessage: "unauthenticated",
		},
		{
			name:        "permission denied",
			input:       status.Error(codes.PermissionDenied, "private detail"),
			wantCode:    codes.PermissionDenied,
			wantMessage: "permission_denied",
		},
		{
			name:        "not found",
			input:       status.Error(codes.NotFound, "private detail"),
			wantCode:    codes.NotFound,
			wantMessage: "not_found",
		},
		{
			name:        "already exists",
			input:       status.Error(codes.AlreadyExists, "private detail"),
			wantCode:    codes.AlreadyExists,
			wantMessage: "conflict",
		},
		{
			name:        "aborted",
			input:       status.Error(codes.Aborted, "private detail"),
			wantCode:    codes.Aborted,
			wantMessage: "conflict",
		},
		{
			name:        "failed precondition",
			input:       status.Error(codes.FailedPrecondition, "private detail"),
			wantCode:    codes.FailedPrecondition,
			wantMessage: "failed_precondition",
		},
		{
			name:        "resource exhausted",
			input:       status.Error(codes.ResourceExhausted, "private detail"),
			wantCode:    codes.ResourceExhausted,
			wantMessage: "rate_limited",
		},
		{
			name:        "unimplemented",
			input:       status.Error(codes.Unimplemented, "private detail"),
			wantCode:    codes.Unimplemented,
			wantMessage: "not_implemented",
		},
		{
			name:        "unavailable",
			input:       status.Error(codes.Unavailable, "private detail"),
			wantCode:    codes.Unavailable,
			wantMessage: "unavailable",
		},
		{
			name:        "deadline exceeded",
			input:       status.Error(codes.DeadlineExceeded, "private detail"),
			wantCode:    codes.DeadlineExceeded,
			wantMessage: "unavailable",
		},
		{
			name:        "unknown domain error",
			input:       stderrors.New("SQL password leaked"),
			wantCode:    codes.Internal,
			wantMessage: "internal error",
		},
		{
			name:        "unknown gRPC code",
			input:       status.Error(codes.DataLoss, "private detail"),
			wantCode:    codes.Internal,
			wantMessage: "internal error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := ToGRPC(tt.input)
			if tt.input == nil {
				if got != nil {
					t.Fatalf("ToGRPC(nil) = %v, want nil", got)
				}
				return
			}

			gotStatus, ok := status.FromError(got)
			if !ok {
				t.Fatalf("ToGRPC() returned a non-status error: %v", got)
			}

			if gotStatus.Code() != tt.wantCode {
				t.Errorf("code = %s, want %s", gotStatus.Code(), tt.wantCode)
			}

			if gotStatus.Message() != tt.wantMessage {
				t.Errorf("message = %q, want %q", gotStatus.Message(), tt.wantMessage)
			}
		})
	}
}
