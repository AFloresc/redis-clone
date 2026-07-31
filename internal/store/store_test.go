package store

import (
	"testing"
	"time"
)

func TestNewStore(t *testing.T) {
	s := NewStore()
	if s == nil {
		t.Fatal("NewStore returned nil")
	}
	if s.Caches == nil {
		t.Fatal("Caches map not initialized")
	}
	if s.TTLManager == nil {
		t.Fatal("TTLManager not initialized")
	}
}

func TestStoreSetAndGet(t *testing.T) {
	s := NewStore()

	s.Set("key1", CacheObject{
		Type:  STRING,
		Value: "hello",
	})

	obj, ok := s.Get("key1")
	if !ok {
		t.Fatal("expected key1 to exist")
	}
	if obj.Type != STRING {
		t.Errorf("expected type string, got %s", obj.Type)
	}
	if obj.Value.(string) != "hello" {
		t.Errorf("expected value 'hello', got '%s'", obj.Value.(string))
	}
}

func TestStoreSetAutoCreatedAt(t *testing.T) {
	s := NewStore()
	s.Set("key1", CacheObject{Type: STRING, Value: "v"})
	obj, _ := s.Get("key1")
	if obj.CreatedAt == 0 {
		t.Error("expected CreatedAt to be auto-set on first set")
	}
}

func TestStoreDelete(t *testing.T) {
	s := NewStore()

	s.Set("key1", CacheObject{Type: STRING, Value: "hello"})

	if !s.Delete("key1") {
		t.Fatal("expected delete to return true")
	}

	if s.Exists("key1") {
		t.Fatal("expected key1 to be deleted")
	}

	if s.Delete("key1") {
		t.Fatal("expected delete to return false for non-existent key")
	}
}

func TestStoreExists(t *testing.T) {
	s := NewStore()

	if s.Exists("nonexistent") {
		t.Fatal("expected nonexistent key to not exist")
	}

	s.Set("key1", CacheObject{Type: STRING, Value: "hello"})

	if !s.Exists("key1") {
		t.Fatal("expected key1 to exist")
	}
}

func TestStoreGetExpiredTTL(t *testing.T) {
	s := NewStore()
	s.Set("key1", CacheObject{Type: STRING, Value: "hello", TTL: 1 * time.Second, CreatedAt: time.Now().Unix() - 10})
	_, ok := s.Get("key1")
	if ok {
		t.Fatal("expected expired key to not be returned")
	}
}

func TestStoreExistsExpiredTTL(t *testing.T) {
	s := NewStore()
	s.Set("key1", CacheObject{Type: STRING, Value: "hello", TTL: 1 * time.Second, CreatedAt: time.Now().Unix() - 10})
	if s.Exists("key1") {
		t.Fatal("expected expired key to not exist")
	}
}

func TestStoreKeys(t *testing.T) {
	s := NewStore()

	s.Set("key1", CacheObject{Type: STRING, Value: "v1"})
	s.Set("key2", CacheObject{Type: STRING, Value: "v2"})
	s.Set("key3", CacheObject{Type: STRING, Value: "v3"})

	keys := s.Keys()
	if len(keys) != 3 {
		t.Errorf("expected 3 keys, got %d", len(keys))
	}
}

func TestStoreKeysExcludesExpired(t *testing.T) {
	s := NewStore()
	s.Set("key1", CacheObject{Type: STRING, Value: "v1"})
	s.Set("key2", CacheObject{Type: STRING, Value: "v2", TTL: 1 * time.Second, CreatedAt: time.Now().Unix() - 10})
	keys := s.Keys()
	if len(keys) != 1 {
		t.Errorf("expected 1 key, got %d", len(keys))
	}
}

func TestStoreFlush(t *testing.T) {
	s := NewStore()

	s.Set("key1", CacheObject{Type: STRING, Value: "v1"})
	s.Set("key2", CacheObject{Type: STRING, Value: "v2"})

	s.Flush()

	if s.Len() != 0 {
		t.Errorf("expected 0 keys after flush, got %d", s.Len())
	}
}

func TestStoreLen(t *testing.T) {
	s := NewStore()

	s.Set("key1", CacheObject{Type: STRING, Value: "v1"})
	s.Set("key2", CacheObject{Type: STRING, Value: "v2"})

	if s.Len() != 2 {
		t.Errorf("expected 2 keys, got %d", s.Len())
	}
}

func TestStoreLenExcludesExpired(t *testing.T) {
	s := NewStore()
	s.Set("key1", CacheObject{Type: STRING, Value: "v1"})
	s.Set("key2", CacheObject{Type: STRING, Value: "v2", TTL: 1 * time.Second, CreatedAt: time.Now().Unix() - 10})
	if s.Len() != 1 {
		t.Errorf("expected 1 key, got %d", s.Len())
	}
}

func TestStoreConcurrentAccess(t *testing.T) {
	s := NewStore()

	done := make(chan bool)

	go func() {
		for i := 0; i < 100; i++ {
			s.Set("key", CacheObject{Type: STRING, Value: "value"})
		}
		done <- true
	}()

	go func() {
		for i := 0; i < 100; i++ {
			s.Get("key")
			s.Exists("key")
		}
		done <- true
	}()

	go func() {
		for i := 0; i < 100; i++ {
			s.Delete("key")
		}
		done <- true
	}()

	<-done
	<-done
	<-done
}

func TestStoreScan(t *testing.T) {
	s := NewStore()

	s.Set("user:1", CacheObject{Type: STRING, Value: "v1"})
	s.Set("user:2", CacheObject{Type: STRING, Value: "v2"})
	s.Set("order:1", CacheObject{Type: STRING, Value: "v3"})

	keys, cursor := s.Scan("0", 10, "user:*")
	if len(keys) != 2 {
		t.Errorf("expected 2 keys, got %d", len(keys))
	}
	if cursor != "0" {
		t.Errorf("expected cursor to be 0, got %s", cursor)
	}
}

func TestStoreScanEmptyPattern(t *testing.T) {
	s := NewStore()
	s.Set("a", CacheObject{Type: STRING, Value: "1"})
	s.Set("b", CacheObject{Type: STRING, Value: "2"})
	keys, _ := s.Scan("0", 10, "")
	if len(keys) != 2 {
		t.Errorf("expected 2 keys with empty pattern, got %d", len(keys))
	}
}

func TestStoreScanZeroCount(t *testing.T) {
	s := NewStore()
	s.Set("a", CacheObject{Type: STRING, Value: "1"})
	s.Set("b", CacheObject{Type: STRING, Value: "2"})
	keys, _ := s.Scan("0", 0, "")
	if len(keys) != 2 {
		t.Errorf("expected 2 keys with zero count, got %d", len(keys))
	}
}

func TestStoreScanWithCursor(t *testing.T) {
	s := NewStore()
	s.Set("a", CacheObject{Type: STRING, Value: "1"})
	s.Set("b", CacheObject{Type: STRING, Value: "2"})
	s.Set("c", CacheObject{Type: STRING, Value: "3"})

	keys, cursor := s.Scan("0", 1, "")
	if len(keys) != 1 {
		t.Errorf("expected 1 key, got %d", len(keys))
	}
	if cursor == "0" {
		t.Error("expected non-zero cursor")
	}
}

func TestStoreScanCursorPastEnd(t *testing.T) {
	s := NewStore()
	s.Set("b", CacheObject{Type: STRING, Value: "2"})
	s.Set("c", CacheObject{Type: STRING, Value: "3"})
	keys, _ := s.Scan("a", 10, "")
	if len(keys) != 2 {
		t.Errorf("expected 2 keys, got %d: %v", len(keys), keys)
	}
}

func TestStoreScanExcludesExpired(t *testing.T) {
	s := NewStore()
	s.Set("a", CacheObject{Type: STRING, Value: "1"})
	s.Set("b", CacheObject{Type: STRING, Value: "2", TTL: 1 * time.Second, CreatedAt: time.Now().Unix() - 10})
	keys, _ := s.Scan("0", 10, "")
	if len(keys) != 1 {
		t.Errorf("expected 1 key, got %d", len(keys))
	}
}

func TestMatchGlobStar(t *testing.T) {
	if !matchGlob("*", "anything") {
		t.Error("* should match anything")
	}
}

func TestMatchGlobQuestionMark(t *testing.T) {
	if !matchGlob("a?c", "abc") {
		t.Error("a?c should match abc")
	}
	if matchGlob("a?c", "ac") {
		t.Error("a?c should not match ac")
	}
	if matchGlob("a?c", "abbc") {
		t.Error("a?c should not match abbc")
	}
}

func TestMatchGlobBrackets(t *testing.T) {
	if !matchGlob("[abc]", "a") {
		t.Error("[abc] should match a")
	}
	if !matchGlob("[abc]", "b") {
		t.Error("[abc] should match b")
	}
	if matchGlob("[abc]", "d") {
		t.Error("[abc] should not match d")
	}
}

func TestMatchGlobBracketsRange(t *testing.T) {
	if !matchGlob("[a-z]", "m") {
		t.Error("[a-z] should match m")
	}
	if matchGlob("[a-z]", "A") {
		t.Error("[a-z] should not match A")
	}
}

func TestMatchGlobBracketsNegate(t *testing.T) {
	if matchGlob("[^abc]", "a") {
		t.Error("[^abc] should not match a")
	}
	if !matchGlob("[^abc]", "d") {
		t.Error("[^abc] should match d")
	}
}

func TestMatchGlobComplex(t *testing.T) {
	if !matchGlob("user:*", "user:123") {
		t.Error("user:* should match user:123")
	}
	if matchGlob("user:*", "order:1") {
		t.Error("user:* should not match order:1")
	}
	if !matchGlob("*.json", "test.json") {
		t.Error("*.json should match test.json")
	}
}

func TestMatchGlobExact(t *testing.T) {
	if !matchGlob("abc", "abc") {
		t.Error("abc should match abc")
	}
	if matchGlob("abc", "abd") {
		t.Error("abc should not match abd")
	}
}

func TestMatchPatternStar(t *testing.T) {
	if !matchPattern("*", "anything") {
		t.Error("* should match anything")
	}
}

func TestMatchPatternGlob(t *testing.T) {
	if !matchPattern("a*", "abc") {
		t.Error("a* should match abc")
	}
}

func TestTTLManagerStop(t *testing.T) {
	s := NewStore()
	s.TTLManager.Stop()
}

func TestTTLManagerIsExpired(t *testing.T) {
	s := NewStore()
	if !s.TTLManager.IsExpired("nonexistent") {
		t.Error("nonexistent key should be expired")
	}
	s.Set("active", CacheObject{Type: STRING, Value: "v"})
	if s.TTLManager.IsExpired("active") {
		t.Error("active key should not be expired")
	}
	s.Set("expiring", CacheObject{Type: STRING, Value: "v", TTL: 1 * time.Second, CreatedAt: time.Now().Unix() - 10})
	if !s.TTLManager.IsExpired("expiring") {
		t.Error("expiring key should be expired")
	}
}

func TestStoreLockUnlock(t *testing.T) {
	s := NewStore()
	s.Lock()
	s.Caches["key1"] = CacheObject{Type: STRING, Value: "v1"}
	s.Unlock()
	if s.Len() != 1 {
		t.Error("expected 1 key after Lock/Set/Unlock")
	}
}

func TestStoreRLockRUnlock(t *testing.T) {
	s := NewStore()
	s.Set("key1", CacheObject{Type: STRING, Value: "v1"})
	s.RLock()
	s.Get("key1")
	s.RUnlock()
}

func TestStoreGetNonExistent(t *testing.T) {
	s := NewStore()
	_, ok := s.Get("nonexistent")
	if ok {
		t.Error("expected ok=false for non-existent key")
	}
}

func TestStoreScanNoMatchingKeys(t *testing.T) {
	s := NewStore()
	s.Set("a", CacheObject{Type: STRING, Value: "1"})
	s.Set("b", CacheObject{Type: STRING, Value: "2"})
	keys, cursor := s.Scan("", 10, "zzz*")
	if len(keys) != 0 {
		t.Errorf("expected 0 keys, got %d", len(keys))
	}
	if cursor != "0" {
		t.Errorf("expected cursor 0, got %s", cursor)
	}
}

func TestMatchGlobStarNoMatch(t *testing.T) {
	if matchGlob("a*b", "ac") {
		t.Error("expected no match for 'a*b' on 'ac'")
	}
}

func TestMatchGlobQuestionMarkShort(t *testing.T) {
	if matchGlob("?", "") {
		t.Error("expected no match for '?' on empty string")
	}
}

func TestTTLManagerCleanupExpired(t *testing.T) {
	s := NewStore()
	s.Set("expired", CacheObject{
		Type:      STRING,
		Value:     "v",
		TTL:       1 * time.Second,
		CreatedAt: time.Now().Unix() - 10,
	})
	s.Set("active", CacheObject{
		Type:  STRING,
		Value: "v",
	})

	tm := NewTTLManager(s)
	tm.Start()
	defer tm.Stop()

	// Wait for cleanup to run (ticker is 100ms)
	time.Sleep(250 * time.Millisecond)

	_, ok := s.Get("expired")
	if ok {
		t.Error("expected expired key to be cleaned up")
	}
	_, ok = s.Get("active")
	if !ok {
		t.Error("expected active key to still exist")
	}
}
