package api

import (
	"context"
	httproutes "go3d/adapters/http"
	"go3d/bootstrap/simulator"
	"go3d/internal/application/commands"
	"go3d/internal/domain"
	infrastructureEvents "go3d/internal/infrastructure/events"
	"go3d/internal/infrastructure/nats"
	"go3d/internal/infrastructure/nats/publishers"
	"log"
	"net/http"
	"os"
	"time"
)

type API struct {
	Server    *http.Server
	Simulator *simulator.Simulator
}

func NewAPI(addr string) *API {
	dispatcher := infrastructureEvents.NewDispatcher()

	printer := domain.NewPrinter()

	uploadCommand := commands.NewUploadPrintCommand(printer, dispatcher)
	cancelPrintCommand := commands.NewCancelPrintCommand(printer, dispatcher)
	pausePrintCommand := commands.NewPausePrintCommand(printer, dispatcher)
	resumePrintCommand := commands.NewResumePrintCommand(printer, dispatcher)

	printFileHandler := httproutes.NewPrintFileHandler(uploadCommand)
	printControlHandler := httproutes.NewPrintControlHandler(
		cancelPrintCommand,
		pausePrintCommand,
		resumePrintCommand,
	)

	simulator := simulator.NewSimulator(printer, dispatcher)

	// NATS integration
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = "nats://localhost:4222"
	}

	natsManager, err := nats.NewNATSManager(natsURL, 200)
	if err != nil {
		log.Fatal("Failure to connect to NATS")
	}
	natsManager.Start(context.Background())
	printerStatusPublisher := publishers.NewPrinterStatusPublisher(
		natsManager.Connection(),
		printer,
		time.Second*1,
	)

	printerStatusPublisher.Register(dispatcher)
	printerStatusPublisher.StartInterval(context.Background())

	router := httproutes.NewRouter(printFileHandler, printControlHandler)

	server := &http.Server{
		Addr:         addr,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("HTTP server configured on %s", addr)

	return &API{
		Server:    server,
		Simulator: simulator,
	}
}
