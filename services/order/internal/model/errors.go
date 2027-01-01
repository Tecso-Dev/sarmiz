package model

import "errors"

// Domain errors returned by the order service layers. Repositories translate
// PostgreSQL outcomes into these; the service layer maps them to gRPC codes.
var (
	ErrNotFound          = errors.New("not found")
	ErrConflict          = errors.New("conflict")
	ErrInvalidTransition = errors.New("invalid order status transition")
	ErrInvalidArgument   = errors.New("invalid argument")
	ErrUnauthenticated   = errors.New("unauthenticated")
)
