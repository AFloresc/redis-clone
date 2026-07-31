package store

import (
	"time"
)

type TTLManager struct {
	store    *Store
	stopChan chan struct{}
}

func NewTTLManager(store *Store) *TTLManager {
	return &TTLManager{
		store:    store,
		stopChan: make(chan struct{}),
	}
}

func (tm *TTLManager) Start() {
	go tm.cleanupLoop()
}

func (tm *TTLManager) Stop() {
	close(tm.stopChan)
}

func (tm *TTLManager) cleanupLoop() {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			tm.cleanup()
		case <-tm.stopChan:
			return
		}
	}
}

func (tm *TTLManager) cleanup() {
	tm.store.mu.Lock()
	defer tm.store.mu.Unlock()

	now := time.Now().Unix()
	for key, obj := range tm.store.Caches {
		if obj.TTL > 0 && now-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			delete(tm.store.Caches, key)
		}
	}
}

func (tm *TTLManager) IsExpired(key string) bool {
	tm.store.mu.RLock()
	defer tm.store.mu.RUnlock()

	obj, ok := tm.store.Caches[key]
	if !ok {
		return true
	}
	if obj.TTL > 0 && time.Now().Unix()-obj.CreatedAt > int64(obj.TTL.Seconds()) {
		return true
	}
	return false
}
