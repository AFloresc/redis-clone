package eviction

import (
	"testing"
	"time"

	"github.com/vesal-j/gocache/internal/store"
)

func setupTestStore() *store.Store {
	return store.NewStore()
}

func TestNewEvictionManager(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, NoEviction, 1024)
	if em == nil {
		t.Fatal("NewEvictionManager returned nil")
	}
	if em.policy != NoEviction {
		t.Errorf("expected NoEviction policy, got %s", em.policy)
	}
}

func TestOnAccess(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1024)

	em.OnAccess("key1")
	em.OnAccess("key1")
	em.OnAccess("key2")

	if len(em.access) != 2 {
		t.Errorf("expected 2 entries, got %d", len(em.access))
	}
	if em.access["key1"].Count != 2 {
		t.Errorf("expected count 2 for key1, got %d", em.access["key1"].Count)
	}
}

func TestOnDelete(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1024)

	em.OnAccess("key1")
	em.OnDelete("key1")

	if len(em.access) != 0 {
		t.Errorf("expected 0 entries, got %d", len(em.access))
	}
}

func TestShouldEvictNoMaxBytes(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 0)

	if em.ShouldEvict() {
		t.Error("expected false when maxBytes is 0")
	}
}

func TestShouldEvictUnderLimit(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1000000)

	s.Set("key1", store.CacheObject{
		Type:  store.STRING,
		Value: "value",
	})

	if em.ShouldEvict() {
		t.Error("expected false when under memory limit")
	}
}

func TestEvictNoEviction(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, NoEviction, 1)

	s.Set("key1", store.CacheObject{
		Type:  store.STRING,
		Value: "value",
	})

	if em.Evict() {
		t.Error("expected false with NoEviction policy")
	}
}

func TestEvictNoMaxBytes(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 0)

	s.Set("key1", store.CacheObject{
		Type:  store.STRING,
		Value: "value",
	})

	if em.Evict() {
		t.Error("expected false when maxBytes is 0")
	}
}

func TestEvictEmptyStore(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1)

	if em.Evict() {
		t.Error("expected false when store is empty")
	}
}

func TestEvictLRU(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1"})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2"})

	em.OnAccess("key2")

	if !em.Evict() {
		t.Fatal("expected true")
	}

	if s.Exists("key1") {
		t.Error("expected key1 to be evicted (older access)")
	}
}

func TestEvictLFU(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLFU, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1"})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2"})

	em.OnAccess("key1")
	em.OnAccess("key1")
	em.OnAccess("key2")

	if !em.Evict() {
		t.Fatal("expected true")
	}

	if s.Exists("key2") {
		t.Error("expected key2 to be evicted (less frequent)")
	}
}

func TestEvictRandom(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysRandom, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1"})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2"})

	if !em.Evict() {
		t.Fatal("expected true")
	}

	if s.Len() != 1 {
		t.Errorf("expected 1 key remaining, got %d", s.Len())
	}
}

func TestEvictVolatileLRU(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, VolatileLRU, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1", TTL: 10 * time.Second})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2"})

	em.OnAccess("key1")

	if !em.Evict() {
		t.Fatal("expected true")
	}

	if s.Exists("key1") {
		t.Error("expected key1 (volatile) to be evicted")
	}
}

func TestEvictVolatileLFU(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, VolatileLFU, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1", TTL: 10 * time.Second})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2"})

	if !em.Evict() {
		t.Fatal("expected true")
	}

	if s.Exists("key1") {
		t.Error("expected key1 (volatile) to be evicted")
	}
}

func TestEvictVolatileRandom(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, VolatileRandom, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1", TTL: 10 * time.Second})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2"})

	if !em.Evict() {
		t.Fatal("expected true")
	}

	if s.Len() != 1 {
		t.Errorf("expected 1 key remaining, got %d", s.Len())
	}
}

func TestEvictVolatileTTL(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, VolatileTTL, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1", TTL: 5 * time.Second})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2", TTL: 10 * time.Second})

	if !em.Evict() {
		t.Fatal("expected true")
	}

	if s.Exists("key1") {
		t.Error("expected key1 (shorter TTL) to be evicted")
	}
}

func TestEvictVolatileNoVolatileKeys(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, VolatileLRU, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1"})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2"})

	if em.Evict() {
		t.Error("expected false when no volatile keys")
	}
}

func TestEvictN(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysRandom, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1"})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2"})
	s.Set("key3", store.CacheObject{Type: store.STRING, Value: "v3"})

	evicted := em.EvictN(2)
	if evicted != 2 {
		t.Errorf("expected 2 evicted, got %d", evicted)
	}
}

func TestEvictNMoreThanAvailable(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysRandom, 1)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1"})

	evicted := em.EvictN(10)
	if evicted != 1 {
		t.Errorf("expected 1 evicted, got %d", evicted)
	}
}

func TestGetPolicy(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLFU, 1024)

	if em.GetPolicy() != AllKeysLFU {
		t.Errorf("expected AllKeysLFU, got %s", em.GetPolicy())
	}
}

func TestSetPolicy(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, NoEviction, 1024)

	em.SetPolicy(AllKeysLRU)
	if em.GetPolicy() != AllKeysLRU {
		t.Errorf("expected AllKeysLRU, got %s", em.GetPolicy())
	}
}

func TestSetMaxBytes(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1024)

	em.SetMaxBytes(2048)
	if em.maxBytes != 2048 {
		t.Errorf("expected 2048, got %d", em.maxBytes)
	}
}

func TestEstimateMemoryString(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1024)

	s.Set("key", store.CacheObject{Type: store.STRING, Value: "hello"})

	mem := em.estimateMemory()
	if mem <= 0 {
		t.Error("expected positive memory estimate")
	}
}

func TestEstimateMemoryHash(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1024)

	s.Set("key", store.CacheObject{
		Type:  store.HASH,
		Value: map[string]string{"field": "value"},
	})

	mem := em.estimateMemory()
	if mem <= 0 {
		t.Error("expected positive memory estimate")
	}
}

func TestEstimateMemoryList(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1024)

	s.Set("key", store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a", "b", "c"},
	})

	mem := em.estimateMemory()
	if mem <= 0 {
		t.Error("expected positive memory estimate")
	}
}

func TestEstimateMemoryZSet(t *testing.T) {
	s := setupTestStore()
	em := NewEvictionManager(s, AllKeysLRU, 1024)

	s.Set("key", store.CacheObject{
		Type:  store.ZSET,
		Value: map[string]float64{"member": 1.5},
	})

	mem := em.estimateMemory()
	if mem <= 0 {
		t.Error("expected positive memory estimate")
	}
}

func TestPolicyConstants(t *testing.T) {
	if NoEviction != "noeviction" {
		t.Error("NoEviction constant mismatch")
	}
	if AllKeysLRU != "allkeys-lru" {
		t.Error("AllKeysLRU constant mismatch")
	}
	if AllKeysLFU != "allkeys-lfu" {
		t.Error("AllKeysLFU constant mismatch")
	}
	if AllKeysRandom != "allkeys-random" {
		t.Error("AllKeysRandom constant mismatch")
	}
	if VolatileLRU != "volatile-lru" {
		t.Error("VolatileLRU constant mismatch")
	}
	if VolatileLFU != "volatile-lfu" {
		t.Error("VolatileLFU constant mismatch")
	}
	if VolatileRandom != "volatile-random" {
		t.Error("VolatileRandom constant mismatch")
	}
	if VolatileTTL != "volatile-ttl" {
		t.Error("VolatileTTL constant mismatch")
	}
}
