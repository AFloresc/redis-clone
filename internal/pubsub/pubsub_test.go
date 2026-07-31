package pubsub

import (
	"testing"
	"time"
)

func TestNewPubSub(t *testing.T) {
	ps := NewPubSub()
	if ps == nil {
		t.Fatal("NewPubSub returned nil")
	}
}

func TestPublishSubscribe(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	sub := ps.Subscribe([]string{"test"}, ch)
	if sub == nil {
		t.Fatal("expected subscriber to be created")
	}
	count := ps.Publish("test", "hello")
	if count != 1 {
		t.Errorf("expected 1 subscriber, got %d", count)
	}
	select {
	case msg := <-ch:
		if len(msg) != 3 || msg[0] != "message" || msg[1] != "test" || msg[2] != "hello" {
			t.Errorf("unexpected message: %v", msg)
		}
	case <-time.After(100 * time.Millisecond):
		t.Fatal("timed out waiting for message")
	}
}

func TestUnsubscribe(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	sub := ps.Subscribe([]string{"test"}, ch)
	ps.Unsubscribe([]string{"test"}, sub)
	count := ps.Publish("test", "hello")
	if count != 0 {
		t.Errorf("expected 0 subscribers after unsubscribe, got %d", count)
	}
}

func TestUnsubscribeAll(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	sub := ps.Subscribe([]string{"ch1", "ch2", "ch3"}, ch)
	ps.Unsubscribe([]string{}, sub)
	if ps.ChannelCount() != 0 {
		t.Errorf("expected 0 channels after unsubscribe all, got %d", ps.ChannelCount())
	}
	if ps.SubscriberCount() != 1 {
		t.Errorf("expected 1 subscriber still in list, got %d", ps.SubscriberCount())
	}
}

func TestMultipleChannels(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	sub := ps.Subscribe([]string{"ch1", "ch2", "ch3"}, ch)
	if len(sub.Channels) != 3 {
		t.Errorf("expected subscriber to be in 3 channels, got %d", len(sub.Channels))
	}
	count1 := ps.Publish("ch1", "msg1")
	count2 := ps.Publish("ch2", "msg2")
	count3 := ps.Publish("ch3", "msg3")
	if count1 != 1 || count2 != 1 || count3 != 1 {
		t.Errorf("expected 1 subscriber for each channel, got %d, %d, %d", count1, count2, count3)
	}
}

func TestChannelCount(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	ps.Subscribe([]string{"ch1", "ch2"}, ch)
	if ps.ChannelCount() != 2 {
		t.Errorf("expected 2 channels, got %d", ps.ChannelCount())
	}
}

func TestSubscriberCount(t *testing.T) {
	ps := NewPubSub()
	ch1 := make(chan []string, 10)
	ch2 := make(chan []string, 10)
	ps.Subscribe([]string{"test"}, ch1)
	ps.Subscribe([]string{"test"}, ch2)
	if ps.SubscriberCount() != 2 {
		t.Errorf("expected 2 subscribers, got %d", ps.SubscriberCount())
	}
}

func TestNumSub(t *testing.T) {
	ps := NewPubSub()
	ch1 := make(chan []string, 10)
	ch2 := make(chan []string, 10)
	ps.Subscribe([]string{"ch1"}, ch1)
	ps.Subscribe([]string{"ch1"}, ch2)
	ps.Subscribe([]string{"ch2"}, ch1)
	result := ps.NumSub([]string{"ch1", "ch2"})
	if len(result) != 4 {
		t.Errorf("expected 4 elements, got %d", len(result))
	}
}

func TestNumSubNonExistent(t *testing.T) {
	ps := NewPubSub()
	result := ps.NumSub([]string{"nonexistent"})
	if len(result) != 2 {
		t.Errorf("expected 2 elements, got %d", len(result))
	}
}

func TestChannels(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	ps.Subscribe([]string{"ch1", "ch2", "ch3"}, ch)
	channels := ps.Channels("*")
	if len(channels) != 3 {
		t.Errorf("expected 3 channels, got %d", len(channels))
	}
	channels = ps.Channels("ch*")
	if len(channels) != 3 {
		t.Errorf("expected 3 channels matching 'ch*', got %d", len(channels))
	}
	channels = ps.Channels("ch1")
	if len(channels) != 1 {
		t.Errorf("expected 1 channel matching 'ch1', got %d", len(channels))
	}
}

func TestChannelsEmpty(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	ps.Subscribe([]string{"ch1"}, ch)
	channels := ps.Channels("")
	if len(channels) != 1 {
		t.Errorf("expected 1 channel with empty pattern, got %d", len(channels))
	}
}

func TestRemoveSubscriber(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	sub := ps.Subscribe([]string{"test"}, ch)
	ps.RemoveSubscriber(sub)
	if ps.SubscriberCount() != 0 {
		t.Errorf("expected 0 subscribers after removal, got %d", ps.SubscriberCount())
	}
	count := ps.Publish("test", "hello")
	if count != 0 {
		t.Errorf("expected 0 messages after removal, got %d", count)
	}
}

func TestPublishNoSubscribers(t *testing.T) {
	ps := NewPubSub()
	count := ps.Publish("nonexistent", "hello")
	if count != 0 {
		t.Errorf("expected 0 messages, got %d", count)
	}
}

func TestPublishFullBuffer(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 1)
	ps.Subscribe([]string{"test"}, ch)
	ps.Publish("test", "first")
	count := ps.Publish("test", "second")
	if count != 0 {
		t.Errorf("expected 0 for full buffer, got %d", count)
	}
}

func TestMatchSimple(t *testing.T) {
	tests := []struct {
		pattern, s string
		expected   bool
	}{
		{"*", "anything", true},
		{"ch*", "ch1", true},
		{"ch*", "other", false},
		{"*ch", "xch", true},
		{"*ch", "chx", false},
		{"ch?", "ch1", true},
		{"ch?", "ch", false},
		{"ch?", "ch12", false},
		{"c?1", "cA1", true},
		{"exact", "exact", true},
		{"exact", "other", false},
		{"", "", true},
		{"", "a", false},
		{"a", "", false},
		{"*a*", "banana", true},
		{"*a*", "xyz", false},
		{"a*c*e", "abcde", true},
		{"a*c*e", "ace", true},
		{"a*c*e", "abde", false},
	}
	for _, tt := range tests {
		result := matchSimple(tt.pattern, tt.s)
		if result != tt.expected {
			t.Errorf("matchSimple(%q, %q) = %v, want %v", tt.pattern, tt.s, result, tt.expected)
		}
	}
}

func TestUnsubscribeNonExistentChannel(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	sub := ps.Subscribe([]string{"ch1"}, ch)
	ps.Unsubscribe([]string{"nonexistent"}, sub)
	count := ps.Publish("ch1", "hello")
	if count != 1 {
		t.Errorf("expected 1 (subscriber still active), got %d", count)
	}
}

func TestUnsubscribeChannelNotInMap(t *testing.T) {
	ps := NewPubSub()
	ch := make(chan []string, 10)
	sub := ps.Subscribe([]string{"ch1"}, ch)
	ps.Unsubscribe([]string{"ch2"}, sub)
	if ps.ChannelCount() != 1 {
		t.Errorf("expected 1 channel, got %d", ps.ChannelCount())
	}
}
