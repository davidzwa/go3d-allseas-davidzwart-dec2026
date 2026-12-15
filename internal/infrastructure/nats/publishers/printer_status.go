package publishers

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"

	"go3d/internal/application/ports"
	"go3d/internal/domain"
)

type PrinterStatusPublisher struct {
	conn     *nats.Conn
	printer  *domain.Printer
	interval time.Duration
}

func NewPrinterStatusPublisher(
	conn *nats.Conn,
	printer *domain.Printer,
	interval time.Duration,
) *PrinterStatusPublisher {
	return &PrinterStatusPublisher{
		conn:     conn,
		printer:  printer,
		interval: interval,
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

func (p *PrinterStatusPublisher) StartInterval(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(p.interval)
		defer ticker.Stop()

		// Publish immediately on startup.
		p.publishStatus()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				p.publishStatus()
			}
		}
	}()
}

func (p *PrinterStatusPublisher) publishStatus() {
	nozzleTemp, bedTemp, targetNozzle, targetBed := p.printer.Temperatures()

	p.publish("printer.status", map[string]any{
		"status":                  p.printer.Status(),
		"activePrintFile":         p.printer.ActivePrintFile(),
		"progress":                p.printer.Progress(),
		"nozzleTemperature":       nozzleTemp,
		"bedTemperature":          bedTemp,
		"targetNozzleTemperature": targetNozzle,
		"targetBedTemperature":    targetBed,
	})
}

func (p *PrinterStatusPublisher) handleEvent(subject string) func(context.Context, any) error {
	return func(ctx context.Context, event any) error {
		return p.publish(subject, event)
	}
}

func (p *PrinterStatusPublisher) publish(subject string, event any) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	if err := p.conn.Publish(subject, payload); err != nil {
		return fmt.Errorf("publish NATS event %s: %w", subject, err)
	}

	return nil
}
