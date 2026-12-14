package publishers

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go"

	"go3d/internal/application/ports"
)

type PrinterStatusPublisher struct {
	conn *nats.Conn
}

func NewPrinterStatusPublisher(conn *nats.Conn) *PrinterStatusPublisher {
	return &PrinterStatusPublisher{
		conn: conn,
	}
}

func (p *PrinterStatusPublisher) Register(dispatcher ports.EventDispatcher) {
	dispatcher.Register(
		"PrintStarted",
		p.handleEvent("printer.print.started"),
	)

	dispatcher.Register(
		"PrintPaused",
		p.handleEvent("printer.print.paused"),
	)

	dispatcher.Register(
		"PrintResumed",
		p.handleEvent("printer.print.resumed"),
	)

	dispatcher.Register(
		"PrintCompleted",
		p.handleEvent("printer.print.completed"),
	)

	dispatcher.Register(
		"PrintFailed",
		p.handleEvent("printer.print.failed"),
	)

	dispatcher.Register(
		"PrintCancelled",
		p.handleEvent("printer.print.cancelled"),
	)
}

func (p *PrinterStatusPublisher) handleEvent(subject string) func(context.Context, any) error {
	return func(ctx context.Context, event any) error {
		payload, err := json.Marshal(event)
		if err != nil {
			return fmt.Errorf("marshal printer event: %w", err)
		}

		if err := p.conn.Publish(subject, payload); err != nil {
			return fmt.Errorf("publish NATS event %s: %w", subject, err)
		}

		return nil
	}
}
