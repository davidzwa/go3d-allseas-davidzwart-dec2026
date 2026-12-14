package events

import (
	"context"
	"errors"
	"log"
)

type Handler func(context.Context, any) error

type Dispatcher struct {
	handlers map[string][]Handler
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		handlers: make(map[string][]Handler),
	}
}

func (d *Dispatcher) Register(
	eventType string,
	handler func(context.Context, any) error,
) {
	d.handlers[eventType] = append(d.handlers[eventType], handler)
}

func (d *Dispatcher) Dispatch(ctx context.Context, eventName string, event any) error {
	log.Printf("Event dispatch %s", eventName)

	handlers := d.handlers[eventName]

	var errs []error

	for _, handler := range handlers {
		if err := handler(ctx, event); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
