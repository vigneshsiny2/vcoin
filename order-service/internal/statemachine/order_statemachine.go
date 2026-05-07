package statemachine

import (
	"fmt"

	"vcoins/order-service/domain"
)

// transitions defines every valid (from → to) pair.
var transitions = map[domain.OrderStatus][]domain.OrderStatus{
	domain.OrderStatusPending: {
		domain.OrderStatusAccepted,
		domain.OrderStatusRejected,
	},
	domain.OrderStatusAccepted: {
		domain.OrderStatusFilled,
		domain.OrderStatusPartiallyFilled,
		domain.OrderStatusCancelled,
		domain.OrderStatusExpired,
	},
	domain.OrderStatusPartiallyFilled: {
		domain.OrderStatusFilled,
		domain.OrderStatusCancelled,
	},
	// Terminal states: filled, cancelled, rejected, expired — no outgoing edges.
}

// CanTransition returns true if from → to is a valid state change.
func CanTransition(from, to domain.OrderStatus) bool {
	valid, ok := transitions[from]
	if !ok {
		return false
	}
	for _, v := range valid {
		if v == to {
			return true
		}
	}
	return false
}

// Transition mutates order.Status to the target state after validation.
// Returns an error if the transition is illegal.
func Transition(order *domain.Order, to domain.OrderStatus, reason string) error {
	if !CanTransition(order.Status, to) {
		return &domain.OrderError{
			Code:    domain.ErrCodeInvalidTransition,
			Message: fmt.Sprintf("invalid transition %s → %s", order.Status, to),
		}
	}
	order.Status = to
	if to == domain.OrderStatusRejected && reason != "" {
		order.RejectReason = &reason
	}
	return nil
}

// GetValidTransitions returns all states reachable from the given status.
func GetValidTransitions(status domain.OrderStatus) []domain.OrderStatus {
	return transitions[status]
}
