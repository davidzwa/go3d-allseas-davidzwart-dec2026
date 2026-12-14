package ports

import "context"

type EventDispatcher interface {
	Register(eventType string, handler func(context.Context, any) error)
	Dispatch(ctx context.Context, eventType string, event any) error
}
