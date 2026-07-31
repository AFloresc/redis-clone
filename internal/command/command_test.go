package command

import (
	"strings"
	"testing"

	"github.com/vesal-j/gocache/internal/store"
)

func setupTestCommand() *CommandImpl {
	st := store.NewStore()
	return NewCommand(st)
}

func TestPing(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Ping([]string{})
	if string(result) != "+PONG\r\n" {
		t.Errorf("expected +PONG, got %s", string(result))
	}
	result = cmd.Ping([]string{"hello"})
	if string(result) != "+hello\r\n" {
		t.Errorf("expected +hello, got %s", string(result))
	}
}

func TestSetAndGet(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Set([]string{"key1", "value1"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
	result = cmd.Get([]string{"key1"})
	if string(result) != "$6\r\nvalue1\r\n" {
		t.Errorf("expected $6\\r\\nvalue1\\r\\n, got %s", string(result))
	}
}

func TestSetError(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Set([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error for wrong args")
	}
}

func TestGetNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Get([]string{"nonexistent"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestGetWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Get([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestDel(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	cmd.Set([]string{"key2", "value2"})
	result := cmd.Del([]string{"key1", "key3"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestDelNoArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Del([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestExists(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.Exists([]string{"key1", "key2"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestExistsNoArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Exists([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestIncrDecr(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Incr([]string{"counter"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
	result = cmd.Incr([]string{"counter"})
	if string(result) != ":2\r\n" {
		t.Errorf("expected :2, got %s", string(result))
	}
	result = cmd.Decr([]string{"counter"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestIncrWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Incr([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestIncrNonNumeric(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key", "abc"})
	result := cmd.Incr([]string{"key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error for non-numeric")
	}
}

func TestIncrWrongType(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Store.Set("key", store.CacheObject{Type: store.LIST, Value: []string{"a"}})
	result := cmd.Incr([]string{"key"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE")
	}
}

func TestDecrWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Decr([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestDecrNonNumeric(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key", "abc"})
	result := cmd.Decr([]string{"key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error for non-numeric")
	}
}

func TestDecrWrongType(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Store.Set("key", store.CacheObject{Type: store.LIST, Value: []string{"a"}})
	result := cmd.Decr([]string{"key"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE")
	}
}

func TestIncrByDecrBy(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Incr([]string{"counter"})
	cmd.Incr([]string{"counter"})
	cmd.Incr([]string{"counter"})
	result := cmd.IncrBy([]string{"counter", "5"})
	if string(result) != ":8\r\n" {
		t.Errorf("expected :8, got %s", string(result))
	}
	result = cmd.DecrBy([]string{"counter", "3"})
	if string(result) != ":5\r\n" {
		t.Errorf("expected :5, got %s", string(result))
	}
}

func TestIncrByWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.IncrBy([]string{"key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestIncrByBadValue(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key", "abc"})
	result := cmd.IncrBy([]string{"key", "5"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error for non-numeric")
	}
}

func TestIncrByWrongType(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Store.Set("key", store.CacheObject{Type: store.LIST, Value: []string{"a"}})
	result := cmd.IncrBy([]string{"key", "5"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE")
	}
}

func TestIncrByNewKey(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.IncrBy([]string{"newkey", "10"})
	if string(result) != ":10\r\n" {
		t.Errorf("expected :10, got %s", string(result))
	}
}

func TestDecrByWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.DecrBy([]string{"key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestDecrByBadValue(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key", "abc"})
	result := cmd.DecrBy([]string{"key", "5"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error for non-numeric")
	}
}

func TestDecrByWrongType(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Store.Set("key", store.CacheObject{Type: store.LIST, Value: []string{"a"}})
	result := cmd.DecrBy([]string{"key", "5"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE")
	}
}

func TestDecrByNewKey(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.DecrBy([]string{"newkey", "10"})
	if string(result) != ":-10\r\n" {
		t.Errorf("expected :-10, got %s", string(result))
	}
}

func TestAppend(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "hello"})
	result := cmd.Append([]string{"key1", " world"})
	if string(result) != ":11\r\n" {
		t.Errorf("expected :11, got %s", string(result))
	}
}

func TestAppendNewKey(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Append([]string{"newkey", "hello"})
	if string(result) != ":5\r\n" {
		t.Errorf("expected :5, got %s", string(result))
	}
}

func TestAppendWrongType(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Store.Set("key", store.CacheObject{Type: store.LIST, Value: []string{"a"}})
	result := cmd.Append([]string{"key", "hello"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE")
	}
}

func TestAppendWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Append([]string{"key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestSetEX(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SetEX([]string{"key1", "10", "value1"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestSetEXWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SetEX([]string{"key1", "10"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestSetNX(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SetNX([]string{"key1", "value1"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
	result = cmd.SetNX([]string{"key1", "value2"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestSetNXWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SetNX([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestPSetEX(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PSetEX([]string{"key1", "1000", "value1"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestPSetEXWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PSetEX([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestMSetMGet(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.MSet([]string{"key1", "value1", "key2", "value2"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
	result = cmd.MGet([]string{"key1", "key2", "key3"})
	if string(result) != "*3\r\n$6\r\nvalue1\r\n$6\r\nvalue2\r\n$-1\r\n" {
		t.Errorf("unexpected result: %s", string(result))
	}
}

func TestMSetWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.MSet([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestMSetOddArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.MSet([]string{"key1", "value1", "key2"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error for odd args")
	}
}

func TestMGetNoArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.MGet([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestMSetNX(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.MSetNX([]string{"key1", "v1", "key2", "v2"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
	result = cmd.MSetNX([]string{"key1", "v3", "key3", "v3"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestMSetNXWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.MSetNX([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestGetSet(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "old"})
	result := cmd.GetSet([]string{"key1", "new"})
	if string(result) != "$3\r\nold\r\n" {
		t.Errorf("expected old value, got %s", string(result))
	}
}

func TestGetSetNewKey(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GetSet([]string{"newkey", "value"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestGetSetWrongType(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Store.Set("key", store.CacheObject{Type: store.LIST, Value: []string{"a"}})
	result := cmd.GetSet([]string{"key", "value"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE")
	}
}

func TestGetSetWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GetSet([]string{"key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestExpireTTL(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.Expire([]string{"key1", "60"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestExpireNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Expire([]string{"nokey", "60"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestExpireWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Expire([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestExpireAt(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.ExpireAt([]string{"key1", "9999999999"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestExpireAtNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ExpireAt([]string{"nokey", "9999999999"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestExpireAtPast(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.ExpireAt([]string{"key1", "1"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestExpireAtWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ExpireAt([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestPersist(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetEX([]string{"key1", "60", "value1"})
	result := cmd.Persist([]string{"key1"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestPersistNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Persist([]string{"nokey"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestPersistNoTTL(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.Persist([]string{"key1"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestPersistWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Persist([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestPExpire(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.PExpire([]string{"key1", "60000"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestPExpireNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PExpire([]string{"nokey", "60000"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestPExpireWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PExpire([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestPExpireAt(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.PExpireAt([]string{"key1", "9999999999000"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestPExpireAtNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PExpireAt([]string{"nokey", "9999999999000"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestPExpireAtPast(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.PExpireAt([]string{"key1", "1"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestPExpireAtWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PExpireAt([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestTTL(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.TTL([]string{"key1"})
	if string(result) != ":-1\r\n" {
		t.Errorf("expected :-1, got %s", string(result))
	}
}

func TestTTLWithExpire(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetEX([]string{"key1", "60", "value1"})
	result := cmd.TTL([]string{"key1"})
	if !strings.Contains(string(result), ":60") {
		t.Errorf("expected :60, got %s", string(result))
	}
}

func TestTTLNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.TTL([]string{"nokey"})
	if string(result) != ":-2\r\n" {
		t.Errorf("expected :-2, got %s", string(result))
	}
}

func TestTTLWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.TTL([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestPTTL(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.PTTL([]string{"key1"})
	if string(result) != ":-1\r\n" {
		t.Errorf("expected :-1, got %s", string(result))
	}
}

func TestPTTLWithExpire(t *testing.T) {
	cmd := setupTestCommand()
	cmd.PSetEX([]string{"key1", "60000", "value1"})
	result := cmd.PTTL([]string{"key1"})
	if strings.Contains(string(result), ":-1") || strings.Contains(string(result), ":-2") {
		t.Errorf("expected positive pttl, got %s", string(result))
	}
}

func TestPTTLNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PTTL([]string{"nokey"})
	if string(result) != ":-2\r\n" {
		t.Errorf("expected :-2, got %s", string(result))
	}
}

func TestPTTLWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PTTL([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestKeys(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "v1"})
	cmd.Set([]string{"key2", "v2"})
	result := cmd.Keys([]string{"*"})
	if !strings.Contains(string(result), "key1") || !strings.Contains(string(result), "key2") {
		t.Errorf("expected both keys, got %s", string(result))
	}
}

func TestKeysWithPattern(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"user:1", "v1"})
	cmd.Set([]string{"order:1", "v2"})
	result := cmd.Keys([]string{"user:*"})
	if !strings.Contains(string(result), "user:1") {
		t.Errorf("expected user:1, got %s", string(result))
	}
}

func TestKeysDefaultPattern(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "v1"})
	result := cmd.Keys([]string{})
	if !strings.Contains(string(result), "key1") {
		t.Errorf("expected key1, got %s", string(result))
	}
}

func TestRename(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.Rename([]string{"key1", "key2"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestRenameNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Rename([]string{"key1", "key2"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error for non-existent key")
	}
}

func TestRenameWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Rename([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestRenameNX(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.RenameNX([]string{"key1", "key2"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestRenameNXDestExists(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	cmd.Set([]string{"key2", "value2"})
	result := cmd.RenameNX([]string{"key1", "key2"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestRenameNXSourceNotExists(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.RenameNX([]string{"key1", "key2"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestRenameNXWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.RenameNX([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestFlushAll(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	cmd.Set([]string{"key2", "value2"})
	result := cmd.FlushAll([]string{})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestFlushDB(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.FlushDB([]string{})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestStrlen(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "hello"})
	result := cmd.Strlen([]string{"key1"})
	if string(result) != ":5\r\n" {
		t.Errorf("expected :5, got %s", string(result))
	}
}

func TestStrlenNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Strlen([]string{"nonexistent"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestStrlenWrongType(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Store.Set("key", store.CacheObject{Type: store.LIST, Value: []string{"a"}})
	result := cmd.Strlen([]string{"key"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE")
	}
}

func TestStrlenWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Strlen([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestGetrange(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "hello world"})
	result := cmd.Getrange([]string{"key1", "0", "4"})
	if string(result) != "$5\r\nhello\r\n" {
		t.Errorf("expected hello, got %s", string(result))
	}
}

func TestGetrangeNegative(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "hello world"})
	result := cmd.Getrange([]string{"key1", "-5", "-1"})
	if string(result) != "$5\r\nworld\r\n" {
		t.Errorf("expected world, got %s", string(result))
	}
}

func TestGetrangeNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Getrange([]string{"nonexistent", "0", "4"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestGetrangeWrongType(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Store.Set("key", store.CacheObject{Type: store.LIST, Value: []string{"a"}})
	result := cmd.Getrange([]string{"key", "0", "4"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE")
	}
}

func TestGetrangeStartGreaterThanEnd(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "hello"})
	result := cmd.Getrange([]string{"key1", "4", "0"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestGetrangeWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Getrange([]string{"key1"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestTypeCmd(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	result := cmd.Type([]string{"key1"})
	if string(result) != "+string\r\n" {
		t.Errorf("expected +string, got %s", string(result))
	}
	result = cmd.Type([]string{"nonexistent"})
	if string(result) != "+none\r\n" {
		t.Errorf("expected +none, got %s", string(result))
	}
}

func TestTypeWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Type([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestDBSIZE(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "value1"})
	cmd.Set([]string{"key2", "value2"})
	result := cmd.DBSIZE([]string{})
	if string(result) != ":2\r\n" {
		t.Errorf("expected :2, got %s", string(result))
	}
}

func TestAuth(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Auth([]string{""})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestAuthWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Auth([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestClient(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Client([]string{"LIST"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestClientSetname(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Client([]string{"SETNAME"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestClientGetname(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Client([]string{"GETNAME"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestClientID(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Client([]string{"ID"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestClientUnknown(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Client([]string{"UNKNOWN"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestClientNoArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Client([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestConfigGet(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Config([]string{"GET", "maxmemory"})
	if !strings.Contains(string(result), "maxmemory") {
		t.Errorf("expected maxmemory in result, got %s", string(result))
	}
}

func TestConfigSet(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Config([]string{"SET", "maxmemory", "100"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestConfigResetstat(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Config([]string{"RESETSTAT", "unused"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestConfigUnknown(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Config([]string{"UNKNOWN", "key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestConfigWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Config([]string{"GET"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestInfo(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Info([]string{})
	if !strings.Contains(string(result), "redis_version") {
		t.Errorf("expected redis_version in info, got %s", string(result))
	}
}

func TestMemoryUsage(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Memory([]string{"USAGE", "key"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestMemoryDoctor(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Memory([]string{"DOCTOR"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestMemoryStats(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Memory([]string{"STATS"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestMemoryMallocStats(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Memory([]string{"MALLOC-STATS"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestMemoryUnknown(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Memory([]string{"UNKNOWN"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestMemoryNoArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Memory([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestScan(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key1", "v1"})
	cmd.Set([]string{"key2", "v2"})
	result := cmd.Scan([]string{"0"})
	if !strings.Contains(string(result), "0") {
		t.Errorf("expected cursor 0, got %s", string(result))
	}
}

func TestScanWithMatch(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"user:1", "v1"})
	cmd.Set([]string{"order:1", "v2"})
	result := cmd.Scan([]string{"0", "MATCH", "user:*"})
	if !strings.Contains(string(result), "user:1") {
		t.Errorf("expected user:1, got %s", string(result))
	}
}

func TestScanWithCount(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"alpha", "v1"})
	cmd.Set([]string{"beta", "v2"})
	cmd.Set([]string{"gamma", "v3"})
	result := cmd.Scan([]string{"0", "COUNT", "2"})
	if !strings.HasPrefix(string(result), "*") {
		t.Errorf("expected array result, got %s", string(result))
	}
}

func TestScanNoArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Scan([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestCommand(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.Command([]string{})
	if !strings.Contains(string(result), "*0") {
		t.Errorf("expected empty array, got %s", string(result))
	}
}

func TestSetArgs(t *testing.T) {
	cmd := setupTestCommand()

	// Test NX on existing key
	cmd.Set([]string{"key1", "value1"})
	result := cmd.Set([]string{"key1", "value2", "NX"})
	if result != nil && string(result) != "$-1\r\n" {
		t.Errorf("expected $-1 for NX on existing key, got %s", string(result))
	}

	// Test XX on non-existing key
	result = cmd.Set([]string{"key3", "value3", "XX"})
	if result != nil && string(result) != "$-1\r\n" {
		t.Errorf("expected $-1 for XX on non-existing key, got %s", string(result))
	}

	// Test KEEPTTL
	cmd.SetEX([]string{"key4", "60", "value4"})
	result = cmd.Set([]string{"key4", "value5", "KEEPTTL"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK for KEEPTTL, got %s", string(result))
	}

	// Test PX
	result = cmd.Set([]string{"key5", "value5", "PX", "1000"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK for PX, got %s", string(result))
	}
}
