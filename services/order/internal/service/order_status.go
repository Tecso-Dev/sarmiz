package service

import (
	"fmt"

	"github.com/Tecso-Dev/sarmiz/services/order/internal/model"
)

type transitionKind int

const (
	transitionPayment transitionKind = iota
	transitionStaff
	transitionCancel
)

type orderTransition struct {
	from model.OrderStatus
	to   model.OrderStatus
	kind transitionKind
}

// orderTransitions is the single allowed-transition table for the order
// status machine (SPEC section 7.3).
var orderTransitions = []orderTransition{
	{model.OrderStatusAwaitingPayment, model.OrderStatusPending, transitionPayment},
	{model.OrderStatusAwaitingPayment, model.OrderStatusCancelled, transitionCancel},
	{model.OrderStatusPending, model.OrderStatusAccepted, transitionStaff},
	{model.OrderStatusPending, model.OrderStatusCancelled, transitionCancel},
	{model.OrderStatusAccepted, model.OrderStatusPreparing, transitionStaff},
	{model.OrderStatusAccepted, model.OrderStatusCancelled, transitionCancel},
	{model.OrderStatusPreparing, model.OrderStatusReady, transitionStaff},
	{model.OrderStatusReady, model.OrderStatusServed, transitionStaff},
}

func findOrderTransition(from, to model.OrderStatus) (orderTransition, bool) {
	for _, transition := range orderTransitions {
		if transition.from == from && transition.to == to {
			return transition, true
		}
	}
	return orderTransition{}, false
}

// ChangeOrderStatus applies any transition allowed by the full order status
// machine, including payment and cancellation transitions owned by later tasks.
func ChangeOrderStatus(o *model.Order, next model.OrderStatus) error {
	if o == nil {
		return fmt.Errorf("order is nil")
	}
	if !isKnownOrderStatus(o.Status) {
		return fmt.Errorf("unknown current order status: %s", o.Status)
	}
	if !isKnownOrderStatus(next) {
		return fmt.Errorf("unknown next order status: %s", next)
	}
	if o.Status == next {
		return fmt.Errorf("order is already in status %s", o.Status)
	}

	if _, ok := findOrderTransition(o.Status, next); !ok {
		return fmt.Errorf(
			"%w: %s to %s",
			model.ErrInvalidTransition, o.Status, next,
		)
	}

	o.Status = next
	return nil
}

// ChangeOrderStatusByStaff applies only the panel transition chain
// pending -> accepted -> preparing -> ready -> served. Payment and
// cancellation transitions are rejected with model.ErrInvalidTransition.
func ChangeOrderStatusByStaff(o *model.Order, next model.OrderStatus) error {
	if o == nil {
		return fmt.Errorf("order is nil")
	}
	if !isKnownOrderStatus(o.Status) {
		return fmt.Errorf("unknown current order status: %s", o.Status)
	}
	if !isKnownOrderStatus(next) {
		return fmt.Errorf("%w: unknown next order status: %s", model.ErrInvalidArgument, next)
	}

	transition, ok := findOrderTransition(o.Status, next)
	if !ok || transition.kind != transitionStaff {
		return fmt.Errorf(
			"%w: staff cannot change %s to %s",
			model.ErrInvalidTransition, o.Status, next,
		)
	}

	o.Status = next
	return nil
}

func isKnownOrderStatus(status model.OrderStatus) bool {
	switch status {
	case model.OrderStatusAwaitingPayment,
		model.OrderStatusPending,
		model.OrderStatusAccepted,
		model.OrderStatusPreparing,
		model.OrderStatusReady,
		model.OrderStatusServed,
		model.OrderStatusCancelled:
		return true
	default:
		return false
	}
}
