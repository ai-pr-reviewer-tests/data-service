package stream

import (
	"testing"
)

func TestNewRecordStream(t *testing.T) {
	rs := NewRecordStream(10)
	if rs.SubscriberCount() != 0 {
		t.Errorf("expected 0 subscribers, got %d", rs.SubscriberCount())
	}
}

func TestSubscribeUnsubscribe(t *testing.T) {
	rs := NewRecordStream(10)
	_ = rs.Subscribe("sub1")
	
	if rs.SubscriberCount() != 1 {
		t.Errorf("expected 1 subscriber, got %d", rs.SubscriberCount())
	}
	
	rs.Unsubscribe("sub1")
	if rs.SubscriberCount() != 0 {
		t.Errorf("expected 0 subscribers, got %d", rs.SubscriberCount())
	}
}

func TestPublish(t *testing.T) {
	rs := NewRecordStream(10)
	ch := rs.Subscribe("sub1")
	
	rs.Publish("test-record")
	
	received := <-ch
	if received != "test-record" {
		t.Errorf("expected test-record, got %v", received)
	}
	
	rs.Unsubscribe("sub1")
}
