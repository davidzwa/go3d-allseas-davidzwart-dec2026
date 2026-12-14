package nats

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/nats-io/nats.go"
)

type NATSManager struct {
	conn  *nats.Conn
	queue chan Message
	done  chan struct{}
	once  sync.Once
}

type Message struct {
	EventType string          `json:"eventType"`
	Payload   json.RawMessage `json:"payload"`
}

func NewNATSManager(url string, bufferSize int) (*NATSManager, error) {
	if bufferSize <= 0 {
		bufferSize = 100
	}

	conn, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("connect to NATS: %w", err)
	}

	return &NATSManager{
		conn:  conn,
		queue: make(chan Message, bufferSize),
		done:  make(chan struct{}),
	}, nil
}

func (c *NATSManager) Connection() *nats.Conn {
	return c.conn
}

func (c *NATSManager) Start(ctx context.Context) {
	go func() {
		defer close(c.done)

		for {
			select {
			case <-ctx.Done():
				return

			case message := <-c.queue:
				data, err := json.Marshal(message)
				if err != nil {
					log.Printf("[NATS] marshal event: %v", err)
					continue
				}

				if err := c.conn.Publish(message.EventType, data); err != nil {
					log.Printf("[NATS] publish event %s: %v", message.EventType, err)
					continue
				}

				if err := c.conn.Flush(); err != nil {
					log.Printf("[NATS] flush: %v", err)
				}
			}
		}
	}()
}

func (c *NATSManager) Publish(
	ctx context.Context,
	eventType string,
	event any,
) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event payload: %w", err)
	}

	message := Message{
		EventType: eventType,
		Payload:   payload,
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return fmt.Errorf("NATS publisher is stopped")
	case c.queue <- message:
		return nil
	}
}

func (c *NATSManager) Stop() {
	c.once.Do(func() {
		close(c.done)
		c.conn.Close()
	})
}
