package stream

import (
	"context"
	"log"
	"sync"
	"time"
)

// RecordStream manages streaming of records to gRPC clients.
type RecordStream struct {
	mu          sync.RWMutex
	subscribers map[string]chan interface{}
	bufferSize  int
}

// NewRecordStream creates a new record stream manager.
func NewRecordStream(bufferSize int) *RecordStream {
	return &RecordStream{
		subscribers: make(map[string]chan interface{}),
		bufferSize:  bufferSize,
	}
}

// Subscribe registers a new subscriber and returns a channel for receiving records.
func (rs *RecordStream) Subscribe(id string) <-chan interface{} {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	ch := make(chan interface{}, rs.bufferSize)
	rs.subscribers[id] = ch
	log.Printf("subscriber %s connected", id)
	return ch
}

// Unsubscribe removes a subscriber.
func (rs *RecordStream) Unsubscribe(id string) {
	rs.mu.Lock()
	defer rs.mu.Unlock()

	if ch, ok := rs.subscribers[id]; ok {
		close(ch)
		delete(rs.subscribers, id)
		log.Printf("subscriber %s disconnected", id)
	}
}

// Publish sends a record to all subscribers.
func (rs *RecordStream) Publish(record interface{}) {
	rs.mu.RLock()
	defer rs.mu.RUnlock()

	for id, ch := range rs.subscribers {
		select {
		case ch <- record:
		default:
			log.Printf("subscriber %s buffer full, dropping record", id)
		}
	}
}

// SubscriberCount returns the number of active subscribers.
func (rs *RecordStream) SubscriberCount() int {
	rs.mu.RLock()
	defer rs.mu.RUnlock()
	return len(rs.subscribers)
}

// StreamWithContext streams records to a subscriber until the context is cancelled.
func (rs *RecordStream) StreamWithContext(ctx context.Context, id string, handler func(interface{}) error) error {
	ch := rs.Subscribe(id)
	defer rs.Unsubscribe(id)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case record, ok := <-ch:
			if !ok {
				return nil
			}
			if err := handler(record); err != nil {
				return err
			}
		}
	}
}

// CleanupInactive removes subscribers that haven't received data in the given duration.
func (rs *RecordStream) CleanupInactive(maxIdle time.Duration) {
	// Placeholder for cleanup logic
	_ = maxIdle
}
