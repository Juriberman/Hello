package bus

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Payload any

// Event represents a domain event with type-safe payload
type Event[T Payload] struct {
	ID        string    `json:"id"`
	Source    string    `json:"source"`
	Payload   T         `json:"payload"`
	Timestamp time.Time `json:"timestamp"`
}

// NewEvent creates a new typed event
func NewEvent[T Payload](source string, payload T) Event[T] {
	return Event[T]{
		ID:        uuid.New().String(),
		Source:    source,
		Payload:   payload,
		Timestamp: time.Now(),
	}
}

// Listener processes typed events
type Listener[T Payload] interface {
	Handle(ctx context.Context, event Event[T]) error
}

// LisenterFunc allows functions to be used as event handlers
type LisenterFunc[T Payload] func(ctx context.Context, event Event[T]) error

func (f LisenterFunc[T]) Handle(ctx context.Context, event Event[T]) error {
	return f(ctx, event)
}
