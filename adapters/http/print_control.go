package http

import (
	"context"
	"go3d/internal/application/commands"
	"net/http"
)

type PrintControlHandler struct {
	cancelPrintCommand *commands.CancelPrintCommand
	pausePrintCommand  *commands.PausePrintCommand
	resumePrintCommand *commands.ResumePrintCommand
}

func NewPrintControlHandler(
	cancelPrintCommand *commands.CancelPrintCommand,
	pausePrintCommand *commands.PausePrintCommand,
	resumePrintCommand *commands.ResumePrintCommand,
) *PrintControlHandler {
	return &PrintControlHandler{
		cancelPrintCommand: cancelPrintCommand,
		pausePrintCommand:  pausePrintCommand,
		resumePrintCommand: resumePrintCommand,
	}
}

func (h *PrintControlHandler) CancelPrint(w http.ResponseWriter, r *http.Request) {
	if err := h.cancelPrintCommand.Execute(context.Background()); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
}

func (h *PrintControlHandler) PausePrint(w http.ResponseWriter, r *http.Request) {
	if err := h.pausePrintCommand.Execute(context.Background()); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
}

func (h *PrintControlHandler) ResumePrint(w http.ResponseWriter, r *http.Request) {
	if err := h.resumePrintCommand.Execute(context.Background()); err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
}
