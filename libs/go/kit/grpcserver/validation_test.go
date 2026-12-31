package grpcserver

import (
	"context"
	"errors"
	"testing"

	"buf.build/gen/go/bufbuild/protovalidate/protocolbuffers/go/buf/validate"
	"buf.build/go/protovalidate"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/emptypb"
)

type stubValidator struct {
	calls int
	err   error
}

func (v *stubValidator) Validate(proto.Message, ...protovalidate.ValidationOption) error {
	v.calls++
	return v.err
}

func validationViolationsError() *protovalidate.ValidationError {
	return &protovalidate.ValidationError{
		Violations: []*protovalidate.Violation{
			{
				Proto: validate.Violation_builder{
					RuleId:  proto.String("string.uuid"),
					Message: proto.String("value is not a valid UUID"),
				}.Build(),
			},
		},
	}
}

func TestValidationUnaryInterceptor(t *testing.T) {
	t.Parallel()

	info := &grpc.UnaryServerInfo{FullMethod: "/sarmiz.test.v1.Test/Call"}

	tests := []struct {
		name        string
		validator   *stubValidator
		wantCode    codes.Code
		wantHandled bool
		wantRuleID  string
	}{
		{
			name:        "valid request reaches the handler",
			validator:   &stubValidator{},
			wantCode:    codes.OK,
			wantHandled: true,
		},
		{
			name: "invalid request is rejected with the violations detail",
			validator: &stubValidator{
				err: validationViolationsError(),
			},
			wantCode:    codes.InvalidArgument,
			wantHandled: false,
			wantRuleID:  "string.uuid",
		},
		{
			name: "validator setup failure is an internal error",
			validator: &stubValidator{
				err: errors.New("cel rule failed to compile"),
			},
			wantCode:    codes.Internal,
			wantHandled: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			handled := false
			interceptor := validationUnaryInterceptor(tt.validator)
			_, err := interceptor(
				context.Background(),
				&emptypb.Empty{},
				info,
				func(context.Context, any) (any, error) {
					handled = true
					return &emptypb.Empty{}, nil
				},
			)

			if tt.validator.calls != 1 {
				t.Fatalf("validator calls = %d, want 1", tt.validator.calls)
			}
			if handled != tt.wantHandled {
				t.Fatalf("handler called = %v, want %v", handled, tt.wantHandled)
			}
			if got := status.Code(err); got != tt.wantCode {
				t.Fatalf("status code = %s, want %s (err: %v)", got, tt.wantCode, err)
			}
			if tt.wantRuleID == "" {
				return
			}

			details := status.Convert(err).Details()
			if len(details) != 1 {
				t.Fatalf("status details = %d, want 1", len(details))
			}
			violations, ok := details[0].(*validate.Violations)
			if !ok {
				t.Fatalf("detail type = %T, want *validate.Violations", details[0])
			}
			if len(violations.GetViolations()) != 1 {
				t.Fatalf("violations = %d, want 1", len(violations.GetViolations()))
			}
			if got := violations.GetViolations()[0].GetRuleId(); got != tt.wantRuleID {
				t.Fatalf("rule id = %q, want %q", got, tt.wantRuleID)
			}
		})
	}
}

type fakeServerStream struct {
	grpc.ServerStream
}

func (s *fakeServerStream) Context() context.Context {
	return context.Background()
}

func (s *fakeServerStream) RecvMsg(any) error {
	return nil
}

func TestValidationStreamInterceptorRejectsInvalidMessage(t *testing.T) {
	t.Parallel()

	validator := &stubValidator{err: validationViolationsError()}
	interceptor := validationStreamInterceptor(validator)

	err := interceptor(
		nil,
		&fakeServerStream{},
		&grpc.StreamServerInfo{FullMethod: "/sarmiz.test.v1.Test/Watch"},
		func(_ any, stream grpc.ServerStream) error {
			return stream.RecvMsg(&emptypb.Empty{})
		},
	)

	if got := status.Code(err); got != codes.InvalidArgument {
		t.Fatalf("status code = %s, want %s (err: %v)", got, codes.InvalidArgument, err)
	}
	if validator.calls != 1 {
		t.Fatalf("validator calls = %d, want 1", validator.calls)
	}
	details := status.Convert(err).Details()
	if len(details) != 1 {
		t.Fatalf("status details = %d, want 1", len(details))
	}
	if _, ok := details[0].(*validate.Violations); !ok {
		t.Fatalf("detail type = %T, want *validate.Violations", details[0])
	}
}
