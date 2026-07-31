package eviction

import (
	"sort"
	"sync"
	"time"

	"github.com/vesal-j/gocache/internal/store"
)

type Policy string

const (
	NoEviction       Policy = "noeviction"
	AllKeysLRU       Policy = "allkeys-lru"
	AllKeysLFU       Policy = "allkeys-lfu"
	AllKeysRandom    Policy = "allkeys-random"
	VolatileLRU      Policy = "volatile-lru"
	VolatileLFU      Policy = "volatile-lfu"
	VolatileRandom   Policy = "volatile-random"
	VolatileTTL      Policy = "volatile-ttl"
)

type AccessInfo struct {
	LastAccess int64
	Count      int64
}

type EvictionManager struct {
	mu      sync.RWMutex
	store   *store.Store
	policy  Policy
	maxBytes int64
	access  map[string]*AccessInfo
}

func NewEvictionManager(s *store.Store, policy Policy, maxBytes int64) *EvictionManager {
	return &EvictionManager{
		store:    s,
		policy:   policy,
		maxBytes: maxBytes,
		access:   make(map[string]*AccessInfo),
	}
}

func (em *EvictionManager) OnAccess(key string) {
	em.mu.Lock()
	defer em.mu.Unlock()

	info, ok := em.access[key]
	if !ok {
		em.access[key] = &AccessInfo{
			LastAccess: time.Now().UnixNano(),
			Count:      1,
		}
		return
	}
	info.LastAccess = time.Now().UnixNano()
	info.Count++
}

func (em *EvictionManager) OnDelete(key string) {
	em.mu.Lock()
	defer em.mu.Unlock()
	delete(em.access, key)
}

func (em *EvictionManager) ShouldEvict() bool {
	if em.maxBytes <= 0 {
		return false
	}
	return em.estimateMemory() > em.maxBytes
}

func (em *EvictionManager) Evict() bool {
	if em.policy == NoEviction || em.maxBytes <= 0 {
		return false
	}

	keys := em.getEvictionCandidates()
	if len(keys) == 0 {
		return false
	}

	key := keys[0]
	em.store.Delete(key)
	em.OnDelete(key)
	return true
}

func (em *EvictionManager) EvictN(n int) int {
	evicted := 0
	for i := 0; i < n; i++ {
		if !em.Evict() {
			break
		}
		evicted++
	}
	return evicted
}

func (em *EvictionManager) getEvictionCandidates() []string {
	em.mu.RLock()
	defer em.mu.RUnlock()

	allKeys := em.store.Keys()

	switch em.policy {
	case AllKeysLRU:
		return em.lruKeys(allKeys, false)
	case AllKeysLFU:
		return em.lfuKeys(allKeys, false)
	case AllKeysRandom:
		return em.randomKeys(allKeys, 1)
	case VolatileLRU:
		volatileKeys := em.filterVolatile(allKeys)
		return em.lruKeys(volatileKeys, true)
	case VolatileLFU:
		volatileKeys := em.filterVolatile(allKeys)
		return em.lfuKeys(volatileKeys, true)
	case VolatileRandom:
		volatileKeys := em.filterVolatile(allKeys)
		return em.randomKeys(volatileKeys, 1)
	case VolatileTTL:
		return em.ttlKeys(allKeys)
	default:
		return nil
	}
}

func (em *EvictionManager) lruKeys(keys []string, onlyVolatile bool) []string {
	type keyTime struct {
		key  string
		time int64
	}

	var items []keyTime
	for _, k := range keys {
		if info, ok := em.access[k]; ok {
			items = append(items, keyTime{key: k, time: info.LastAccess})
		} else {
			items = append(items, keyTime{key: k, time: 0})
		}
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].time < items[j].time
	})

	result := make([]string, len(items))
	for i, item := range items {
		result[i] = item.key
	}
	return result
}

func (em *EvictionManager) lfuKeys(keys []string, onlyVolatile bool) []string {
	type keyCount struct {
		key   string
		count int64
	}

	var items []keyCount
	for _, k := range keys {
		if info, ok := em.access[k]; ok {
			items = append(items, keyCount{key: k, count: info.Count})
		} else {
			items = append(items, keyCount{key: k, count: 0})
		}
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].count < items[j].count
	})

	result := make([]string, len(items))
	for i, item := range items {
		result[i] = item.key
	}
	return result
}

func (em *EvictionManager) randomKeys(keys []string, n int) []string {
	if n >= len(keys) {
		return keys
	}
	result := make([]string, n)
	perm := make([]int, len(keys))
	for i := range perm {
		perm[i] = i
	}
	for i := len(perm) - 1; i > 0; i-- {
		j := int(time.Now().UnixNano()) % (i + 1)
		perm[i], perm[j] = perm[j], perm[i]
	}
	for i := 0; i < n; i++ {
		result[i] = keys[perm[i]]
	}
	return result
}

func (em *EvictionManager) filterVolatile(keys []string) []string {
	em.store.RLock()
	defer em.store.RUnlock()

	var result []string
	for _, k := range keys {
		if obj, ok := em.store.Caches[k]; ok {
			if obj.TTL > 0 {
				result = append(result, k)
			}
		}
	}
	return result
}

func (em *EvictionManager) ttlKeys(keys []string) []string {
	em.store.RLock()
	defer em.store.RUnlock()

	type keyExpiry struct {
		key    string
		expiry int64
	}

	var items []keyExpiry
	now := time.Now().Unix()
	for _, k := range keys {
		if obj, ok := em.store.Caches[k]; ok {
			if obj.TTL > 0 {
				expiry := obj.CreatedAt + int64(obj.TTL.Seconds()) - now
				items = append(items, keyExpiry{key: k, expiry: expiry})
			}
		}
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].expiry < items[j].expiry
	})

	result := make([]string, len(items))
	for i, item := range items {
		result[i] = item.key
	}
	return result
}

func (em *EvictionManager) estimateMemory() int64 {
	em.store.RLock()
	defer em.store.RUnlock()

	var total int64
	for key, obj := range em.store.Caches {
		total += int64(len(key))
		switch v := obj.Value.(type) {
		case string:
			total += int64(len(v))
		case map[string]string:
			for mk, mv := range v {
				total += int64(len(mk) + len(mv))
			}
		case []string:
			for _, s := range v {
				total += int64(len(s))
			}
		case map[string]float64:
			for mk := range v {
				total += int64(len(mk)) + 8
			}
		}
		total += 64
	}
	return total
}

func (em *EvictionManager) GetPolicy() Policy {
	return em.policy
}

func (em *EvictionManager) SetPolicy(p Policy) {
	em.mu.Lock()
	defer em.mu.Unlock()
	em.policy = p
}

func (em *EvictionManager) SetMaxBytes(b int64) {
	em.mu.Lock()
	defer em.mu.Unlock()
	em.maxBytes = b
}
