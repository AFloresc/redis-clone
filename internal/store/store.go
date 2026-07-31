package store

import (
	"sync"
	"time"
)

type CacheType string

const (
	STRING CacheType = "string"
	HASH   CacheType = "hash"
	LIST   CacheType = "list"
	SET    CacheType = "set"
	ZSET   CacheType = "zset"
)

type CacheObject struct {
	Type      CacheType
	Value     interface{}
	TTL       time.Duration
	CreatedAt int64
}

type Store struct {
	mu         sync.RWMutex
	Caches     map[string]CacheObject
	TTLManager *TTLManager
	Database   int
}

func NewStore() *Store {
	store := &Store{
		Caches:   make(map[string]CacheObject),
		Database: 0,
	}

	store.TTLManager = NewTTLManager(store)
	store.TTLManager.Start()
	return store
}

func (s *Store) Lock() {
	s.mu.Lock()
}

func (s *Store) Unlock() {
	s.mu.Unlock()
}

func (s *Store) RLock() {
	s.mu.RLock()
}

func (s *Store) RUnlock() {
	s.mu.RUnlock()
}

func (s *Store) Get(key string) (CacheObject, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	obj, ok := s.Caches[key]
	if !ok {
		return CacheObject{}, false
	}
	if obj.TTL > 0 && time.Now().Unix()-obj.CreatedAt > int64(obj.TTL.Seconds()) {
		return CacheObject{}, false
	}
	return obj, true
}

func (s *Store) Set(key string, obj CacheObject) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if obj.CreatedAt == 0 {
		obj.CreatedAt = time.Now().Unix()
	}
	s.Caches[key] = obj
}

func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.Caches[key]; ok {
		delete(s.Caches, key)
		return true
	}
	return false
}

func (s *Store) Exists(key string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	obj, ok := s.Caches[key]
	if !ok {
		return false
	}
	if obj.TTL > 0 && time.Now().Unix()-obj.CreatedAt > int64(obj.TTL.Seconds()) {
		return false
	}
	return true
}

func (s *Store) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.Caches))
	now := time.Now().Unix()
	for key, obj := range s.Caches {
		if obj.TTL > 0 && now-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			continue
		}
		keys = append(keys, key)
	}
	return keys
}

func (s *Store) Flush() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Caches = make(map[string]CacheObject)
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	count := 0
	now := time.Now().Unix()
	for _, obj := range s.Caches {
		if obj.TTL > 0 && now-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			continue
		}
		count++
	}
	return count
}

func (s *Store) Scan(cursor string, count int, pattern string) ([]string, string) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0)
	now := time.Now().Unix()
	for key, obj := range s.Caches {
		if obj.TTL > 0 && now-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			continue
		}
		if pattern == "" || matchPattern(pattern, key) {
			keys = append(keys, key)
		}
	}

	if count <= 0 {
		count = 10
	}

	startIdx := 0
	if cursor != "" {
		for i, k := range keys {
			if k > cursor {
				startIdx = i
				break
			}
		}
	}

	if startIdx >= len(keys) {
		return []string{}, "0"
	}

	endIdx := startIdx + count
	if endIdx > len(keys) {
		endIdx = len(keys)
	}

	result := keys[startIdx:endIdx]
	nextCursor := "0"
	if endIdx < len(keys) {
		nextCursor = keys[endIdx]
	}

	return result, nextCursor
}

func matchPattern(pattern, key string) bool {
	if pattern == "*" {
		return true
	}
	return matchGlob(pattern, key)
}

func matchGlob(pat, s string) bool {
	return matchGlobIdx(pat, 0, s, 0)
}

func matchGlobIdx(pat string, pi int, s string, si int) bool {
	for pi < len(pat) {
		if pat[pi] == '*' {
			pi++
			if pi >= len(pat) {
				return true
			}
			for i := si; i <= len(s); i++ {
				if matchGlobIdx(pat, pi, s, i) {
					return true
				}
			}
			return false
		} else if pat[pi] == '?' {
			if si >= len(s) {
				return false
			}
			pi++
			si++
		} else if pat[pi] == '[' {
			pi++
			negate := false
			if pi < len(pat) && pat[pi] == '^' {
				negate = true
				pi++
			}
			matched := false
			for pi < len(pat) && pat[pi] != ']' {
				if pi+2 < len(pat) && pat[pi+1] == '-' {
					if si < len(s) && s[si] >= pat[pi] && s[si] <= pat[pi+2] {
						matched = true
					}
					pi += 3
				} else {
					if si < len(s) && s[si] == pat[pi] {
						matched = true
					}
					pi++
				}
			}
			if pi < len(pat) {
				pi++
			}
			if negate {
				matched = !matched
			}
			if !matched {
				return false
			}
			si++
		} else {
			if si >= len(s) || s[si] != pat[pi] {
				return false
			}
			pi++
			si++
		}
	}
	return si == len(s)
}
