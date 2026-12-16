package domain

import (
	"errors"
	"sync"
	"testing"
)

func TestNewPrinterStartsOperational(t *testing.T) {
	p := NewPrinter()

	if p.Status() != PrinterStatusOperational {
		t.Fatalf("status = %q, want operational", p.Status())
	}
	if p.ActivePrintFile() != nil {
		t.Fatalf("expected no active print file")
	}
}

func TestPrinterLifecycle(t *testing.T) {
	p := NewPrinter()

	if err := p.StartPrint("a.gcode"); err != nil {
		t.Fatal(err)
	}
	if p.Status() != PrinterStatusPrinting || p.ActivePrintFile() == nil || *p.ActivePrintFile() != "a.gcode" {
		t.Fatalf("unexpected state after start: %q", p.Status())
	}

	if err := p.PausePrint(); err != nil || p.Status() != PrinterStatusPaused {
		t.Fatalf("pause failed: %v %q", err, p.Status())
	}

	// Assert
	if err := p.PausePrint(); !errors.Is(err, ErrPrinterNotPrinting) {
		t.Errorf("expected %v, got %v", ErrPrinterNotPrinting, err)
	}

	if err := p.ResumePrint(); err != nil || p.Status() != PrinterStatusPrinting {
		t.Fatalf("resume failed: %v %q", err, p.Status())
	}

	p.UpdateProgress(50)
	if err := p.CompletePrint(); err != nil {
		t.Fatal(err)
	}
	if p.Status() != PrinterStatusOperational || p.ActivePrintFile() != nil || p.Progress() != 0 {
		t.Fatalf("complete print should reset printer")
	}
}

func TestPrinterCancelAndFailResetState(t *testing.T) {
	// Scenario testing
	cases := map[string]struct {
		act  func(*Printer) error
		want PrinterStatus
	}{
		"cancel": {(*Printer).CancelPrint, PrinterStatusCanceled},
		"fail":   {(*Printer).FailPrint, PrinterStatusError},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			p := NewPrinter()
			_ = p.StartPrint("a.gcode")
			p.UpdateProgress(40)

			if err := tc.act(p); err != nil {
				t.Fatal(err)
			}
			if p.Status() != tc.want || p.ActivePrintFile() != nil || p.Progress() != 0 {
				t.Fatalf("unexpected state: %q", p.Status())
			}
		})
	}
}

func TestPrinterRejectsInvalidTransitions(t *testing.T) {
	idle := NewPrinter()
	for name, act := range map[string]func() error{
		"pause":    idle.PausePrint,
		"cancel":   idle.CancelPrint,
		"complete": idle.CompletePrint,
		"fail":     idle.FailPrint,
	} {
		if err := act(); !errors.Is(err, ErrPrinterNotPrinting) {
			t.Errorf("%s while idle: err = %v, want ErrPrinterNotPrinting", name, err)
		}
	}
	if err := idle.ResumePrint(); !errors.Is(err, ErrPrinterNotPaused) {
		t.Errorf("resume while idle: err = %v", err)
	}

	busy := NewPrinter()
	_ = busy.StartPrint("a.gcode")
	if err := busy.StartPrint("b.gcode"); !errors.Is(err, ErrPrinterBusy) {
		t.Errorf("second start: err = %v, want ErrPrinterBusy", err)
	}
	if err := busy.ResumePrint(); !errors.Is(err, ErrPrinterNotPaused) {
		t.Errorf("resume while printing: err = %v", err)
	}

	_ = busy.PausePrint()
	if err := busy.CancelPrint(); !errors.Is(err, ErrPrinterNotPrinting) {
		t.Errorf("cancel while paused: err = %v", err)
	}
	if err := busy.StartPrint("c.gcode"); !errors.Is(err, ErrPrinterBusy) {
		t.Errorf("start while paused: err = %v", err)
	}
}

func TestPrinterProgressIsClamped(t *testing.T) {
	p := NewPrinter()

	p.UpdateProgress(-5)
	if p.Progress() != 0 {
		t.Errorf("progress = %v, want 0", p.Progress())
	}
	p.UpdateProgress(150)
	if p.Progress() != 100 {
		t.Errorf("progress = %v, want 100", p.Progress())
	}
	p.UpdateProgress(42.5)
	if p.Progress() != 42.5 {
		t.Errorf("progress = %v, want 42.5", p.Progress())
	}
}

func TestPrinterTemperatures(t *testing.T) {
	p := NewPrinter()
	p.UpdateTemperatures(200, 60)
	p.SetTargetNozzleTemperature(210)
	p.SetTargetBedTemperature(65)

	n, b, tn, tb := p.Temperatures()
	if n != 200 || b != 60 || tn != 210 || tb != 65 {
		t.Fatalf("got %v %v %v %v", n, b, tn, tb)
	}
}

func TestPrinterConcurrentStartAllowsOnlyOne(t *testing.T) {
	p := NewPrinter()
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0

	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if p.StartPrint("a.gcode") == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if successes != 1 {
		t.Fatalf("successes = %d, want 1", successes)
	}
}
