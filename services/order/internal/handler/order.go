// Package handler contains the gRPC handlers of the order service. Handlers
// translate requests, read trusted metadata and call the service layer; they
// hold no business rules.
package handler

import orderv1 "github.com/Tecso-Dev/sarmiz/libs/go/gen/sarmiz/order/v1"

// OrderHandler implements OrderService. Until W2-ORD-1 and W2-ORD-2 add the
// business logic, the embedded unimplemented server returns codes.Unimplemented
// for every method.
type OrderHandler struct {
	orderv1.UnimplementedOrderServiceServer
}

// NewOrder returns an OrderHandler with every method unimplemented.
func NewOrder() *OrderHandler {
	return &OrderHandler{}
}
