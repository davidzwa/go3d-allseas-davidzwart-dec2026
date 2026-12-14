package simulator

import (
	"context"
	"fmt"
	"go3d/internal/application/ports"
	"go3d/internal/domain"
	"go3d/internal/domain/events"
	"log"
	"sync"
)

type Simulator struct {
	printer    *domain.Printer
	dispatcher ports.EventDispatcher

	mu          sync.Mutex
	cancel      context.CancelFunc
	paused      bool
	pauseSignal chan struct{}
}

func NewSimulator(
	printer *domain.Printer,
	dispatcher ports.EventDispatcher,
) *Simulator {
	simulator := &Simulator{
		printer:     printer,
		dispatcher:  dispatcher,
		pauseSignal: make(chan struct{}),
	}

	simulator.RegisterHandlers()
	return simulator
}

func (s *Simulator) RegisterHandlers() {
	s.dispatcher.Register("PrintStarted",
		func(ctx context.Context, event any) error {
			e, ok := event.(events.PrintStarted)
			if !ok {
				return fmt.Errorf("unexpected PrintStarted event: %T", event)
			}

			return s.OnStartSimulation(e.Filename)
		},
	)

	s.dispatcher.Register("PrintCanceled",
		func(ctx context.Context, event any) error {
			return s.OnCancelSimulation()
		},
	)

	s.dispatcher.Register("PrintPaused",
		func(ctx context.Context, event any) error {
			return s.OnPauseSimulation()
		},
	)

	s.dispatcher.Register("PrintResumed",
		func(ctx context.Context, event any) error {
			return s.OnResumeSimulation()
		},
	)
}

func (s *Simulator) OnStartSimulation(filepath string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cancel != nil {
		return fmt.Errorf("simulation already running")
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel

	go func() {
		defer func() {
			cancel()

			s.mu.Lock()
			s.cancel = nil
			s.mu.Unlock()
		}()

		err := s.runSimulation(ctx, filepath)

		if err == nil {
			if stateErr := s.printer.CompletePrint(); stateErr != nil {
				log.Printf("Failed to complete print: %v", stateErr)
				return
			}

			if dispatchErr := s.dispatcher.Dispatch(ctx, "PrintCompleted",
				events.PrintCompleted{Filepath: filepath}); dispatchErr != nil {
				log.Printf("Failed to dispatch PrintCompleted: %v", dispatchErr)
			}

			return
		}

		if ctx.Err() != nil {
			if stateErr := s.printer.CancelPrint(); stateErr != nil {
				log.Printf("Failed to cancel print: %v", stateErr)
				return
			}

			if dispatchErr := s.dispatcher.Dispatch(ctx, "PrintCancelled",
				events.PrintCanceled{Filepath: filepath}); dispatchErr != nil {
				log.Printf("Failed to dispatch PrintCancelled: %v", dispatchErr)
			}

			return
		}

		if stateErr := s.printer.FailPrint(); stateErr != nil {
			log.Printf("Failed to fail print: %v", stateErr)
			return
		}

		if dispatchErr := s.dispatcher.Dispatch(ctx, "PrintFailed",
			events.PrintFailed{
				Filepath: filepath,
				Reason:   err.Error(),
			}); dispatchErr != nil {
			log.Printf("Failed to dispatch PrintFailed: %v", dispatchErr)
		}
	}()

	return nil
}

func (s *Simulator) OnCancelSimulation() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cancel == nil {
		return fmt.Errorf("no active simulation")
	}

	s.cancel()
	return nil
}

func (s *Simulator) OnPauseSimulation() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.paused {
		return fmt.Errorf("already paused")
	}

	s.paused = true
	close(s.pauseSignal)
	s.pauseSignal = make(chan struct{})

	return nil
}

func (s *Simulator) OnResumeSimulation() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.paused {
		return fmt.Errorf("not paused")
	}

	s.paused = false
	close(s.pauseSignal)
	s.pauseSignal = make(chan struct{})

	return nil
}
