package http

import (
	"net/http"
)

func NewRouter(
	printFileHandler *PrintFileHandler,
	printControlHandler *PrintControlHandler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/health", Health)
	mux.HandleFunc("POST /api/print-control/cancel", printControlHandler.CancelPrint)
	mux.HandleFunc("POST /api/print-control/pause", printControlHandler.PausePrint)
	mux.HandleFunc("POST /api/print-control/resume", printControlHandler.ResumePrint)
	mux.HandleFunc("POST /api/print-file/upload", printFileHandler.UploadPrint)

	return mux
}
