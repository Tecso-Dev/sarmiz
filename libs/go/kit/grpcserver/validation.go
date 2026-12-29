package grpcserver

import (
	"buf.build/go/protovalidate"
	protovalidatemw "github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/protovalidate"
	"google.golang.org/grpc"
)

// ValidationUnaryInterceptor validates each incoming unary request against
// the protovalidate rules declared on its proto message. An invalid request
// returns codes.InvalidArgument with the buf.validate.Violations detail and
// never reaches the handler.
//
// protovalidate has no gRPC interceptor of its own; this kit interceptor wraps
// the official grpc-ecosystem middleware and uses protovalidate's global
// validator, so no per-server setup can fail at startup.
func ValidationUnaryInterceptor() grpc.UnaryServerInterceptor {
	return validationUnaryInterceptor(protovalidate.GlobalValidator)
}

func validationUnaryInterceptor(validator protovalidate.Validator) grpc.UnaryServerInterceptor {
	return protovalidatemw.UnaryServerInterceptor(validator)
}

// ValidationStreamInterceptor validates every message received on a stream
// with the same rules and error shape as ValidationUnaryInterceptor.
func ValidationStreamInterceptor() grpc.StreamServerInterceptor {
	return validationStreamInterceptor(protovalidate.GlobalValidator)
}

func validationStreamInterceptor(validator protovalidate.Validator) grpc.StreamServerInterceptor {
	return protovalidatemw.StreamServerInterceptor(validator)
}
