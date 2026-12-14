package domain

type PrinterStatus string

const (
	PrinterStatusOperational PrinterStatus = "operational"
	PrinterStatusPrinting    PrinterStatus = "printing"
	PrinterStatusPaused      PrinterStatus = "paused"
	PrinterStatusError       PrinterStatus = "error"
	PrinterStatusCompleted   PrinterStatus = "completed"
	PrinterStatusCanceled    PrinterStatus = "canceled"
)
