package commands

import (
	"context"
	"go3d/internal/application/ports"
	"go3d/internal/domain"
	"go3d/internal/domain/events"
	"log"
)

type ResumePrintCommand struct {
	printer    *domain.Printer
	dispatcher ports.EventDispatcher
}

func NewResumePrintCommand(
	printer *domain.Printer,
	dispatcher ports.EventDispatcher,
) *ResumePrintCommand {
	return &ResumePrintCommand{
		printer:    printer,
		dispatcher: dispatcher,
	}
}

func (c *ResumePrintCommand) Execute(
	ctx context.Context,
) error {
	err := c.printer.ResumePrint()

	if err != nil {
		return err
	}

	log.Println("Resuming print")

	c.dispatcher.Dispatch(
		ctx,
		"PrintResumed",
		events.PrintResumed{})

	return nil
}
