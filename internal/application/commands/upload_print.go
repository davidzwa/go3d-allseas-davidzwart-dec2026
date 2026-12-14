package commands

import (
	"context"
	"go3d/internal/application/ports"
	"go3d/internal/domain"
	"go3d/internal/domain/events"
	"log"
)

type UploadPrintCommand struct {
	printer    *domain.Printer
	dispatcher ports.EventDispatcher
}

func NewUploadPrintCommand(
	printer *domain.Printer,
	dispatcher ports.EventDispatcher,
) *UploadPrintCommand {
	return &UploadPrintCommand{
		printer:    printer,
		dispatcher: dispatcher,
	}
}

type UploadPrintInput struct {
	UploadFilepath   string
	OriginalFilename string
}

func (c *UploadPrintCommand) Execute(
	ctx context.Context,
	input UploadPrintInput,
) error {
	err := c.printer.StartPrint(input.UploadFilepath)

	if err != nil {
		return err
	}

	log.Printf("Starting print %s", input.UploadFilepath)

	c.dispatcher.Dispatch(
		ctx,
		"PrintStarted",
		events.PrintStarted{
			Filename: input.UploadFilepath,
		})

	return nil
}
