package events

import (
	"context"
	"errors"
	"testing"
)

func TestDispatchCallsAllHandlersForEvent(t *testing.T) {
	d := NewDispatcher()
	calls := 0
	d.Register("A", func(context.Context, any) error { calls++; return nil })
	d.Register("A", func(context.Context, any) error { calls++; return nil })
	d.Register("B", func(context.Context, any) error { calls += 100; return nil })

	if err := d.Dispatch(context.Background(), "A", "payload"); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
}

func TestDispatchWithoutHandlersIsNoop(t *testing.T) {
	if err := NewDispatcher().Dispatch(context.Background(), "none", nil); err != nil {
		t.Fatal(err)
	}
}

func TestDispatchJoinsErrorsAndKeepsRunning(t *testing.T) {
	d := NewDispatcher()
	e1, e2 := errors.New("e1"), errors.New("e2")
	ran := false
	d.Register("A", func(context.Context, any) error { return e1 })
	d.Register("A", func(context.Context, any) error { ran = true; return nil })
	d.Register("A", func(context.Context, any) error { return e2 })

	err := d.Dispatch(context.Background(), "A", nil)
	if !errors.Is(err, e1) || !errors.Is(err, e2) {
		t.Fatalf("err = %v, want both e1 and e2", err)
	}
	if !ran {
		t.Fatal("handler after failing handler did not run")
	}
}

func TestDispatchPassesEventPayload(t *testing.T) {
	d := NewDispatcher()
	var got any
	d.Register("A", func(_ context.Context, e any) error { got = e; return nil })

	_ = d.Dispatch(context.Background(), "A", 42)
	if got != 42 {
		t.Fatalf("got %v", got)
	}
}
