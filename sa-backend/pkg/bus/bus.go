package bus

import (
	"context"
	"log"
	"reflect"
	"sync"
)

// Bus handles type-safe event publishing and subscription
type Bus struct {
	handlers map[reflect.Type][]any // eventType -> []handler
	mutex    sync.RWMutex
}

// NewBus creates a new type-safe event bus
func NewBus() *Bus {
	return &Bus{
		handlers: make(map[reflect.Type][]any),
	}
}

// Subscribe adds a typed event handler for a specific event type
func Subscribe[T Payload](bus *Bus, handler Listener[T]) {
	bus.mutex.Lock()
	defer bus.mutex.Unlock()

	// Get event type from the handler's type parameter
	var zero T
	eventType := reflect.TypeOf(zero)

	bus.handlers[eventType] = append(bus.handlers[eventType], handler)
}

// SubscribeFunc adds a function as a typed event handler
func SubscribeFunc[T Payload](bus *Bus, handlerFunc LisenterFunc[T]) {
	Subscribe(bus, handlerFunc)
}

// Publish publishes a typed event synchronously
func Publish[T Payload](bus *Bus, ctx context.Context, source string, payload T) error {
	event := NewEvent(source, payload)

	var zero T
	eventType := reflect.TypeOf(zero)

	bus.mutex.RLock()
	handlers := bus.handlers[eventType]
	bus.mutex.RUnlock()

	// debuging
	// log.Printf("publishing event %s by %s", eventType.Name(), source)

	for _, h := range handlers {
		// Type assert the handler to the correct type
		if typedHandler, ok := h.(Listener[T]); ok {
			if err := typedHandler.Handle(ctx, event); err != nil {
				log.Printf("Error handling event %s: %v", event.ID, err)
			}
		} else {
			log.Printf("Handler type mismatch for event %s", eventType.Name())
		}
	}

	return nil
}

// PublishAsync publishes a typed event asynchronously
func PublishAsync[T Payload](bus *Bus, ctx context.Context, source string, payload T) {
	go func() {
		if err := Publish(bus, ctx, source, payload); err != nil {
			log.Printf("Error publishing async event: %v", err)
		}
	}()
}
