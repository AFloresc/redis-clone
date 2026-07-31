package pubsub

import (
	"fmt"
	"sync"
)

type PubSub struct {
	mu          sync.RWMutex
	channels    map[string]map[*Subscriber]struct{}
	subscribers map[*Subscriber]struct{}
}

type Subscriber struct {
	Conn     chan []string
	Channels map[string]struct{}
}

func NewPubSub() *PubSub {
	return &PubSub{
		channels:    make(map[string]map[*Subscriber]struct{}),
		subscribers: make(map[*Subscriber]struct{}),
	}
}

func (ps *PubSub) Subscribe(channels []string, conn chan []string) *Subscriber {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	sub := &Subscriber{
		Conn:     conn,
		Channels: make(map[string]struct{}),
	}

	ps.subscribers[sub] = struct{}{}

	for _, ch := range channels {
		if ps.channels[ch] == nil {
			ps.channels[ch] = make(map[*Subscriber]struct{})
		}
		ps.channels[ch][sub] = struct{}{}
		sub.Channels[ch] = struct{}{}
	}

	return sub
}

func (ps *PubSub) Unsubscribe(channels []string, sub *Subscriber) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	if len(channels) == 0 {
		for ch := range sub.Channels {
			delete(ps.channels[ch], sub)
			if len(ps.channels[ch]) == 0 {
				delete(ps.channels, ch)
			}
		}
		sub.Channels = make(map[string]struct{})
		return
	}

	for _, ch := range channels {
		delete(ps.channels[ch], sub)
		if len(ps.channels[ch]) == 0 {
			delete(ps.channels, ch)
		}
		delete(sub.Channels, ch)
	}
}

func (ps *PubSub) Publish(channel string, message string) int {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	subs, ok := ps.channels[channel]
	if !ok {
		return 0
	}

	count := 0
	for sub := range subs {
		select {
		case sub.Conn <- []string{"message", channel, message}:
			count++
		default:
		}
	}

	return count
}

func (ps *PubSub) RemoveSubscriber(sub *Subscriber) {
	ps.mu.Lock()
	defer ps.mu.Unlock()

	for ch := range sub.Channels {
		delete(ps.channels[ch], sub)
		if len(ps.channels[ch]) == 0 {
			delete(ps.channels, ch)
		}
	}
	delete(ps.subscribers, sub)
}

func (ps *PubSub) ChannelCount() int {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	return len(ps.channels)
}

func (ps *PubSub) SubscriberCount() int {
	ps.mu.RLock()
	defer ps.mu.RUnlock()
	return len(ps.subscribers)
}

func (ps *PubSub) NumSub(channels []string) []interface{} {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	result := make([]interface{}, 0, len(channels)*2)
	for _, ch := range channels {
		result = append(result, ch)
		count := 0
		if subs, ok := ps.channels[ch]; ok {
			count = len(subs)
		}
		result = append(result, fmt.Sprintf("%d", count))
	}
	return result
}

func (ps *PubSub) Channels(pattern string) []string {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	channels := make([]string, 0)
	for ch := range ps.channels {
		if pattern == "" || pattern == "*" || matchSimple(pattern, ch) {
			channels = append(channels, ch)
		}
	}
	return channels
}

func matchSimple(pattern, s string) bool {
	if pattern == "*" {
		return true
	}
	pi, si := 0, 0
	for pi < len(pattern) && si < len(s) {
		if pattern[pi] == '*' {
			pi++
			if pi >= len(pattern) {
				return true
			}
			for i := si; i <= len(s); i++ {
				if matchSimple(pattern[pi:], s[i:]) {
					return true
				}
			}
			return false
		} else if pattern[pi] == '?' {
			pi++
			si++
		} else if pattern[pi] != s[si] {
			return false
		} else {
			pi++
			si++
		}
	}
	return pi == len(pattern) && si == len(s)
}
