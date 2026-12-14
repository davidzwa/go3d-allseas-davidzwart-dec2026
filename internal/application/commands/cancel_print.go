package commands

import (
	"context"
	"go3d/internal/application/ports"
	"go3d/internal/domain"
	"go3d/internal/domain/events"
	"log"
)

type CancelPrintCommand struct {
	printer    *domain.Printer
	dispatcher ports.EventDispatcher
}

func NewCancelPrintCommand(
	printer *domain.Printer,
	dispatcher ports.EventDispatcher,
) *CancelPrintCommand {
	return &CancelPrintCommand{
		printer:    printer,
		dispatcher: dispatcher,
	}
}

func (c *CancelPrintCommand) Execute(
	ctx context.Context,
) error {
	err := c.printer.CancelPrint()

	if err != nil {
		return err
	}

	log.Println("Canceling print")

	c.dispatcher.Dispatch(
		ctx,
		"PrintCanceled",
		events.PrintCanceled{})

	return nil
}
