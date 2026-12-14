package commands

import (
	"context"
	"go3d/internal/application/ports"
	"go3d/internal/domain"
	"go3d/internal/domain/events"
	"log"
)

type PausePrintCommand struct {
	printer    *domain.Printer
	dispatcher ports.EventDispatcher
}

func NewPausePrintCommand(
	printer *domain.Printer,
	dispatcher ports.EventDispatcher,
) *PausePrintCommand {
	return &PausePrintCommand{
		printer:    printer,
		dispatcher: dispatcher,
	}
}

func (c *PausePrintCommand) Execute(
	ctx context.Context,
) error {
	err := c.printer.PausePrint()

	if err != nil {
		return err
	}

	log.Println("Pausing print")

	c.dispatcher.Dispatch(
		ctx,
		"PrintPaused",
		events.PrintPaused{})

	return nil
}
