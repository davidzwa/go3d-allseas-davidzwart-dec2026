package domain

import (
	"sync"
)

type Printer struct {
	mu sync.RWMutex

	status            PrinterStatus
	activePrintFile   *string
	nozzleTemperature float64
	bedTemperature    float64
	targetNozzle      float64
	targetBed         float64
}

func NewPrinter() *Printer {
	return &Printer{
		status:          "operational",
		activePrintFile: nil,
	}
}

func (p *Printer) Status() PrinterStatus {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.status
}

func (p *Printer) StartPrint(filename string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.status != PrinterStatusOperational {
		return ErrPrinterBusy
	}

	p.status = PrinterStatusPrinting
	p.activePrintFile = &filename

	return nil
}

func (p *Printer) PausePrint() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.status != PrinterStatusPrinting {
		return ErrPrinterNotPrinting
	}

	p.status = PrinterStatusPaused

	return nil
}

func (p *Printer) ResumePrint() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.status != PrinterStatusPaused {
		return ErrPrinterNotPaused
	}

	p.status = PrinterStatusPrinting

	return nil
}

func (p *Printer) FailPrint() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.status != PrinterStatusPrinting {
		return ErrPrinterNotPrinting
	}

	p.status = PrinterStatusError
	p.activePrintFile = nil

	return nil
}

func (p *Printer) CompletePrint() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.status != PrinterStatusPrinting {
		return ErrPrinterNotPrinting
	}

	p.status = PrinterStatusOperational
	p.activePrintFile = nil

	return nil
}

func (p *Printer) CancelPrint() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.status != PrinterStatusPrinting {
		return ErrPrinterNotPrinting
	}

	p.status = PrinterStatusCanceled
	p.activePrintFile = nil
	return nil
}

func (p *Printer) UpdateTemperatures(nozzle, bed float64) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.nozzleTemperature = nozzle
	p.bedTemperature = bed
}

func (p *Printer) SetTargetNozzleTemperature(temp float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.targetNozzle = temp
}

func (p *Printer) SetTargetBedTemperature(temp float64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.targetBed = temp
}

func (p *Printer) Temperatures() (nozzle, bed, targetNozzle, targetBed float64) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.nozzleTemperature, p.bedTemperature, p.targetNozzle, p.targetBed
}
