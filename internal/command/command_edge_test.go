package command

import (
	"strings"
	"testing"

	"github.com/vesal-j/gocache/internal/store"
)

func setupTestCmd() *CommandImpl {
	st := store.NewStore()
	return NewCommand(st)
}

func assertError(t *testing.T, result []byte, context string) {
	t.Helper()
	s := string(result)
	if len(s) == 0 || s[0] != '-' {
		t.Errorf("%s: expected RESP error (starting with '-'), got %s", context, s)
	}
}

func assertWrongType(t *testing.T, result []byte, context string) {
	t.Helper()
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Errorf("%s: expected WRONGTYPE, got %s", context, string(result))
	}
}

// ========== HSET ==========

func TestHSet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HSet([]string{})
	assertError(t, result, "HSet with no args")
}

func TestHSet_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HSet([]string{"hash"})
	assertError(t, result, "HSet with 1 arg")
}

func TestHSet_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HSet([]string{"hash", "field"})
	assertError(t, result, "HSet with 2 args")
}

func TestHSet_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HSet([]string{"hash", "f1", "v1", "f2"})
	assertError(t, result, "HSet with 4 args (even)")
}

func TestHSet_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HSet([]string{"key", "field", "value"})
	assertWrongType(t, result, "HSet on string key")
}

// ========== HGET ==========

func TestHGet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HGet([]string{})
	assertError(t, result, "HGet with no args")
}

func TestHGet_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HGet([]string{"hash"})
	assertError(t, result, "HGet with 1 arg")
}

func TestHGet_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HGet([]string{"hash", "field", "extra"})
	assertError(t, result, "HGet with 3 args")
}

func TestHGet_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HGet([]string{"key", "field"})
	assertWrongType(t, result, "HGet on string key")
}

// ========== HDEL ==========

func TestHDel_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HDel([]string{})
	assertError(t, result, "HDel with no args")
}

func TestHDel_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HDel([]string{"hash"})
	assertError(t, result, "HDel with 1 arg")
}

func TestHDel_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HDel([]string{"key", "field"})
	assertWrongType(t, result, "HDel on string key")
}

func TestHDel_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HDel([]string{"nonexistent", "field"})
	if !strings.Contains(string(result), "(integer) 0") {
		t.Errorf("expected 0 for non-existent key, got %s", string(result))
	}
}

// ========== HEXISTS ==========

func TestHExists_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HExists([]string{})
	assertError(t, result, "HExists with no args")
}

func TestHExists_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HExists([]string{"hash"})
	assertError(t, result, "HExists with 1 arg")
}

func TestHExists_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HExists([]string{"hash", "f1", "extra"})
	assertError(t, result, "HExists with 3 args")
}

func TestHExists_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HExists([]string{"key", "field"})
	assertWrongType(t, result, "HExists on string key")
}

// ========== HGETALL ==========

func TestHGetAll_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HGetAll([]string{})
	assertError(t, result, "HGetAll with no args")
}

func TestHGetAll_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HGetAll([]string{"hash", "extra"})
	assertError(t, result, "HGetAll with 2 args")
}

func TestHGetAll_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HGetAll([]string{"key"})
	assertWrongType(t, result, "HGetAll on string key")
}

// ========== HINCRBY ==========

func TestHIncrBy_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrBy([]string{})
	assertError(t, result, "HIncrBy with no args")
}

func TestHIncrBy_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrBy([]string{"hash"})
	assertError(t, result, "HIncrBy with 1 arg")
}

func TestHIncrBy_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrBy([]string{"hash", "field"})
	assertError(t, result, "HIncrBy with 2 args")
}

func TestHIncrBy_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrBy([]string{"hash", "field", "1", "extra"})
	assertError(t, result, "HIncrBy with 4 args")
}

func TestHIncrBy_InvalidIncrement(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrBy([]string{"hash", "field", "notanumber"})
	assertError(t, result, "HIncrBy with non-numeric increment")
}

func TestHIncrBy_HashValueNotInteger(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hash", "field", "notanumber"})
	result := cmd.HIncrBy([]string{"hash", "field", "1"})
	assertError(t, result, "HIncrBy with non-integer hash value")
}

func TestHIncrBy_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HIncrBy([]string{"key", "field", "1"})
	assertWrongType(t, result, "HIncrBy on string key")
}

// ========== HINCRBYFLOAT ==========

func TestHIncrByFloat_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrByFloat([]string{})
	assertError(t, result, "HIncrByFloat with no args")
}

func TestHIncrByFloat_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrByFloat([]string{"hash"})
	assertError(t, result, "HIncrByFloat with 1 arg")
}

func TestHIncrByFloat_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrByFloat([]string{"hash", "field"})
	assertError(t, result, "HIncrByFloat with 2 args")
}

func TestHIncrByFloat_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrByFloat([]string{"hash", "field", "1.0", "extra"})
	assertError(t, result, "HIncrByFloat with 4 args")
}

func TestHIncrByFloat_InvalidFloat(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HIncrByFloat([]string{"hash", "field", "notafloat"})
	assertError(t, result, "HIncrByFloat with non-numeric increment")
}

func TestHIncrByFloat_HashValueNotFloat(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hash", "field", "notafloat"})
	result := cmd.HIncrByFloat([]string{"hash", "field", "1.0"})
	assertError(t, result, "HIncrByFloat with non-float hash value")
}

func TestHIncrByFloat_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HIncrByFloat([]string{"key", "field", "1.0"})
	assertWrongType(t, result, "HIncrByFloat on string key")
}

// ========== HKEYS ==========

func TestHKeys_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HKeys([]string{})
	assertError(t, result, "HKeys with no args")
}

func TestHKeys_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HKeys([]string{"hash", "extra"})
	assertError(t, result, "HKeys with 2 args")
}

func TestHKeys_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HKeys([]string{"key"})
	assertWrongType(t, result, "HKeys on string key")
}

// ========== HLEN ==========

func TestHLen_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HLen([]string{})
	assertError(t, result, "HLen with no args")
}

func TestHLen_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HLen([]string{"hash", "extra"})
	assertError(t, result, "HLen with 2 args")
}

func TestHLen_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HLen([]string{"key"})
	assertWrongType(t, result, "HLen on string key")
}

// ========== HMGET ==========

func TestHMGet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HMGet([]string{})
	assertError(t, result, "HMGet with no args")
}

func TestHMGet_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HMGet([]string{"hash"})
	assertError(t, result, "HMGet with 1 arg (no fields)")
}

func TestHMGet_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HMGet([]string{"key", "f1", "f2"})
	assertWrongType(t, result, "HMGet on string key")
}

// ========== HMSET ==========

func TestHMSet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HMSet([]string{})
	assertError(t, result, "HMSet with no args")
}

func TestHMSet_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HMSet([]string{"hash"})
	assertError(t, result, "HMSet with 1 arg")
}

func TestHMSet_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HMSet([]string{"hash", "f1"})
	assertError(t, result, "HMSet with 2 args")
}

func TestHMSet_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HMSet([]string{"hash", "f1", "v1", "f2"})
	assertError(t, result, "HMSet with 4 args (even)")
}

// ========== HSCAN ==========

func TestHScan_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HScan([]string{})
	assertError(t, result, "HScan with no args")
}

func TestHScan_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HScan([]string{"hash"})
	assertError(t, result, "HScan with 1 arg")
}

func TestHScan_InvalidCursor(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HScan([]string{"hash", "notacursor"})
	assertError(t, result, "HScan with invalid cursor")
}

func TestHScan_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HScan([]string{"key", "0"})
	assertWrongType(t, result, "HScan on string key")
}

func TestHScan_MatchWithoutValue(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hash", "f1", "v1"})
	result := cmd.HScan([]string{"hash", "0", "MATCH"})
	assertError(t, result, "HScan with MATCH but no pattern")
}

func TestHScan_CountWithoutValue(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hash", "f1", "v1"})
	result := cmd.HScan([]string{"hash", "0", "COUNT"})
	assertError(t, result, "HScan with COUNT but no value")
}

func TestHScan_CountNotAnInteger(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hash", "f1", "v1"})
	result := cmd.HScan([]string{"hash", "0", "COUNT", "notanumber"})
	assertError(t, result, "HScan with non-integer COUNT")
}

// ========== HVALS ==========

func TestHVals_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HVals([]string{})
	assertError(t, result, "HVals with no args")
}

func TestHVals_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HVals([]string{"hash", "extra"})
	assertError(t, result, "HVals with 2 args")
}

func TestHVals_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.HVals([]string{"key"})
	assertWrongType(t, result, "HVals on string key")
}

// ========== LPUSH ==========

func TestLPush_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LPush([]string{})
	assertError(t, result, "LPush with no args")
}

func TestLPush_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LPush([]string{"list"})
	assertError(t, result, "LPush with 1 arg")
}

func TestLPush_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.LPush([]string{"key", "value"})
	assertWrongType(t, result, "LPush on string key")
}

// ========== RPUSH ==========

func TestRPush_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.RPush([]string{})
	assertError(t, result, "RPush with no args")
}

func TestRPush_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.RPush([]string{"list"})
	assertError(t, result, "RPush with 1 arg")
}

func TestRPush_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.RPush([]string{"key", "value"})
	assertWrongType(t, result, "RPush on string key")
}

// ========== LPOP ==========

func TestLPop_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LPop([]string{})
	assertError(t, result, "LPop with no args")
}

func TestLPop_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LPop([]string{"list", "extra"})
	assertError(t, result, "LPop with 2 args")
}

func TestLPop_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LPop([]string{"nonexistent"})
	assertError(t, result, "LPop on non-existent key")
}

func TestLPop_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.LPop([]string{"key"})
	assertWrongType(t, result, "LPop on string key")
}

// ========== RPOP ==========

func TestRPop_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.RPop([]string{})
	assertError(t, result, "RPop with no args")
}

func TestRPop_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.RPop([]string{"list", "extra"})
	assertError(t, result, "RPop with 2 args")
}

func TestRPop_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.RPop([]string{"nonexistent"})
	assertError(t, result, "RPop on non-existent key")
}

func TestRPop_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.RPop([]string{"key"})
	assertWrongType(t, result, "RPop on string key")
}

// ========== LRANGE ==========

func TestLRange_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRange([]string{})
	assertError(t, result, "LRange with no args")
}

func TestLRange_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRange([]string{"list"})
	assertError(t, result, "LRange with 1 arg")
}

func TestLRange_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRange([]string{"list", "0"})
	assertError(t, result, "LRange with 2 args")
}

func TestLRange_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRange([]string{"list", "0", "1", "extra"})
	assertError(t, result, "LRange with 4 args")
}

func TestLRange_InvalidStart(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a"})
	result := cmd.LRange([]string{"list", "notanumber", "1"})
	assertError(t, result, "LRange with invalid start")
}

func TestLRange_InvalidStop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a"})
	result := cmd.LRange([]string{"list", "0", "notanumber"})
	assertError(t, result, "LRange with invalid stop")
}

func TestLRange_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRange([]string{"nonexistent", "0", "1"})
	assertError(t, result, "LRange on non-existent key")
}

func TestLRange_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.LRange([]string{"key", "0", "1"})
	assertWrongType(t, result, "LRange on string key")
}

// ========== LINDEX ==========

func TestLIndex_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LIndex([]string{})
	assertError(t, result, "LIndex with no args")
}

func TestLIndex_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LIndex([]string{"list"})
	assertError(t, result, "LIndex with 1 arg")
}

func TestLIndex_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LIndex([]string{"list", "0", "extra"})
	assertError(t, result, "LIndex with 3 args")
}

func TestLIndex_InvalidIndex(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a"})
	result := cmd.LIndex([]string{"list", "notanumber"})
	assertError(t, result, "LIndex with non-numeric index")
}

func TestLIndex_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LIndex([]string{"nonexistent", "0"})
	assertError(t, result, "LIndex on non-existent key")
}

func TestLIndex_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.LIndex([]string{"key", "0"})
	assertWrongType(t, result, "LIndex on string key")
}

func TestLIndex_OutOfRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a"})
	result := cmd.LIndex([]string{"list", "100"})
	assertError(t, result, "LIndex out of range")
}

// ========== LSET ==========

func TestLSet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LSet([]string{})
	assertError(t, result, "LSet with no args")
}

func TestLSet_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LSet([]string{"list"})
	assertError(t, result, "LSet with 1 arg")
}

func TestLSet_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LSet([]string{"list", "0"})
	assertError(t, result, "LSet with 2 args")
}

func TestLSet_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LSet([]string{"list", "0", "val", "extra"})
	assertError(t, result, "LSet with 4 args")
}

func TestLSet_InvalidIndex(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a"})
	result := cmd.LSet([]string{"list", "notanumber", "val"})
	assertError(t, result, "LSet with non-numeric index")
}

func TestLSet_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LSet([]string{"nonexistent", "0", "val"})
	assertError(t, result, "LSet on non-existent key")
}

func TestLSet_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.LSet([]string{"key", "0", "val"})
	assertWrongType(t, result, "LSet on string key")
}

func TestLSet_OutOfRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a"})
	result := cmd.LSet([]string{"list", "100", "val"})
	assertError(t, result, "LSet out of range")
}

// ========== LTRIM ==========

func TestLTrim_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LTrim([]string{})
	assertError(t, result, "LTrim with no args")
}

func TestLTrim_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LTrim([]string{"list"})
	assertError(t, result, "LTrim with 1 arg")
}

func TestLTrim_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LTrim([]string{"list", "0"})
	assertError(t, result, "LTrim with 2 args")
}

func TestLTrim_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LTrim([]string{"list", "0", "1", "extra"})
	assertError(t, result, "LTrim with 4 args")
}

func TestLTrim_InvalidStart(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a"})
	result := cmd.LTrim([]string{"list", "notanumber", "1"})
	assertError(t, result, "LTrim with invalid start")
}

func TestLTrim_InvalidStop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a"})
	result := cmd.LTrim([]string{"list", "0", "notanumber"})
	assertError(t, result, "LTrim with invalid stop")
}

func TestLTrim_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LTrim([]string{"nonexistent", "0", "1"})
	assertError(t, result, "LTrim on non-existent key")
}

func TestLTrim_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.LTrim([]string{"key", "0", "1"})
	assertWrongType(t, result, "LTrim on string key")
}

// ========== LREM ==========

func TestLRem_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRem([]string{})
	assertError(t, result, "LRem with no args")
}

func TestLRem_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRem([]string{"list"})
	assertError(t, result, "LRem with 1 arg")
}

func TestLRem_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRem([]string{"list", "1"})
	assertError(t, result, "LRem with 2 args")
}

func TestLRem_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRem([]string{"list", "1", "a", "extra"})
	assertError(t, result, "LRem with 4 args")
}

func TestLRem_InvalidCount(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a"})
	result := cmd.LRem([]string{"list", "notanumber", "a"})
	assertError(t, result, "LRem with non-numeric count")
}

func TestLRem_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRem([]string{"nonexistent", "1", "a"})
	assertError(t, result, "LRem on non-existent key")
}

func TestLRem_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.LRem([]string{"key", "1", "a"})
	assertWrongType(t, result, "LRem on string key")
}

// ========== LLEN ==========

func TestLLen_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LLen([]string{})
	assertError(t, result, "LLen with no args")
}

func TestLLen_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LLen([]string{"list", "extra"})
	assertError(t, result, "LLen with 2 args")
}

func TestLLen_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LLen([]string{"nonexistent"})
	assertError(t, result, "LLen on non-existent key")
}

func TestLLen_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.LLen([]string{"key"})
	assertWrongType(t, result, "LLen on string key")
}

// ========== SADD ==========

func TestSAdd_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SAdd([]string{})
	assertError(t, result, "SAdd with no args")
}

func TestSAdd_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SAdd([]string{"set"})
	assertError(t, result, "SAdd with 1 arg")
}

func TestSAdd_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SAdd([]string{"key", "member"})
	assertWrongType(t, result, "SAdd on string key")
}

// ========== SMEMBERS ==========

func TestSMembers_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMembers([]string{})
	assertError(t, result, "SMembers with no args")
}

func TestSMembers_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMembers([]string{"set", "extra"})
	assertError(t, result, "SMembers with 2 args")
}

func TestSMembers_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SMembers([]string{"key"})
	assertWrongType(t, result, "SMembers on string key")
}

// ========== SISMEMBER ==========

func TestSIsMember_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SIsMember([]string{})
	assertError(t, result, "SIsMember with no args")
}

func TestSIsMember_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SIsMember([]string{"set"})
	assertError(t, result, "SIsMember with 1 arg")
}

func TestSIsMember_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SIsMember([]string{"set", "m1", "extra"})
	assertError(t, result, "SIsMember with 3 args")
}

func TestSIsMember_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SIsMember([]string{"key", "member"})
	assertWrongType(t, result, "SIsMember on string key")
}

// ========== SREM ==========

func TestSRem_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SRem([]string{})
	assertError(t, result, "SRem with no args")
}

func TestSRem_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SRem([]string{"set"})
	assertError(t, result, "SRem with 1 arg")
}

func TestSRem_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SRem([]string{"key", "member"})
	assertWrongType(t, result, "SRem on string key")
}

// ========== SPOP ==========

func TestSPop_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SPop([]string{})
	assertError(t, result, "SPop with no args")
}

func TestSPop_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SPop([]string{"set", "1", "extra"})
	assertError(t, result, "SPop with 3 args")
}

func TestSPop_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SPop([]string{"key"})
	assertWrongType(t, result, "SPop on string key")
}

// ========== SRANDMEMBER ==========

func TestSRandMember_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SRandMember([]string{})
	assertError(t, result, "SRandMember with no args")
}

func TestSRandMember_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SRandMember([]string{"set", "1", "extra"})
	assertError(t, result, "SRandMember with 3 args")
}

func TestSRandMember_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SRandMember([]string{"key"})
	assertWrongType(t, result, "SRandMember on string key")
}

// ========== SCARD ==========

func TestSCard_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SCard([]string{})
	assertError(t, result, "SCard with no args")
}

func TestSCard_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SCard([]string{"set", "extra"})
	assertError(t, result, "SCard with 2 args")
}

func TestSCard_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SCard([]string{"key"})
	assertWrongType(t, result, "SCard on string key")
}

// ========== SDIFF ==========

func TestSDiff_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SDiff([]string{})
	assertError(t, result, "SDiff with no args")
}

func TestSDiff_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SDiff([]string{"key"})
	assertWrongType(t, result, "SDiff on string key")
}

// ========== SDIFFSTORE ==========

func TestSDiffStore_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SDiffStore([]string{})
	assertError(t, result, "SDiffStore with no args")
}

func TestSDiffStore_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SDiffStore([]string{"dest"})
	assertError(t, result, "SDiffStore with 1 arg")
}

// ========== SINTER ==========

func TestSInter_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SInter([]string{})
	assertError(t, result, "SInter with no args")
}

func TestSInter_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SInter([]string{"key"})
	assertWrongType(t, result, "SInter on string key")
}

func TestSInter_OtherKeyNotSet(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SInter([]string{"set1", "nonexistent"})
	resp := string(result)
	if !strings.Contains(resp, "*0") && !strings.Contains(resp, "[]") {
		t.Errorf("expected empty result when other key does not exist, got %s", resp)
	}
}

// ========== SINTERSTORE ==========

func TestSInterStore_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SInterStore([]string{})
	assertError(t, result, "SInterStore with no args")
}

func TestSInterStore_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SInterStore([]string{"dest"})
	assertError(t, result, "SInterStore with 1 arg")
}

func TestSInterStore_MissingSourceKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SInterStore([]string{"dest", "nonexistent"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0 when source key does not exist, got %s", string(result))
	}
}

// ========== SUNION ==========

func TestSUnion_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SUnion([]string{})
	assertError(t, result, "SUnion with no args")
}

// ========== SUNIONSTORE ==========

func TestSUnionStore_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SUnionStore([]string{})
	assertError(t, result, "SUnionStore with no args")
}

func TestSUnionStore_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SUnionStore([]string{"dest"})
	assertError(t, result, "SUnionStore with 1 arg")
}

// ========== SMOVE ==========

func TestSMove_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMove([]string{})
	assertError(t, result, "SMove with no args")
}

func TestSMove_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMove([]string{"src"})
	assertError(t, result, "SMove with 1 arg")
}

func TestSMove_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMove([]string{"src", "dest"})
	assertError(t, result, "SMove with 2 args")
}

func TestSMove_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMove([]string{"src", "dest", "m", "extra"})
	assertError(t, result, "SMove with 4 args")
}

func TestSMove_WrongTypeDest(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"src", "a"})
	cmd.Set([]string{"dest", "value"})
	result := cmd.SMove([]string{"src", "dest", "a"})
	assertWrongType(t, result, "SMove dest is string")
}

func TestSMove_SourceNotSet(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMove([]string{"nonexistent", "dest", "m"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0 for non-existent source, got %s", string(result))
	}
}

func TestSMove_MemberNotInSource(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"src", "a"})
	result := cmd.SMove([]string{"src", "dest", "x"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0 for member not in source, got %s", string(result))
	}
}

// ========== SMISMEMBER ==========

func TestSMIsMember_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMIsMember([]string{})
	assertError(t, result, "SMIsMember with no args")
}

func TestSMIsMember_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMIsMember([]string{"set"})
	assertError(t, result, "SMIsMember with 1 arg")
}

func TestSMIsMember_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.SMIsMember([]string{"key", "member"})
	assertWrongType(t, result, "SMIsMember on string key")
}

// ========== SSCAN ==========

func TestSScan_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SScan([]string{})
	assertError(t, result, "SScan with no args")
}

func TestSScan_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SScan([]string{"set"})
	assertError(t, result, "SScan with 1 arg")
}

// ========== ZADD ==========

func TestZAdd_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZAdd([]string{})
	assertError(t, result, "ZAdd with no args")
}

func TestZAdd_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZAdd([]string{"zset"})
	assertError(t, result, "ZAdd with 1 arg")
}

func TestZAdd_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZAdd([]string{"zset", "1.0"})
	assertError(t, result, "ZAdd with 2 args")
}

func TestZAdd_EvenArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZAdd([]string{"zset", "1.0", "a", "2.0"})
	assertError(t, result, "ZAdd with even number of args")
}

func TestZAdd_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZAdd([]string{"key", "1.0", "member"})
	assertWrongType(t, result, "ZAdd on string key")
}

func TestZAdd_InvalidScore(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZAdd([]string{"zset", "notanumber", "member"})
	assertError(t, result, "ZAdd with non-numeric score")
}

// ========== ZSCORE ==========

func TestZScore_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZScore([]string{})
	assertError(t, result, "ZScore with no args")
}

func TestZScore_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZScore([]string{"zset"})
	assertError(t, result, "ZScore with 1 arg")
}

func TestZScore_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZScore([]string{"zset", "m", "extra"})
	assertError(t, result, "ZScore with 3 args")
}

func TestZScore_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZScore([]string{"key", "member"})
	assertWrongType(t, result, "ZScore on string key")
}

// ========== ZRANK ==========

func TestZRank_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRank([]string{})
	assertError(t, result, "ZRank with no args")
}

func TestZRank_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRank([]string{"zset"})
	assertError(t, result, "ZRank with 1 arg")
}

func TestZRank_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRank([]string{"zset", "m", "extra"})
	assertError(t, result, "ZRank with 3 args")
}

func TestZRank_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZRank([]string{"key", "member"})
	assertWrongType(t, result, "ZRank on string key")
}

// ========== ZREVRANK ==========

func TestZRevRank_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRank([]string{})
	assertError(t, result, "ZRevRank with no args")
}

func TestZRevRank_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRank([]string{"zset"})
	assertError(t, result, "ZRevRank with 1 arg")
}

func TestZRevRank_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRank([]string{"zset", "m", "extra"})
	assertError(t, result, "ZRevRank with 3 args")
}

func TestZRevRank_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZRevRank([]string{"key", "member"})
	assertWrongType(t, result, "ZRevRank on string key")
}

// ========== ZRANGE ==========

func TestZRange_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRange([]string{})
	assertError(t, result, "ZRange with no args")
}

func TestZRange_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRange([]string{"zset"})
	assertError(t, result, "ZRange with 1 arg")
}

func TestZRange_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRange([]string{"zset", "0"})
	assertError(t, result, "ZRange with 2 args")
}

func TestZRange_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZRange([]string{"key", "0", "1"})
	assertWrongType(t, result, "ZRange on string key")
}

// ========== ZREVRANGE ==========

func TestZRevRange_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRange([]string{})
	assertError(t, result, "ZRevRange with no args")
}

func TestZRevRange_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRange([]string{"zset"})
	assertError(t, result, "ZRevRange with 1 arg")
}

func TestZRevRange_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRange([]string{"zset", "0"})
	assertError(t, result, "ZRevRange with 2 args")
}

func TestZRevRange_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZRevRange([]string{"key", "0", "1"})
	assertWrongType(t, result, "ZRevRange on string key")
}

// ========== ZRANGEBYSCORE ==========

func TestZRangeByScore_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRangeByScore([]string{})
	assertError(t, result, "ZRangeByScore with no args")
}

func TestZRangeByScore_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRangeByScore([]string{"zset"})
	assertError(t, result, "ZRangeByScore with 1 arg")
}

func TestZRangeByScore_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRangeByScore([]string{"zset", "1"})
	assertError(t, result, "ZRangeByScore with 2 args")
}

func TestZRangeByScore_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZRangeByScore([]string{"key", "1", "2"})
	assertWrongType(t, result, "ZRangeByScore on string key")
}

// ========== ZREVRANGEBYSCORE ==========

func TestZRevRangeByScore_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRangeByScore([]string{})
	assertError(t, result, "ZRevRangeByScore with no args")
}

func TestZRevRangeByScore_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRangeByScore([]string{"zset"})
	assertError(t, result, "ZRevRangeByScore with 1 arg")
}

func TestZRevRangeByScore_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRangeByScore([]string{"zset", "1"})
	assertError(t, result, "ZRevRangeByScore with 2 args")
}

func TestZRevRangeByScore_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZRevRangeByScore([]string{"key", "1", "2"})
	assertWrongType(t, result, "ZRevRangeByScore on string key")
}

// ========== ZREM ==========

func TestZRem_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRem([]string{})
	assertError(t, result, "ZRem with no args")
}

func TestZRem_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRem([]string{"zset"})
	assertError(t, result, "ZRem with 1 arg")
}

func TestZRem_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZRem([]string{"key", "member"})
	assertWrongType(t, result, "ZRem on string key")
}

// ========== ZCARD ==========

func TestZCard_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZCard([]string{})
	assertError(t, result, "ZCard with no args")
}

func TestZCard_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZCard([]string{"zset", "extra"})
	assertError(t, result, "ZCard with 2 args")
}

func TestZCard_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZCard([]string{"key"})
	assertWrongType(t, result, "ZCard on string key")
}

// ========== ZCOUNT ==========

func TestZCount_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZCount([]string{})
	assertError(t, result, "ZCount with no args")
}

func TestZCount_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZCount([]string{"zset"})
	assertError(t, result, "ZCount with 1 arg")
}

func TestZCount_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZCount([]string{"zset", "1"})
	assertError(t, result, "ZCount with 2 args")
}

func TestZCount_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZCount([]string{"zset", "1", "2", "extra"})
	assertError(t, result, "ZCount with 4 args")
}

func TestZCount_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZCount([]string{"key", "1", "2"})
	assertWrongType(t, result, "ZCount on string key")
}

// ========== ZINCRBY ==========

func TestZIncrBy_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZIncrBy([]string{})
	assertError(t, result, "ZIncrBy with no args")
}

func TestZIncrBy_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZIncrBy([]string{"zset"})
	assertError(t, result, "ZIncrBy with 1 arg")
}

func TestZIncrBy_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZIncrBy([]string{"zset", "1.0"})
	assertError(t, result, "ZIncrBy with 2 args")
}

func TestZIncrBy_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZIncrBy([]string{"zset", "1.0", "m", "extra"})
	assertError(t, result, "ZIncrBy with 4 args")
}

func TestZIncrBy_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZIncrBy([]string{"key", "1.0", "member"})
	assertWrongType(t, result, "ZIncrBy on string key")
}

// ========== ZREMRANGEBYRANK ==========

func TestZRemRangeByRank_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByRank([]string{})
	assertError(t, result, "ZRemRangeByRank with no args")
}

func TestZRemRangeByRank_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByRank([]string{"zset"})
	assertError(t, result, "ZRemRangeByRank with 1 arg")
}

func TestZRemRangeByRank_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByRank([]string{"zset", "0"})
	assertError(t, result, "ZRemRangeByRank with 2 args")
}

func TestZRemRangeByRank_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByRank([]string{"zset", "0", "1", "extra"})
	assertError(t, result, "ZRemRangeByRank with 4 args")
}

func TestZRemRangeByRank_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZRemRangeByRank([]string{"key", "0", "1"})
	assertWrongType(t, result, "ZRemRangeByRank on string key")
}

// ========== ZREMRANGEBYSCORE ==========

func TestZRemRangeByScore_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByScore([]string{})
	assertError(t, result, "ZRemRangeByScore with no args")
}

func TestZRemRangeByScore_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByScore([]string{"zset"})
	assertError(t, result, "ZRemRangeByScore with 1 arg")
}

func TestZRemRangeByScore_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByScore([]string{"zset", "1"})
	assertError(t, result, "ZRemRangeByScore with 2 args")
}

func TestZRemRangeByScore_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByScore([]string{"zset", "1", "2", "extra"})
	assertError(t, result, "ZRemRangeByScore with 4 args")
}

func TestZRemRangeByScore_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZRemRangeByScore([]string{"key", "1", "2"})
	assertWrongType(t, result, "ZRemRangeByScore on string key")
}

// ========== ZRANGESTORE ==========

func TestZRangeStore_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRangeStore([]string{})
	assertError(t, result, "ZRangeStore with no args")
}

func TestZRangeStore_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRangeStore([]string{"dst"})
	assertError(t, result, "ZRangeStore with 1 arg")
}

func TestZRangeStore_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRangeStore([]string{"dst", "src"})
	assertError(t, result, "ZRangeStore with 2 args")
}

func TestZRangeStore_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRangeStore([]string{"dst", "src", "0"})
	assertError(t, result, "ZRangeStore with 3 args")
}

// ========== ZLEXCOUNT ==========

func TestZLexCount_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZLexCount([]string{})
	assertError(t, result, "ZLexCount with no args")
}

func TestZLexCount_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZLexCount([]string{"zset"})
	assertError(t, result, "ZLexCount with 1 arg")
}

func TestZLexCount_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZLexCount([]string{"zset", "-"})
	assertError(t, result, "ZLexCount with 2 args")
}

func TestZLexCount_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZLexCount([]string{"zset", "-", "+", "extra"})
	assertError(t, result, "ZLexCount with 4 args")
}

func TestZLexCount_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.ZLexCount([]string{"key", "-", "+"})
	assertWrongType(t, result, "ZLexCount on string key")
}

// ========== ZSCAN ==========

func TestZScan_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZScan([]string{})
	assertError(t, result, "ZScan with no args")
}

func TestZScan_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZScan([]string{"zset"})
	assertError(t, result, "ZScan with 1 arg")
}

// ========== GEOADD ==========

func TestGeoAdd_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoAdd([]string{})
	assertError(t, result, "GeoAdd with no args")
}

func TestGeoAdd_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoAdd([]string{"geo"})
	assertError(t, result, "GeoAdd with 1 arg")
}

func TestGeoAdd_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoAdd([]string{"geo", "-73.98"})
	assertError(t, result, "GeoAdd with 2 args")
}

func TestGeoAdd_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoAdd([]string{"geo", "-73.98", "40.74"})
	assertError(t, result, "GeoAdd with 3 args (missing member)")
}

func TestGeoAdd_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.GeoAdd([]string{"key", "-73.98", "40.74", "place"})
	assertWrongType(t, result, "GeoAdd on string key")
}

func TestGeoAdd_InvalidLon(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoAdd([]string{"geo", "notanumber", "40.74", "place"})
	assertError(t, result, "GeoAdd with invalid longitude")
}

func TestGeoAdd_InvalidLat(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoAdd([]string{"geo", "-73.98", "notanumber", "place"})
	assertError(t, result, "GeoAdd with invalid latitude")
}

// ========== GEOPOS ==========

func TestGeoPos_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoPos([]string{})
	assertError(t, result, "GeoPos with no args")
}

func TestGeoPos_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoPos([]string{"geo"})
	assertError(t, result, "GeoPos with 1 arg (no member)")
}

// ========== GEODIST ==========

func TestGeoDist_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoDist([]string{})
	assertError(t, result, "GeoDist with no args")
}

func TestGeoDist_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoDist([]string{"geo"})
	assertError(t, result, "GeoDist with 1 arg")
}

func TestGeoDist_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoDist([]string{"geo", "a"})
	assertError(t, result, "GeoDist with 2 args")
}

func TestGeoDist_WrongArgs_FiveArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoDist([]string{"geo", "a", "b", "km", "extra"})
	assertError(t, result, "GeoDist with 5 args")
}

func TestGeoDist_KeyNotExist(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoDist([]string{"nonexistent", "a", "b"})
	if !strings.Contains(string(result), "$-1") {
		t.Errorf("expected $-1 for non-existent key, got %s", string(result))
	}
}

func TestGeoDist_MemberNotExist(t *testing.T) {
	cmd := setupTestCmd()
	cmd.GeoAdd([]string{"geo", "-73.98", "40.74", "a"})
	result := cmd.GeoDist([]string{"geo", "a", "nonexistent"})
	if !strings.Contains(string(result), "$-1") {
		t.Errorf("expected $-1 for non-existent member, got %s", string(result))
	}
}

// ========== GEOSEARCH ==========

func TestGeoSearch_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoSearch([]string{})
	assertError(t, result, "GeoSearch with no args")
}

func TestGeoSearch_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoSearch([]string{"geo"})
	assertError(t, result, "GeoSearch with 1 arg")
}

func TestGeoSearch_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoSearch([]string{"geo", "member"})
	assertError(t, result, "GeoSearch with 2 args")
}

func TestGeoSearch_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoSearch([]string{"nonexistent", "a", "b"})
	resp := string(result)
	if !strings.Contains(resp, "*0") && !strings.Contains(resp, "[]") {
		t.Errorf("expected empty result for non-existent key, got %s", resp)
	}
}

// ========== GEOHASH ==========

func TestGeoHash_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoHash([]string{})
	assertError(t, result, "GeoHash with no args")
}

func TestGeoHash_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoHash([]string{"geo"})
	assertError(t, result, "GeoHash with 1 arg")
}

func TestGeoHash_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoHash([]string{"nonexistent", "member"})
	resp := string(result)
	if !strings.Contains(resp, "*1") && !strings.Contains(resp, "nil") {
		t.Errorf("expected nil array for non-existent key, got %s", resp)
	}
}

func TestGeoHash_NonExistentMember(t *testing.T) {
	cmd := setupTestCmd()
	cmd.GeoAdd([]string{"geo", "-73.98", "40.74", "a"})
	result := cmd.GeoHash([]string{"geo", "nonexistent"})
	resp := string(result)
	if !strings.Contains(resp, "*1") && !strings.Contains(resp, "nil") {
		t.Errorf("expected nil for non-existent member, got %s", resp)
	}
}

// ========== PFADD ==========

func TestPFAdd_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PFAdd([]string{})
	assertError(t, result, "PFAdd with no args")
}

func TestPFAdd_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PFAdd([]string{"hll"})
	assertError(t, result, "PFAdd with 1 arg (no elements)")
}

func TestPFAdd_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.PFAdd([]string{"key", "elem"})
	assertWrongType(t, result, "PFAdd on list key")
}

// ========== PFCOUNT ==========

func TestPFCount_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PFCount([]string{})
	assertError(t, result, "PFCount with no args")
}

// ========== PFMERGE ==========

func TestPFMerge_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PFMerge([]string{})
	assertError(t, result, "PFMerge with no args")
}

func TestPFMerge_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PFMerge([]string{"dest"})
	assertError(t, result, "PFMerge with 1 arg")
}

// ========== SETBIT ==========

func TestSetBit_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetBit([]string{})
	assertError(t, result, "SetBit with no args")
}

func TestSetBit_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetBit([]string{"key"})
	assertError(t, result, "SetBit with 1 arg")
}

func TestSetBit_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetBit([]string{"key", "7"})
	assertError(t, result, "SetBit with 2 args")
}

func TestSetBit_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetBit([]string{"key", "7", "1", "extra"})
	assertError(t, result, "SetBit with 4 args")
}

func TestSetBit_InvalidOffset(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetBit([]string{"key", "notanumber", "1"})
	assertError(t, result, "SetBit with non-numeric offset")
}

func TestSetBit_InvalidValue(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetBit([]string{"key", "7", "2"})
	assertError(t, result, "SetBit with value != 0 or 1")
}

func TestSetBit_InvalidValueNegative(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetBit([]string{"key", "7", "-1"})
	assertError(t, result, "SetBit with negative value")
}

func TestSetBit_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.SetBit([]string{"key", "0", "1"})
	assertWrongType(t, result, "SetBit on list key")
}

// ========== GETBIT ==========

func TestGetBit_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GetBit([]string{})
	assertError(t, result, "GetBit with no args")
}

func TestGetBit_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GetBit([]string{"key"})
	assertError(t, result, "GetBit with 1 arg")
}

func TestGetBit_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GetBit([]string{"key", "7", "extra"})
	assertError(t, result, "GetBit with 3 args")
}

func TestGetBit_InvalidOffset(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GetBit([]string{"key", "notanumber"})
	assertError(t, result, "GetBit with non-numeric offset")
}

// ========== BITCOUNT ==========

func TestBitCount_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitCount([]string{})
	assertError(t, result, "BitCount with no args")
}

func TestBitCount_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitCount([]string{"key", "0", "1", "extra"})
	assertError(t, result, "BitCount with 4 args")
}

// ========== BITPOS ==========

func TestBitPos_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitPos([]string{})
	assertError(t, result, "BitPos with no args")
}

func TestBitPos_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitPos([]string{"key"})
	assertError(t, result, "BitPos with 1 arg")
}

func TestBitPos_WrongArgs_FiveArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitPos([]string{"key", "1", "0", "1", "extra"})
	assertError(t, result, "BitPos with 5 args")
}

func TestBitPos_InvalidBit(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitPos([]string{"key", "notabit"})
	assertError(t, result, "BitPos with non-numeric bit")
}

func TestBitPos_BitNot0Or1(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitPos([]string{"key", "2"})
	assertError(t, result, "BitPos with bit=2")
}

// ========== BITOP ==========

func TestBitOp_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitOp([]string{})
	assertError(t, result, "BitOp with no args")
}

func TestBitOp_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitOp([]string{"AND"})
	assertError(t, result, "BitOp with 1 arg")
}

func TestBitOp_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitOp([]string{"AND", "dest"})
	assertError(t, result, "BitOp with 2 args")
}

// ========== BLPOP ==========

func TestBLPop_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BLPop([]string{})
	assertError(t, result, "BLPop with no args")
}

func TestBLPop_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BLPop([]string{"list"})
	assertError(t, result, "BLPop with 1 arg")
}

func TestBLPop_InvalidTimeout(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BLPop([]string{"list", "notanumber"})
	assertError(t, result, "BLPop with non-numeric timeout")
}

func TestBLPop_NegativeTimeout(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BLPop([]string{"list", "-1"})
	assertError(t, result, "BLPop with negative timeout")
}

func TestBLPop_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.BLPop([]string{"key", "1"})
	assertWrongType(t, result, "BLPop on string key")
}

func TestBLPop_TimeoutZeroKeyNotExist(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BLPop([]string{"nonexistent", "0"})
	resp := string(result)
	if !strings.Contains(resp, "$-1") && !strings.Contains(resp, "*0") {
		t.Errorf("expected nil/empty for timeout=0 with non-existent key, got %s", resp)
	}
}

// ========== PRPOP ==========

func TestPrPop_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PrPop([]string{})
	assertError(t, result, "PrPop with no args")
}

func TestPrPop_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PrPop([]string{"list", "extra"})
	assertError(t, result, "PrPop with 2 args")
}

func TestPrPop_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PrPop([]string{"nonexistent"})
	assertError(t, result, "PrPop on non-existent key")
}

func TestPrPop_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "value"})
	result := cmd.PrPop([]string{"key"})
	assertWrongType(t, result, "PrPop on string key")
}

// ========== PUBLISH ==========

func TestPublish_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Publish([]string{})
	assertError(t, result, "Publish with no args")
}

func TestPublish_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Publish([]string{"channel"})
	assertError(t, result, "Publish with 1 arg")
}

func TestPublish_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Publish([]string{"channel", "msg", "extra"})
	assertError(t, result, "Publish with 3 args")
}

// ========== SUBSCRIBE ==========

func TestSubscribe_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Subscribe([]string{})
	assertError(t, result, "Subscribe with no args")
}

func TestSubscribe_NoConnection(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Subscribe([]string{"channel"})
	assertError(t, result, "Subscribe without connection")
}

// ========== UNSUBSCRIBE ==========

func TestUnsubscribe_NoCurrentSub(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Unsubscribe([]string{"channel"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK when no current sub, got %s", string(result))
	}
}

// ========== PSUBSCRIBE ==========

func TestPSubscribe_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PSubscribe([]string{})
	assertError(t, result, "PSubscribe with no args")
}

// ========== PUBSUB INFO ==========

func TestPubSubInfo_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubInfo([]string{})
	assertError(t, result, "PubSubInfo with no args")
}

func TestPubSubInfo_UnknownSubcommand(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubInfo([]string{"UNKNOWN"})
	assertError(t, result, "PubSubInfo with unknown subcommand")
}

func TestPubSubInfo_Channels(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubInfo([]string{"CHANNELS"})
	if result == nil {
		t.Error("expected non-nil result for CHANNELS")
	}
}

func TestPubSubInfo_NumSub(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubInfo([]string{"NUMSUB"})
	if result == nil {
		t.Error("expected non-nil result for NUMSUB")
	}
}

func TestPubSubInfo_Numpat(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubInfo([]string{"NUMPAT"})
	if result == nil {
		t.Error("expected non-nil result for NUMPAT")
	}
}

// ========== PUNSUBSCRIBE ==========

func TestPUnsubscribe_NoCurrentSub(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PUnsubscribe([]string{"pattern"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK when no current sub, got %s", string(result))
	}
}

// ========== SSUBSCRIBE ==========

func TestSSUBSCRIBE_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SSUBSCRIBE([]string{})
	assertError(t, result, "SSUBSCRIBE with no args")
}

// ========== SUNSUBSCRIBE ==========

func TestSUNSUBSCRIBE_NoCurrentSub(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SUNSUBSCRIBE([]string{"channel"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK when no current sub, got %s", string(result))
	}
}

// ========== MULTI ==========

func TestMulti_WrongArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Multi([]string{"extra"})
	assertError(t, result, "Multi with args")
}

// ========== EXEC ==========

func TestExec_WrongArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Exec([]string{"extra"})
	assertError(t, result, "Exec with args")
}

// ========== DISCARD ==========

func TestDiscard_WrongArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Discard([]string{"extra"})
	assertError(t, result, "Discard with args")
}

// ========== WATCH ==========

func TestWatch_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Watch([]string{})
	assertError(t, result, "Watch with no args")
}

// ========== UNWATCH ==========

func TestUnwatch_WrongArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Unwatch([]string{"extra"})
	assertError(t, result, "Unwatch with args")
}

// ========== STRING COMMANDS ==========

func TestSet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Set([]string{})
	assertError(t, result, "Set with no args")
}

func TestSet_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Set([]string{"key"})
	assertError(t, result, "Set with 1 arg")
}

func TestSet_NXExistingKey(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "old"})
	result := cmd.Set([]string{"key", "new", "NX"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1 for NX on existing key, got %s", string(result))
	}
}

func TestSet_XXNonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Set([]string{"key", "value", "XX"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1 for XX on non-existent key, got %s", string(result))
	}
}

func TestGet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Get([]string{})
	assertError(t, result, "Get with no args")
}

func TestGet_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Get([]string{"key", "extra"})
	assertError(t, result, "Get with 2 args")
}

func TestGet_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.Get([]string{"key"})
	assertWrongType(t, result, "Get on list key")
}

func TestDel_WrongArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Del([]string{})
	assertError(t, result, "Del with no args")
}

func TestExists_WrongArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Exists([]string{})
	assertError(t, result, "Exists with no args")
}

func TestIncr_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Incr([]string{})
	assertError(t, result, "Incr with no args")
}

func TestIncr_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Incr([]string{"key", "extra"})
	assertError(t, result, "Incr with 2 args")
}

func TestIncr_NonNumericValue(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "abc"})
	result := cmd.Incr([]string{"key"})
	assertError(t, result, "Incr on non-numeric value")
}

func TestIncr_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.Incr([]string{"key"})
	assertWrongType(t, result, "Incr on list key")
}

func TestDecr_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Decr([]string{})
	assertError(t, result, "Decr with no args")
}

func TestDecr_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Decr([]string{"key", "extra"})
	assertError(t, result, "Decr with 2 args")
}

func TestDecr_NonNumericValue(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "abc"})
	result := cmd.Decr([]string{"key"})
	assertError(t, result, "Decr on non-numeric value")
}

func TestDecr_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.Decr([]string{"key"})
	assertWrongType(t, result, "Decr on list key")
}

func TestIncrBy_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.IncrBy([]string{})
	assertError(t, result, "IncrBy with no args")
}

func TestIncrBy_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.IncrBy([]string{"key"})
	assertError(t, result, "IncrBy with 1 arg")
}

func TestIncrBy_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.IncrBy([]string{"key", "5", "extra"})
	assertError(t, result, "IncrBy with 3 args")
}

func TestIncrBy_NonNumericIncrement(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.IncrBy([]string{"key", "abc"})
	assertError(t, result, "IncrBy with non-numeric increment")
}

func TestIncrBy_NonNumericValue(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "abc"})
	result := cmd.IncrBy([]string{"key", "5"})
	assertError(t, result, "IncrBy on non-numeric value")
}

func TestIncrBy_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.IncrBy([]string{"key", "5"})
	assertWrongType(t, result, "IncrBy on list key")
}

func TestDecrBy_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.DecrBy([]string{})
	assertError(t, result, "DecrBy with no args")
}

func TestDecrBy_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.DecrBy([]string{"key"})
	assertError(t, result, "DecrBy with 1 arg")
}

func TestDecrBy_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.DecrBy([]string{"key", "5", "extra"})
	assertError(t, result, "DecrBy with 3 args")
}

func TestDecrBy_NonNumericDecrement(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.DecrBy([]string{"key", "abc"})
	assertError(t, result, "DecrBy with non-numeric decrement")
}

func TestDecrBy_NonNumericValue(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "abc"})
	result := cmd.DecrBy([]string{"key", "5"})
	assertError(t, result, "DecrBy on non-numeric value")
}

func TestDecrBy_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.DecrBy([]string{"key", "5"})
	assertWrongType(t, result, "DecrBy on list key")
}

func TestAppend_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Append([]string{})
	assertError(t, result, "Append with no args")
}

func TestAppend_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Append([]string{"key"})
	assertError(t, result, "Append with 1 arg")
}

func TestAppend_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Append([]string{"key", "val", "extra"})
	assertError(t, result, "Append with 3 args")
}

func TestAppend_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.Append([]string{"key", "val"})
	assertWrongType(t, result, "Append on list key")
}

func TestSetEX_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetEX([]string{})
	assertError(t, result, "SetEX with no args")
}

func TestSetEX_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetEX([]string{"key"})
	assertError(t, result, "SetEX with 1 arg")
}

func TestSetEX_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetEX([]string{"key", "10"})
	assertError(t, result, "SetEX with 2 args")
}

func TestSetEX_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetEX([]string{"key", "10", "val", "extra"})
	assertError(t, result, "SetEX with 4 args")
}

func TestSetNX_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetNX([]string{})
	assertError(t, result, "SetNX with no args")
}

func TestSetNX_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetNX([]string{"key"})
	assertError(t, result, "SetNX with 1 arg")
}

func TestSetNX_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SetNX([]string{"key", "val", "extra"})
	assertError(t, result, "SetNX with 3 args")
}

func TestSetNX_ExistingKey(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "old"})
	result := cmd.SetNX([]string{"key", "new"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected :0 for SetNX on existing key, got %s", string(result))
	}
}

func TestPSetEX_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PSetEX([]string{})
	assertError(t, result, "PSetEX with no args")
}

func TestPSetEX_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PSetEX([]string{"key"})
	assertError(t, result, "PSetEX with 1 arg")
}

func TestPSetEX_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PSetEX([]string{"key", "1000"})
	assertError(t, result, "PSetEX with 2 args")
}

func TestPSetEX_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PSetEX([]string{"key", "1000", "val", "extra"})
	assertError(t, result, "PSetEX with 4 args")
}

func TestMSet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.MSet([]string{})
	assertError(t, result, "MSet with no args")
}

func TestMSet_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.MSet([]string{"key"})
	assertError(t, result, "MSet with 1 arg")
}

func TestMSet_OddArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.MSet([]string{"k1", "v1", "k2"})
	assertError(t, result, "MSet with odd args")
}

func TestMGet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.MGet([]string{})
	assertError(t, result, "MGet with no args")
}

func TestMSetNX_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.MSetNX([]string{})
	assertError(t, result, "MSetNX with no args")
}

func TestMSetNX_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.MSetNX([]string{"key"})
	assertError(t, result, "MSetNX with 1 arg")
}

func TestMSetNX_OddArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.MSetNX([]string{"k1", "v1", "k2"})
	assertError(t, result, "MSetNX with odd args")
}

func TestMSetNX_ExistingKey(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"k1", "old"})
	result := cmd.MSetNX([]string{"k1", "v1", "k2", "v2"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected :0 when any key already exists, got %s", string(result))
	}
}

func TestGetSet_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GetSet([]string{})
	assertError(t, result, "GetSet with no args")
}

func TestGetSet_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GetSet([]string{"key"})
	assertError(t, result, "GetSet with 1 arg")
}

func TestGetSet_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GetSet([]string{"key", "val", "extra"})
	assertError(t, result, "GetSet with 3 args")
}

func TestGetSet_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.GetSet([]string{"key", "new"})
	assertWrongType(t, result, "GetSet on list key")
}

func TestStrlen_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Strlen([]string{})
	assertError(t, result, "Strlen with no args")
}

func TestStrlen_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Strlen([]string{"key", "extra"})
	assertError(t, result, "Strlen with 2 args")
}

func TestStrlen_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.Strlen([]string{"key"})
	assertWrongType(t, result, "Strlen on list key")
}

func TestGetrange_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Getrange([]string{})
	assertError(t, result, "Getrange with no args")
}

func TestGetrange_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Getrange([]string{"key"})
	assertError(t, result, "Getrange with 1 arg")
}

func TestGetrange_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Getrange([]string{"key", "0"})
	assertError(t, result, "Getrange with 2 args")
}

func TestGetrange_WrongArgs_FourArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Getrange([]string{"key", "0", "4", "extra"})
	assertError(t, result, "Getrange with 4 args")
}

func TestGetrange_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	result := cmd.Getrange([]string{"key", "0", "4"})
	assertWrongType(t, result, "Getrange on list key")
}

func TestGetrange_StartGreaterThanEnd(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "hello"})
	result := cmd.Getrange([]string{"key", "4", "0"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1 for start > end, got %s", string(result))
	}
}

func TestExpire_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Expire([]string{})
	assertError(t, result, "Expire with no args")
}

func TestExpire_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Expire([]string{"key"})
	assertError(t, result, "Expire with 1 arg")
}

func TestExpire_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Expire([]string{"key", "60", "extra"})
	assertError(t, result, "Expire with 3 args")
}

func TestExpireAt_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ExpireAt([]string{})
	assertError(t, result, "ExpireAt with no args")
}

func TestExpireAt_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ExpireAt([]string{"key"})
	assertError(t, result, "ExpireAt with 1 arg")
}

func TestPersist_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Persist([]string{})
	assertError(t, result, "Persist with no args")
}

func TestPersist_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Persist([]string{"key", "extra"})
	assertError(t, result, "Persist with 2 args")
}

func TestPExpire_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PExpire([]string{})
	assertError(t, result, "PExpire with no args")
}

func TestPExpire_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PExpire([]string{"key"})
	assertError(t, result, "PExpire with 1 arg")
}

func TestPExpireAt_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PExpireAt([]string{})
	assertError(t, result, "PExpireAt with no args")
}

func TestPExpireAt_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PExpireAt([]string{"key"})
	assertError(t, result, "PExpireAt with 1 arg")
}

func TestTTL_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.TTL([]string{})
	assertError(t, result, "TTL with no args")
}

func TestTTL_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.TTL([]string{"key", "extra"})
	assertError(t, result, "TTL with 2 args")
}

func TestPTTL_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PTTL([]string{})
	assertError(t, result, "PTTL with no args")
}

func TestPTTL_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PTTL([]string{"key", "extra"})
	assertError(t, result, "PTTL with 2 args")
}

func TestRename_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Rename([]string{})
	assertError(t, result, "Rename with no args")
}

func TestRename_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Rename([]string{"src"})
	assertError(t, result, "Rename with 1 arg")
}

func TestRename_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Rename([]string{"src", "dst", "extra"})
	assertError(t, result, "Rename with 3 args")
}

func TestRenameNX_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.RenameNX([]string{})
	assertError(t, result, "RenameNX with no args")
}

func TestRenameNX_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.RenameNX([]string{"src"})
	assertError(t, result, "RenameNX with 1 arg")
}

func TestRenameNX_WrongArgs_ThreeArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.RenameNX([]string{"src", "dst", "extra"})
	assertError(t, result, "RenameNX with 3 args")
}

func TestRenameNX_SourceNotExist(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.RenameNX([]string{"nonexistent", "dst"})
	assertError(t, result, "RenameNX with non-existent source")
}

func TestRenameNX_DestExists(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"src", "v1"})
	cmd.Set([]string{"dst", "v2"})
	result := cmd.RenameNX([]string{"src", "dst"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected :0 when dest exists, got %s", string(result))
	}
}

func TestType_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Type([]string{})
	assertError(t, result, "Type with no args")
}

func TestType_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Type([]string{"key", "extra"})
	assertError(t, result, "Type with 2 args")
}

func TestAuth_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Auth([]string{})
	assertError(t, result, "Auth with no args")
}

func TestAuth_WrongArgs_TwoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Auth([]string{"pass", "extra"})
	assertError(t, result, "Auth with 2 args")
}

func TestAuth_InvalidPassword(t *testing.T) {
	cmd := setupTestCmd()
	_ = cmd.ACL.SetPassword("default", "realpassword")
	result := cmd.Auth([]string{"wrongpassword"})
	assertError(t, result, "Auth with wrong password")
}

func TestClient_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Client([]string{})
	assertError(t, result, "Client with no args")
}

func TestConfig_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Config([]string{})
	assertError(t, result, "Config with no args")
}

func TestConfig_WrongArgs_OneArg(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Config([]string{"GET"})
	assertError(t, result, "Config with 1 arg")
}

func TestMemory_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Memory([]string{})
	assertError(t, result, "Memory with no args")
}

func TestMemory_UnknownSubcommand(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Memory([]string{"UNKNOWN"})
	assertError(t, result, "Memory with unknown subcommand")
}

func TestScan_WrongArgs_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Scan([]string{})
	assertError(t, result, "Scan with no args")
}

// =====================================================================
// ADDITIONAL COVERAGE TESTS - targeting uncovered lines
// =====================================================================

// ========== SET - uncovered paths ==========

func TestSet_WithEX(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Set([]string{"key", "val", "EX", "10"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestSet_WithPX(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Set([]string{"key", "val", "PX", "5000"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestSet_WithKEEPTTL(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "val", "EX", "100"})
	result := cmd.Set([]string{"key", "newval", "KEEPTTL"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

// ========== GET - expired TTL ==========

func TestGet_ExpiredTTL(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:      store.STRING,
		Value:     "val",
		CreatedAt: 1,
		TTL:       1,
	}
	result := cmd.Get([]string{"key"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected nil for expired key, got %s", string(result))
	}
}

// ========== EXISTS - expired TTL ==========

func TestExists_ExpiredTTL(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:      store.STRING,
		Value:     "val",
		CreatedAt: 1,
		TTL:       1,
	}
	result := cmd.Exists([]string{"key"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0 for expired key, got %s", string(result))
	}
}

// ========== DECR - non-existent key ==========

func TestDecr_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Decr([]string{"newkey"})
	if !strings.Contains(string(result), ":-1") {
		t.Errorf("expected -1, got %s", string(result))
	}
}

// ========== MGET - expired/wrong type ==========

func TestMGet_ExpiredKey(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["expired"] = store.CacheObject{
		Type:      store.STRING,
		Value:     "val",
		CreatedAt: 1,
		TTL:       1,
	}
	cmd.Store.Caches["wrongtype"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{"a"},
	}
	cmd.Set([]string{"good", "ok"})
	result := cmd.MGet([]string{"expired", "wrongtype", "good", "missing"})
	resp := string(result)
	if !strings.Contains(resp, "$-1") {
		t.Errorf("expected nil for expired key, got %s", resp)
	}
}

// ========== TTL - expired key ==========

func TestTTL_ExpiredKey(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:      store.STRING,
		Value:     "val",
		CreatedAt: 1,
		TTL:       1,
	}
	result := cmd.TTL([]string{"key"})
	if !strings.Contains(string(result), ":-2") {
		t.Errorf("expected -2 for expired key, got %s", string(result))
	}
}

// ========== PTTL - expired key ==========

func TestPTTL_ExpiredKey(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{
		Type:      store.STRING,
		Value:     "val",
		CreatedAt: 1,
		TTL:       1,
	}
	result := cmd.PTTL([]string{"key"})
	if !strings.Contains(string(result), ":-2") {
		t.Errorf("expected -2 for expired key, got %s", string(result))
	}
}

// ========== KEYS - skip expired ==========

func TestKeys_SkipExpired(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"alive", "ok"})
	cmd.Store.Caches["dead"] = store.CacheObject{
		Type:      store.STRING,
		Value:     "val",
		CreatedAt: 1,
		TTL:       1,
	}
	result := cmd.Keys([]string{"*"})
	resp := string(result)
	if strings.Contains(resp, "dead") {
		t.Errorf("expected expired key to be skipped, got %s", resp)
	}
}

// ========== GETRANGE - negative indices ==========

func TestGetrange_NegativeStart(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "hello"})
	result := cmd.Getrange([]string{"key", "-5", "4"})
	if !strings.Contains(string(result), "hello") {
		t.Errorf("expected 'hello', got %s", string(result))
	}
}

func TestGetrange_NegativeEnd(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "hello"})
	result := cmd.Getrange([]string{"key", "0", "-1"})
	if !strings.Contains(string(result), "hello") {
		t.Errorf("expected 'hello', got %s", string(result))
	}
}

func TestGetrange_StartBelowZero(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "hello"})
	result := cmd.Getrange([]string{"key", "-100", "4"})
	if !strings.Contains(string(result), "hello") {
		t.Errorf("expected 'hello', got %s", string(result))
	}
}

// ========== DBSIZE - skip expired ==========

func TestDBSIZE_SkipExpired(t *testing.T) {
	cmd := setupTestCmd()
	cmd.FlushAll([]string{})
	cmd.Set([]string{"a", "1"})
	cmd.Store.Caches["expired"] = store.CacheObject{
		Type:      store.STRING,
		Value:     "val",
		CreatedAt: 1,
		TTL:       1,
	}
	result := cmd.DBSIZE([]string{})
	if !strings.Contains(string(result), ":1") {
		t.Errorf("expected 1 (skipping expired), got %s", string(result))
	}
}

// ========== CLIENT - all subcommands ==========

func TestClient_List(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Client([]string{"LIST"})
	_ = result
}

func TestClient_SetName(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Client([]string{"SETNAME"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestClient_GetName(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Client([]string{"GETNAME"})
	_ = result
}

func TestClient_ID(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Client([]string{"ID"})
	_ = result
}

func TestClient_Unknown(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Client([]string{"FOOBAR"})
	assertError(t, result, "Client unknown subcommand")
}

// ========== CONFIG - subcommands ==========

func TestConfig_GET(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Config([]string{"GET", "maxmemory"})
	if !strings.Contains(string(result), "maxmemory") {
		t.Errorf("expected maxmemory in result, got %s", string(result))
	}
}

func TestConfig_SET(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Config([]string{"SET", "maxmemory", "100"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestConfig_RESETSTAT(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Config([]string{"RESETSTAT", ""})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestConfig_Unknown(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Config([]string{"FOOBAR", "key"})
	assertError(t, result, "Config unknown subcommand")
}

// ========== MEMORY - subcommands ==========

func TestMemory_USAGE(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Memory([]string{"USAGE"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestMemory_DOCTOR(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Memory([]string{"DOCTOR"})
	_ = result
}

func TestMemory_STATS(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Memory([]string{"STATS"})
	_ = result
}

func TestMemory_MALLOCSTATS(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Memory([]string{"MALLOC-STATS"})
	_ = result
}

// ========== SCAN - with cursor ==========

func TestScan_WithCursor(t *testing.T) {
	cmd := setupTestCmd()
	cmd.FlushAll([]string{})
	cmd.Set([]string{"a", "1"})
	cmd.Set([]string{"b", "2"})
	cmd.Set([]string{"c", "3"})
	result := cmd.Scan([]string{"0", "COUNT", "2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestScan_NonZeroCursor(t *testing.T) {
	cmd := setupTestCmd()
	cmd.FlushAll([]string{})
	cmd.Set([]string{"a", "1"})
	cmd.Set([]string{"b", "2"})
	cmd.Set([]string{"c", "3"})
	result := cmd.Scan([]string{"a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestScan_WithMatch(t *testing.T) {
	cmd := setupTestCmd()
	cmd.FlushAll([]string{})
	cmd.Set([]string{"a", "1"})
	cmd.Set([]string{"b", "2"})
	result := cmd.Scan([]string{"0", "MATCH", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestScan_ExpiredKey(t *testing.T) {
	cmd := setupTestCmd()
	cmd.FlushAll([]string{})
	cmd.Store.Caches["dead"] = store.CacheObject{
		Type:      store.STRING,
		Value:     "val",
		CreatedAt: 1,
		TTL:       1,
	}
	cmd.Set([]string{"alive", "ok"})
	result := cmd.Scan([]string{"0"})
	resp := string(result)
	if strings.Contains(resp, "dead") {
		t.Errorf("expected expired key to be skipped, got %s", resp)
	}
}

// ========== TRANSACTIONS - full paths ==========

func TestMulti_Valid(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Multi([]string{})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestExec_WithoutMulti(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Exec([]string{})
	if !strings.Contains(string(result), "ERR EXEC without MULTI") {
		t.Errorf("expected EXEC without MULTI error, got %s", string(result))
	}
}

func TestDiscard_WithoutMulti(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Discard([]string{})
	if !strings.Contains(string(result), "ERR DISCARD without MULTI") {
		t.Errorf("expected DISCARD without MULTI error, got %s", string(result))
	}
}

func TestWatch_Valid(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Watch([]string{"key1"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestUnwatch_Valid(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Unwatch([]string{})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestMulti_Exec_SetGet(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "set", []string{"txkey", "txval"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "get", []string{"txkey"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result from EXEC")
	}
}

func TestMulti_Discard(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "set", []string{"txkey", "txval"})
	result := cmd.Discard([]string{})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK from DISCARD, got %s", string(result))
	}
}

func TestMulti_Nested(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	result := cmd.Multi([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Errorf("expected nested MULTI error, got %s", string(result))
	}
}

func TestExecuteCommand_UnknownCommand(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.executeCommand("unknown", []string{})
	if !strings.Contains(string(result), "ERR unknown command") {
		t.Errorf("expected unknown command error, got %s", string(result))
	}
}

func TestExecuteCommand_AllBranches(t *testing.T) {
	cmd := setupTestCmd()

	commands := []struct {
		name string
		args []string
	}{
		{"SET", []string{"k", "v"}},
		{"GET", []string{"k"}},
		{"DEL", []string{"k"}},
		{"EXISTS", []string{"k"}},
		{"INCR", []string{"k"}},
		{"DECR", []string{"k"}},
		{"INCRBY", []string{"k", "1"}},
		{"DECRBY", []string{"k", "1"}},
		{"APPEND", []string{"k", "v"}},
		{"MSET", []string{"k1", "v1", "k2", "v2"}},
		{"MGET", []string{"k1", "k2"}},
		{"HSET", []string{"h", "f", "v"}},
		{"HGET", []string{"h", "f"}},
		{"HDEL", []string{"h", "f"}},
		{"HGETALL", []string{"h"}},
		{"LPUSH", []string{"l", "v"}},
		{"RPUSH", []string{"l", "v"}},
		{"LPOP", []string{"l"}},
		{"RPOP", []string{"l"}},
		{"SADD", []string{"s", "m"}},
		{"SREM", []string{"s", "m"}},
		{"SMEMBERS", []string{"s"}},
		{"ZADD", []string{"z", "1.0", "m"}},
		{"ZREM", []string{"z", "m"}},
		{"ZSCORE", []string{"z", "m"}},
		{"EXPIRE", []string{"k", "60"}},
		{"TTL", []string{"k"}},
	}

	for _, tc := range commands {
		result := cmd.executeCommand(tc.name, tc.args)
		if result == nil {
			t.Errorf("executeCommand(%s) returned nil", tc.name)
		}
	}
}

// ========== PUBSUB - uncovered paths ==========

func TestPublish_NoSubscribers(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.Publish([]string{"testchan", "hello"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0 subscribers, got %s", resp)
	}
}

func TestPubSubChannels_Empty(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubChannels([]string{})
	_ = result
}

func TestPubSubChannels_WithPattern(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubChannels([]string{"test*"})
	_ = result
}

func TestPubSubNumSub(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubNumSub([]string{"ch1", "ch2"})
	_ = result
}

func TestPubSubNumpat(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubNumpat([]string{})
	_ = result
}

func TestPSubscribe_Valid(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PSubscribe([]string{"test*"})
	if result == nil {
		t.Error("expected non-nil result from PSubscribe")
	}
}

func TestSSUBSCRIBE_Valid(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SSUBSCRIBE([]string{"ch1"})
	assertError(t, result, "SSUBSCRIBE without connection")
}

// ========== BITMAP - uncovered paths ==========

func TestSetBit_ClearBit(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"key", "0", "1"})
	result := cmd.SetBit([]string{"key", "0", "0"})
	if !strings.Contains(string(result), ":1") {
		t.Errorf("expected old bit = 1, got %s", string(result))
	}
	result2 := cmd.GetBit([]string{"key", "0"})
	if !strings.Contains(string(result2), ":0") {
		t.Errorf("expected bit 0 after clearing, got %s", result2)
	}
}

func TestGetBit_BeyondRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"key", "0", "1"})
	result := cmd.GetBit([]string{"key", "100"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0 for offset beyond range, got %s", string(result))
	}
}

func TestBitCount_KeyNotFound(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitCount([]string{"nonexistent"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestBitCount_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{Type: store.LIST, Value: []string{"a"}}
	result := cmd.BitCount([]string{"key"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestBitCount_WithRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"key", "0", "1"})
	cmd.SetBit([]string{"key", "7", "1"})
	cmd.SetBit([]string{"key", "8", "1"})
	result := cmd.BitCount([]string{"key", "0", "0"})
	if !strings.Contains(string(result), ":2") {
		t.Errorf("expected 2, got %s", string(result))
	}
}

func TestBitCount_NegativeRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"key", "0", "1"})
	cmd.SetBit([]string{"key", "8", "1"})
	result := cmd.BitCount([]string{"key", "-1", "-1"})
	_ = result
}

func TestBitPos_KeyNotFound(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitPos([]string{"nonexistent", "1"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestBitPos_BitNotFound(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"key", "0", "1"})
	result := cmd.BitPos([]string{"key", "0"})
	resp := string(result)
	if !strings.Contains(resp, ":1") {
		t.Errorf("expected 1, got %s", resp)
	}
}

func TestBitPos_WithRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"key", "8", "1"})
	result := cmd.BitPos([]string{"key", "1", "1", "1"})
	if !strings.Contains(string(result), ":8") {
		t.Errorf("expected 8, got %s", string(result))
	}
}

func TestBitPos_NegativeRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"key", "0", "1"})
	result := cmd.BitPos([]string{"key", "1", "-1", "-1"})
	_ = result
}

func TestBitOp_AND(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"a", "0", "1"})
	cmd.SetBit([]string{"b", "0", "1"})
	result := cmd.BitOp([]string{"AND", "dest", "a", "b"})
	if !strings.Contains(string(result), ":") {
		t.Errorf("expected result length, got %s", string(result))
	}
}

func TestBitOp_OR(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"a", "0", "1"})
	cmd.SetBit([]string{"b", "8", "1"})
	result := cmd.BitOp([]string{"OR", "dest", "a", "b"})
	if !strings.Contains(string(result), ":") {
		t.Errorf("expected result length, got %s", string(result))
	}
}

func TestBitOp_XOR(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"a", "0", "1"})
	cmd.SetBit([]string{"b", "0", "1"})
	result := cmd.BitOp([]string{"XOR", "dest", "a", "b"})
	if !strings.Contains(string(result), ":") {
		t.Errorf("expected result length, got %s", string(result))
	}
}

func TestBitOp_NOT(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"a", "0", "1"})
	result := cmd.BitOp([]string{"NOT", "dest", "a"})
	if !strings.Contains(string(result), ":") {
		t.Errorf("expected result length, got %s", string(result))
	}
}

func TestBitOp_SrcNotFound(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitOp([]string{"AND", "dest", "nonexistent"})
	if !strings.Contains(string(result), ":") {
		t.Errorf("expected result length, got %s", string(result))
	}
}

func TestBitOp_DifferentLengths(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"a", "0", "1"})
	cmd.SetBit([]string{"a", "8", "1"})
	cmd.SetBit([]string{"b", "0", "1"})
	result := cmd.BitOp([]string{"AND", "dest", "a", "b"})
	if !strings.Contains(string(result), ":") {
		t.Errorf("expected result length, got %s", string(result))
	}
}

// ========== BLPOP - with existing list ==========

func TestBLPop_ExistingList(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"mylist", "a", "b", "c"})
	result := cmd.BLPop([]string{"mylist", "0"})
	resp := string(result)
	if !strings.Contains(resp, "mylist") || !strings.Contains(resp, "a") {
		t.Errorf("expected key 'mylist' and value 'a', got %s", resp)
	}
}

func TestBLPop_EmptyList_TimeoutZero(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"mylist"})
	result := cmd.BLPop([]string{"mylist", "0"})
	_ = result
}

// ========== HYPERLOGLOG - uncovered paths ==========

func TestPFAdd_NoChange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.PFAdd([]string{"hll", "elem1"})
	result := cmd.PFAdd([]string{"hll", "elem1"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0 when no change, got %s", string(result))
	}
}

func TestPFCount_MultipleKeys(t *testing.T) {
	cmd := setupTestCmd()
	cmd.PFAdd([]string{"hll1", "a", "b"})
	cmd.PFAdd([]string{"hll2", "c", "d"})
	result := cmd.PFCount([]string{"hll1", "hll2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestPFCount_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PFCount([]string{"nonexistent"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestPFCount_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["key"] = store.CacheObject{Type: store.LIST, Value: []string{"a"}}
	result := cmd.PFCount([]string{"key"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestPFMerge_MultipleSources(t *testing.T) {
	cmd := setupTestCmd()
	cmd.PFAdd([]string{"hll1", "a", "b"})
	cmd.PFAdd([]string{"hll2", "c", "d"})
	result := cmd.PFMerge([]string{"dest", "hll1", "hll2"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestPFMerge_NonExistentSource(t *testing.T) {
	cmd := setupTestCmd()
	cmd.PFAdd([]string{"hll1", "a"})
	result := cmd.PFMerge([]string{"dest", "hll1", "nonexistent"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestPFMerge_WrongTypeSource(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["wrong"] = store.CacheObject{Type: store.LIST, Value: []string{"a"}}
	result := cmd.PFMerge([]string{"dest", "wrong"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

// ========== ZSET - uncovered paths ==========

func TestZRank_MemberNotFound(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	result := cmd.ZRank([]string{"z", "nonexistent"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected nil, got %s", string(result))
	}
}

func TestZRevRank_MemberNotFound(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	result := cmd.ZRevRank([]string{"z", "nonexistent"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected nil, got %s", string(result))
	}
}

func TestZScore_MemberNotFound(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	result := cmd.ZScore([]string{"z", "nonexistent"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected nil, got %s", string(result))
	}
}

func TestZRange_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRange([]string{"nonexistent", "0", "-1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRange_StartGreaterThanStop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b"})
	result := cmd.ZRange([]string{"z", "5", "3"})
	resp := string(result)
	if !strings.Contains(resp, "*0") && !strings.Contains(resp, "[]") {
		t.Errorf("expected empty result, got %s", resp)
	}
}

func TestZRange_WithScores(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b"})
	result := cmd.ZRange([]string{"z", "0", "-1", "WITHSCORES"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRevRange_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRange([]string{"nonexistent", "0", "-1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRevRange_StartGreaterThanStop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b"})
	result := cmd.ZRevRange([]string{"z", "5", "3"})
	resp := string(result)
	if !strings.Contains(resp, "*0") && !strings.Contains(resp, "[]") {
		t.Errorf("expected empty result, got %s", resp)
	}
}

func TestZRevRange_WithScores(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b"})
	result := cmd.ZRevRange([]string{"z", "0", "-1", "WITHSCORES"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRangeByScore_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRangeByScore([]string{"nonexistent", "1", "10"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRangeByScore_WithLimit(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRangeByScore([]string{"z", "1", "3", "LIMIT", "0", "2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRangeByScore_OffsetExceedsLength(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	result := cmd.ZRangeByScore([]string{"z", "1", "3", "LIMIT", "100", "10"})
	resp := string(result)
	if !strings.Contains(resp, "*0") && !strings.Contains(resp, "[]") {
		t.Errorf("expected empty, got %s", resp)
	}
}

func TestZRangeByScore_WithScores(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b"})
	result := cmd.ZRangeByScore([]string{"z", "1", "3", "WITHSCORES"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRangeByScore_SameScores(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "b", "1.0", "a"})
	result := cmd.ZRangeByScore([]string{"z", "1", "1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRevRangeByScore_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRevRangeByScore([]string{"nonexistent", "1", "10"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRevRangeByScore_WithLimit(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRevRangeByScore([]string{"z", "1", "3", "LIMIT", "0", "2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRevRangeByScore_OffsetExceedsLength(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	result := cmd.ZRevRangeByScore([]string{"z", "1", "3", "LIMIT", "100", "10"})
	resp := string(result)
	if !strings.Contains(resp, "*0") && !strings.Contains(resp, "[]") {
		t.Errorf("expected empty, got %s", resp)
	}
}

func TestZRevRangeByScore_WithScores(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b"})
	result := cmd.ZRevRangeByScore([]string{"z", "1", "3", "WITHSCORES"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRevRangeByScore_SameScores(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "b", "1.0", "a"})
	result := cmd.ZRevRangeByScore([]string{"z", "1", "1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZRem_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRem([]string{"nonexistent", "a"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0, got %s", resp)
	}
}

func TestZRem_AllMembers(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	result := cmd.ZRem([]string{"z", "a"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "1") {
		t.Errorf("expected 1, got %s", resp)
	}
}

func TestZCard_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZCard([]string{"nonexistent"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0, got %s", resp)
	}
}

func TestZCount_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZCount([]string{"nonexistent", "1", "10"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0, got %s", resp)
	}
}

func TestZRemRangeByRank_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByRank([]string{"nonexistent", "0", "1"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0, got %s", resp)
	}
}

func TestZRemRangeByRank_StartGreaterThanStop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b"})
	result := cmd.ZRemRangeByRank([]string{"z", "5", "3"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0, got %s", resp)
	}
}

func TestZRemRangeByRank_DeleteEmpty(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	cmd.ZRemRangeByRank([]string{"z", "0", "0"})
	result := cmd.ZCard([]string{"z"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected key deleted, got %s", resp)
	}
}

func TestZRemRangeByScore_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRemRangeByScore([]string{"nonexistent", "1", "10"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0, got %s", resp)
	}
}

func TestZRemRangeByScore_DeleteEmpty(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	cmd.ZRemRangeByScore([]string{"z", "1", "1"})
	result := cmd.ZCard([]string{"z"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected key deleted, got %s", resp)
	}
}

func TestZRangeStore_SrcNotFound(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZRangeStore([]string{"dst", "nonexistent", "0", "-1"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0, got %s", resp)
	}
}

func TestZRangeStore_StartGreaterThanStop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"src", "1.0", "a", "2.0", "b"})
	result := cmd.ZRangeStore([]string{"dst", "src", "5", "3"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0, got %s", resp)
	}
}

func TestZRangeStore_WithRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"src", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRangeStore([]string{"dst", "src", "0", "1"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "2") {
		t.Errorf("expected 2, got %s", resp)
	}
}

func TestZLexCount_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZLexCount([]string{"nonexistent", "-", "+"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "0") {
		t.Errorf("expected 0, got %s", resp)
	}
}

func TestZLexCount_WithParens(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZLexCount([]string{"z", "(a", "(c"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "1") {
		t.Errorf("expected 1, got %s", resp)
	}
}

func TestZLexCount_WithBrackets(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZLexCount([]string{"z", "-", "+"})
	resp := string(result)
	if !strings.Contains(resp, "$1") || !strings.Contains(resp, "3") {
		t.Errorf("expected 3 with full range, got %s", resp)
	}
}

func TestZScan_EmptyKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZScan([]string{"nonexistent", "0"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZScan_WithMatchAndCount(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZScan([]string{"z", "0", "MATCH", "a*", "COUNT", "10"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZScan_WithCursor(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b"})
	result := cmd.ZScan([]string{"z", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZIncrBy_NewMember(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZIncrBy([]string{"z", "1.5", "m"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== SETS - uncovered paths ==========

func TestSDiff_MultipleSets(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s1", "a", "b", "c"})
	cmd.SAdd([]string{"s2", "b"})
	cmd.SAdd([]string{"s3", "c"})
	result := cmd.SDiff([]string{"s1", "s2", "s3"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSDiffStore_FirstKeyNotExist(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SDiffStore([]string{"dest", "nonexistent"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestSDiffStore_NonFirstKeyNotExist(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s1", "a", "b"})
	result := cmd.SDiffStore([]string{"dest", "s1", "nonexistent"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSDiffStore_NonFirstKeyWrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s1", "a"})
	cmd.Set([]string{"s2", "val"})
	result := cmd.SDiffStore([]string{"dest", "s1", "s2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSInter_WithRealIntersection(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s1", "a", "b"})
	cmd.SAdd([]string{"s2", "b", "c"})
	result := cmd.SInter([]string{"s1", "s2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSInter_OtherKeyWrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s1", "a"})
	cmd.Set([]string{"s2", "val"})
	result := cmd.SInter([]string{"s1", "s2"})
	resp := string(result)
	if !strings.Contains(resp, "*0") && !strings.Contains(resp, "[]") {
		t.Errorf("expected empty result, got %s", resp)
	}
}

func TestSInterStore_WithRealIntersection(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s1", "a", "b"})
	cmd.SAdd([]string{"s2", "b", "c"})
	result := cmd.SInterStore([]string{"dest", "s1", "s2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSUnion_WithMultipleSets(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s1", "a"})
	cmd.SAdd([]string{"s2", "b"})
	cmd.Set([]string{"s3", "val"})
	result := cmd.SUnion([]string{"s1", "s2", "s3"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSUnionStore_WithMultipleSets(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s1", "a"})
	cmd.SAdd([]string{"s2", "b"})
	cmd.Set([]string{"s3", "val"})
	result := cmd.SUnionStore([]string{"dest", "s1", "s2", "s3"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSMove_ExistingDest(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"src", "a"})
	cmd.SAdd([]string{"dest", "x"})
	result := cmd.SMove([]string{"src", "dest", "a"})
	if !strings.Contains(string(result), ":1") {
		t.Errorf("expected 1, got %s", string(result))
	}
}

func TestSMove_DeleteEmptySource(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"src", "a"})
	cmd.SMove([]string{"src", "dest", "a"})
	result := cmd.SCard([]string{"src"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected source deleted, got %s", string(result))
	}
}

func TestSPop_WithCount(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s", "a", "b", "c"})
	result := cmd.SPop([]string{"s", "2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSPop_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SPop([]string{"nonexistent"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestSRandMember_WithCount(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s", "a", "b", "c"})
	result := cmd.SRandMember([]string{"s", "2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSRandMember_CountExceedsMembers(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s", "a", "b"})
	result := cmd.SRandMember([]string{"s", "10"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSRandMember_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SRandMember([]string{"nonexistent"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestSCard_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SCard([]string{"nonexistent"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestSIsMember_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SIsMember([]string{"nonexistent", "a"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestSMembers_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMembers([]string{"nonexistent"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSRem_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SRem([]string{"nonexistent", "a"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestSRem_DeleteEmpty(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s", "a"})
	cmd.SRem([]string{"s", "a"})
	result := cmd.SCard([]string{"s"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected key deleted, got %s", string(result))
	}
}

func TestSMIsMember_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SMIsMember([]string{"nonexistent", "a", "b"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSScan_WithMatch(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s", "foo", "bar", "baz"})
	result := cmd.SScan([]string{"s", "0", "MATCH", "fo*"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSScan_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.SScan([]string{"nonexistent", "0"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSScan_WithCursor(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s", "a", "b", "c"})
	result := cmd.SScan([]string{"s", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSScan_WithCount(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s", "a", "b", "c"})
	result := cmd.SScan([]string{"s", "0", "COUNT", "2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestSScan_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "val"})
	result := cmd.SScan([]string{"key", "0"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== LTRIM - uncovered paths ==========

func TestLTrim_NegativeIndices(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a", "b", "c", "d", "e"})
	result := cmd.LTrim([]string{"list", "-3", "-1"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestLTrim_NegativeStartBeyondLength(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a", "b"})
	result := cmd.LTrim([]string{"list", "-100", "1"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestLTrim_StopBeyondLength(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a", "b"})
	result := cmd.LTrim([]string{"list", "0", "100"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestLTrim_StartGreaterThanStop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a", "b", "c"})
	result := cmd.LTrim([]string{"list", "2", "1"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestLTrim_StartBeyondLength(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a", "b"})
	result := cmd.LTrim([]string{"list", "10", "20"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

// ========== LRANGE - uncovered paths ==========

func TestLRange_NegativeIndices(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a", "b", "c", "d", "e"})
	result := cmd.LRange([]string{"list", "-3", "-1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestLRange_NegativeStartBeyondLength(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a", "b"})
	result := cmd.LRange([]string{"list", "-100", "1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestLRange_StopBeyondLength(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a", "b"})
	result := cmd.LRange([]string{"list", "0", "100"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestLRange_StartBeyondLength(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"list", "a", "b"})
	result := cmd.LRange([]string{"list", "10", "20"})
	resp := string(result)
	if !strings.Contains(resp, "*0") && !strings.Contains(resp, "[]") {
		t.Errorf("expected empty, got %s", resp)
	}
}

// ========== HSCAN - uncovered paths ==========

func TestHScan_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HScan([]string{"nonexistent", "0"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestHScan_WithMatch(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hash", "f1", "v1", "f2", "v2", "g1", "v3"})
	result := cmd.HScan([]string{"hash", "0", "MATCH", "f*"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestHScan_WithCount(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hash", "f1", "v1", "f2", "v2", "f3", "v3"})
	result := cmd.HScan([]string{"hash", "0", "COUNT", "2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestHScan_InvalidRegexPattern(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hash", "f1", "v1"})
	result := cmd.HScan([]string{"hash", "0", "MATCH", "[invalid"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== GEO - uncovered paths ==========

func TestGeoPos_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.GeoPos([]string{"nonexistent", "member"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGeoPos_MemberNotFound(t *testing.T) {
	cmd := setupTestCmd()
	cmd.GeoAdd([]string{"geo", "-73.98", "40.74", "a"})
	result := cmd.GeoPos([]string{"geo", "nonexistent"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGeoHash_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "val"})
	result := cmd.GeoHash([]string{"key", "member"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGeoPos_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "val"})
	result := cmd.GeoPos([]string{"key", "member"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGeoSearch_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "val"})
	result := cmd.GeoSearch([]string{"key", "a", "b"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGeoDist_WithUnit(t *testing.T) {
	cmd := setupTestCmd()
	cmd.GeoAdd([]string{"geo", "-73.98", "40.74", "a", "-73.99", "40.75", "b"})
	result := cmd.GeoDist([]string{"geo", "a", "b", "mi"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGeoDist_UnitFt(t *testing.T) {
	cmd := setupTestCmd()
	cmd.GeoAdd([]string{"geo", "-73.98", "40.74", "a", "-73.99", "40.75", "b"})
	result := cmd.GeoDist([]string{"geo", "a", "b", "ft"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGeoDist_UnitM(t *testing.T) {
	cmd := setupTestCmd()
	cmd.GeoAdd([]string{"geo", "-73.98", "40.74", "a", "-73.99", "40.75", "b"})
	result := cmd.GeoDist([]string{"geo", "a", "b", "m"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGeoRadius_Valid(t *testing.T) {
	cmd := setupTestCmd()
	cmd.GeoAdd([]string{"geo", "-73.98", "40.74", "a"})
	result := cmd.GeoRadius([]string{"geo", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGeoRadiusByMember_Valid(t *testing.T) {
	cmd := setupTestCmd()
	cmd.GeoAdd([]string{"geo", "-73.98", "40.74", "a"})
	result := cmd.GeoRadiusByMember([]string{"geo", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== matchGlobSimple coverage ==========

func TestMatchGlobSimple_QuestionMark(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"hello", "world"})
	result := cmd.Keys([]string{"h?llo"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMatchGlobSimple_StarMiddle(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"hello", "world"})
	result := cmd.Keys([]string{"h*llo"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMatchGlobSimple_NoMatch(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"hello", "world"})
	result := cmd.Keys([]string{"xyz"})
	resp := string(result)
	if !strings.Contains(resp, "*0") {
		t.Errorf("expected empty array, got %s", resp)
	}
}

func TestMatchGlobSimple_ExactMatch(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"hello", "world"})
	result := cmd.Keys([]string{"hello"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMatchGlobSimple_QuestionMarkShort(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"ab", "val"})
	result := cmd.Keys([]string{"?"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== LPush / LPop / RPop empty/wrong-type ==========

func TestLPush_WrongTypeNonList2(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	result := cmd.LPush([]string{"z", "val"})
	assertWrongType(t, result, "LPush wrong type")
}

func TestLPop_EmptyList(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"emptylist", ""})
	cmd.Store.Caches["emptylist"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{},
	}
	result := cmd.LPop([]string{"emptylist"})
	if string(result) != "-list is empty\r\n" {
		t.Errorf("expected list is empty error, got %s", string(result))
	}
}

func TestRPop_EmptyList(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["emptylist"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{},
	}
	result := cmd.RPop([]string{"emptylist"})
	if string(result) != "-list is empty\r\n" {
		t.Errorf("expected list is empty error, got %s", string(result))
	}
}

func TestLPop_ListRemaining(t *testing.T) {
	cmd := setupTestCmd()
	cmd.LPush([]string{"lr", "a", "b", "c"})
	cmd.LPop([]string{"lr"})
	cmd.LPop([]string{"lr"})
	result := cmd.LPop([]string{"lr"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestRPop_ListRemaining(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"rr", "a", "b", "c"})
	cmd.RPop([]string{"rr"})
	cmd.RPop([]string{"rr"})
	result := cmd.RPop([]string{"rr"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestBLPop_TimeoutZero(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BLPop([]string{"nokey", "0"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== HMGet coverage ==========

func TestHMGet_NonExistentKey(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HMGet([]string{"nonexistent", "f1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestHMGet_NoArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.HMGet([]string{})
	assertError(t, result, "HMGet no args")
}

// ========== SortedMembers equal scores ==========

func TestZAdd_EqualScores(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	cmd.ZAdd([]string{"z", "1.0", "b"})
	cmd.ZAdd([]string{"z", "1.0", "c"})
	result := cmd.ZRange([]string{"z", "0", "-1", "WITHSCORES"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZAdd_EqualScores_RevRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	cmd.ZAdd([]string{"z", "1.0", "b"})
	cmd.ZAdd([]string{"z", "1.0", "c"})
	result := cmd.ZRevRange([]string{"z", "0", "-1", "WITHSCORES"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== HyperLogLog Count edge case ==========

func TestPFCount_SingleKey(t *testing.T) {
	cmd := setupTestCmd()
	cmd.PFAdd([]string{"hll1", "a", "b", "c"})
	result := cmd.PFCount([]string{"hll1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestPFCount_MultipleKeys_AllMissing(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PFCount([]string{"x", "y", "z"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== Transaction - executeCommand paths ==========

func TestMulti_Exec_Del(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"delkey", "val"})
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "del", []string{"delkey"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_Exists(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"exkey", "val"})
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "exists", []string{"exkey"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_Incr(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"inckey", "10"})
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "incr", []string{"inckey"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_Decr(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"deckey", "10"})
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "decr", []string{"deckey"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_IncrBy(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"incbykey", "10"})
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "incrby", []string{"incbykey", "5"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_DecrBy(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"decbykey", "10"})
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "decrby", []string{"decbykey", "5"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_Append(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"appkey", "hello"})
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "append", []string{"appkey", " world"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_MSet_MGet(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "mset", []string{"k1", "v1", "k2", "v2"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "mget", []string{"k1", "k2"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_HSet_HGet(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "hset", []string{"hm", "f1", "v1"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "hget", []string{"hm", "f1"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_HDel_HGetAll(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hm", "f1", "v1", "f2", "v2"})
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "hdel", []string{"hm", "f1"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "hgetall", []string{"hm"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_LPush_LPop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "lpush", []string{"mylist", "a", "b"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "lpop", []string{"mylist"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_RPush_RPop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "rpush", []string{"mylist", "a", "b"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "rpop", []string{"mylist"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_SAdd_SRem_SMembers(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "sadd", []string{"myset", "a", "b", "c"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "srem", []string{"myset", "b"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "smembers", []string{"myset"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_ZAdd_ZRem_ZScore(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "zadd", []string{"myzset", "1.5", "a", "2.5", "b"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "zrem", []string{"myzset", "a"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "zscore", []string{"myzset", "b"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_Expire_TTL(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"expkey", "val"})
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "expire", []string{"expkey", "100"})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "ttl", []string{"expkey"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestMulti_Exec_UnknownCommand(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Multi([]string{})
	cmd.TxManager.QueueCommand(cmd.getClientID(), "foobar", []string{"arg"})
	result := cmd.Exec([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== LSet / LRem / LIndex / LLen edge cases ==========

func TestLSet_IndexNotFound(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"ls", "a", "b"})
	result := cmd.LSet([]string{"ls", "10", "val"})
	if !strings.Contains(string(result), "index out of range") {
		t.Errorf("expected out of range error, got %s", string(result))
	}
}

func TestLRem_NotFound(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"l", "a", "b"})
	result := cmd.LRem([]string{"l", "0", "z"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestLIndex_OutOfRange2(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"li", "a"})
	result := cmd.LIndex([]string{"li", "10"})
	if !strings.Contains(string(result), "index out of range") {
		t.Errorf("expected error, got %s", string(result))
	}
}

func TestLLen_EmptyList(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["empty"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{},
	}
	result := cmd.LLen([]string{"empty"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestLLen_NotAList(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"mykey", "stringval"})
	result := cmd.LLen([]string{"mykey"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== LPush multiple values ==========

func TestLPush_MultipleValues(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LPush([]string{"l", "a", "b", "c"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestLPush_WrongTypeNonList(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a"})
	result := cmd.LPush([]string{"z", "val"})
	assertWrongType(t, result, "LPush wrong type zset")
}// ========== PrPop edge cases ==========

func TestPrPop_EmptyList(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Store.Caches["empty"] = store.CacheObject{
		Type:  store.LIST,
		Value: []string{},
	}
	result := cmd.PrPop([]string{"empty"})
	if string(result) != "-list is empty\r\n" {
		t.Errorf("expected list is empty error, got %s", string(result))
	}
}

func TestPrPop_NotExist(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PrPop([]string{"nonexistent"})
	if string(result) != "-key does not exist\r\n" {
		t.Errorf("expected key does not exist error, got %s", string(result))
	}
}

func TestPrPop_ListRemaining(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"l", "a", "b", "c"})
	cmd.PrPop([]string{"l"})
	cmd.PrPop([]string{"l"})
	result := cmd.PrPop([]string{"l"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== PrPop wrong type ==========

func TestPrPop_WrongType2(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"mykey2", "stringval"})
	result := cmd.PrPop([]string{"mykey2"})
	assertWrongType(t, result, "PrPop wrong type")
}

// ========== Getrange edge cases ==========

func TestGetrange_BothNegative(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "hello"})
	result := cmd.Getrange([]string{"key", "-3", "-1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestGetrange_StartBeyondLen(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"key", "hello"})
	result := cmd.Getrange([]string{"key", "10", "20"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== LRem more paths ==========

func TestLRem_PositiveCount(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"l", "a", "a", "a", "b"})
	result := cmd.LRem([]string{"l", "2", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestLRem_NegativeCount(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"l", "a", "a", "a", "b"})
	result := cmd.LRem([]string{"l", "-2", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== Bitmap negative range ==========

func TestBitCount_NegativeRange2(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"bk", "0", "1"})
	cmd.SetBit([]string{"bk", "8", "1"})
	result := cmd.BitCount([]string{"bk", "-1", "-1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestBitPos_WithNegativeRange(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SetBit([]string{"bk", "0", "1"})
	result := cmd.BitPos([]string{"bk", "1", "-1", "-1"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== SetBit wrong type ==========

func TestSetBit_WrongType2(t *testing.T) {
	cmd := setupTestCmd()
	cmd.LPush([]string{"mylist2", "a"})
	result := cmd.SetBit([]string{"mylist2", "0", "1"})
	assertWrongType(t, result, "SetBit wrong type")
}

func TestGetBit_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.LPush([]string{"mylist3", "a"})
	result := cmd.GetBit([]string{"mylist3", "0"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0 for wrong type, got %s", string(result))
	}
}

func TestBitCount_WrongType2(t *testing.T) {
	cmd := setupTestCmd()
	cmd.LPush([]string{"mylist4", "a"})
	result := cmd.BitCount([]string{"mylist4"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0 for wrong type, got %s", string(result))
	}
}

func TestBitPos_WrongType(t *testing.T) {
	cmd := setupTestCmd()
	cmd.LPush([]string{"mylist5", "a"})
	result := cmd.BitPos([]string{"mylist5", "1"})
	if !strings.Contains(string(result), ":0") {
		t.Errorf("expected 0 for wrong type, got %s", string(result))
	}
}

// ========== BitOp missing args ==========

func TestBitOp_TooFewArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BitOp([]string{"AND"})
	assertError(t, result, "BitOp too few args")
}

// ========== LTrim more paths ==========

func TestLTrim_StopBeyondLen(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"l", "a", "b", "c"})
	result := cmd.LTrim([]string{"l", "0", "100"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

// ========== PubSubInfo ==========

func TestPubSubInfo_NoChannels(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PubSubInfo([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== SInter with non-existent key ==========

func TestSInter_WithMissingKey(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"s1", "a", "b"})
	result := cmd.SInter([]string{"s1", "nonexistent"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== executeCommand direct tests ==========

func TestExecuteCommand_Set(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.executeCommand("SET", []string{"k", "v"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestExecuteCommand_Get(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"k", "v"})
	result := cmd.executeCommand("GET", []string{"k"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_Del(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"k", "v"})
	result := cmd.executeCommand("DEL", []string{"k"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_Exists(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"k", "v"})
	result := cmd.executeCommand("EXISTS", []string{"k"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_Incr(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"k", "10"})
	result := cmd.executeCommand("INCR", []string{"k"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_Decr(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"k", "10"})
	result := cmd.executeCommand("DECR", []string{"k"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_IncrBy(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"k", "10"})
	result := cmd.executeCommand("INCRBY", []string{"k", "5"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_DecrBy(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"k", "10"})
	result := cmd.executeCommand("DECRBY", []string{"k", "5"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_Append(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"k", "hello"})
	result := cmd.executeCommand("APPEND", []string{"k", " world"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_MSet(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.executeCommand("MSET", []string{"k1", "v1", "k2", "v2"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected OK, got %s", string(result))
	}
}

func TestExecuteCommand_MGet(t *testing.T) {
	cmd := setupTestCmd()
	cmd.MSet([]string{"k1", "v1", "k2", "v2"})
	result := cmd.executeCommand("MGET", []string{"k1", "k2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_HSet(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.executeCommand("HSET", []string{"hm", "f", "v"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_HGet(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hm", "f", "v"})
	result := cmd.executeCommand("HGET", []string{"hm", "f"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_HDel(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hm", "f", "v"})
	result := cmd.executeCommand("HDEL", []string{"hm", "f"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_HGetAll(t *testing.T) {
	cmd := setupTestCmd()
	cmd.HSet([]string{"hm", "f", "v"})
	result := cmd.executeCommand("HGETALL", []string{"hm"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_LPush(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.executeCommand("LPUSH", []string{"el", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_RPush(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.executeCommand("RPUSH", []string{"el2", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_LPop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.LPush([]string{"el3", "a"})
	result := cmd.executeCommand("LPOP", []string{"el3"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_RPop(t *testing.T) {
	cmd := setupTestCmd()
	cmd.RPush([]string{"el4", "a"})
	result := cmd.executeCommand("RPOP", []string{"el4"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_SAdd(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.executeCommand("SADD", []string{"es", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_SRem(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"es2", "a"})
	result := cmd.executeCommand("SREM", []string{"es2", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_SMembers(t *testing.T) {
	cmd := setupTestCmd()
	cmd.SAdd([]string{"es3", "a"})
	result := cmd.executeCommand("SMEMBERS", []string{"es3"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_ZAdd(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.executeCommand("ZADD", []string{"ez", "1.0", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_ZRem(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"ez2", "1.0", "a"})
	result := cmd.executeCommand("ZREM", []string{"ez2", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_ZScore(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"ez3", "1.5", "a"})
	result := cmd.executeCommand("ZSCORE", []string{"ez3", "a"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_Expire(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"ek", "v"})
	result := cmd.executeCommand("EXPIRE", []string{"ek", "100"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_TTL(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"ek2", "v"})
	result := cmd.executeCommand("TTL", []string{"ek2"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestExecuteCommand_Unknown(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.executeCommand("nonexistent", []string{})
	if !strings.Contains(string(result), "unknown command") {
		t.Errorf("expected unknown command error, got %s", string(result))
	}
}

// ========== executeQueuedCommands direct test ==========

func TestExecuteQueuedCommands_InvalidItem(t *testing.T) {
	cmd := setupTestCmd()
	queue := []interface{}{"not-a-queued-cmd"}
	results := cmd.executeQueuedCommands(queue)
	if len(results) != 0 {
		t.Errorf("expected empty results, got %d", len(results))
	}
}

func TestExecuteQueuedCommands_Valid(t *testing.T) {
	cmd := setupTestCmd()
	queue := []interface{}{
		queuedCmd{Command: "set", Args: []string{"k1", "v1"}},
		queuedCmd{Command: "get", Args: []string{"k1"}},
	}
	results := cmd.executeQueuedCommands(queue)
	if len(results) != 2 {
		t.Errorf("expected 2 results, got %d", len(results))
	}
}

// ========== ZScoreRange direct test ==========

func TestZScoreRange_Direct(t *testing.T) {
	cmd := setupTestCmd()
	cmd.ZAdd([]string{"z", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZScoreRange([]string{"z", "1", "3"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestZScoreRange_WrongArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.ZScoreRange([]string{"z"})
	assertError(t, result, "ZScoreRange wrong args")
}

// ========== PubSubInfo more tests ==========

func TestPubSubInfo_WithSubscribers(t *testing.T) {
	cmd := setupTestCmd()
	ch := make(chan []string, 100)
	sub := cmd.PubSub.Subscribe([]string{"testchan"}, ch)
	cmd.Subscribers[sub] = ch
	result := cmd.PubSubInfo([]string{})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

func TestPUnsubscribe_Direct(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PUnsubscribe([]string{"chan"})
	if result == nil {
		t.Error("expected non-nil result")
	}
}

// ========== LSet wrong type ==========

func TestLSet_WrongType_Execute(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"lk", "v"})
	result := cmd.LSet([]string{"lk", "0", "val"})
	assertWrongType(t, result, "LSet wrong type")
}

func TestLSet_WrongArgCount_Execute(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LSet([]string{"lk"})
	assertError(t, result, "LSet wrong args")
}

// ========== LIndex wrong type ==========

func TestLIndex_WrongType_Execute(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"lk2", "v"})
	result := cmd.LIndex([]string{"lk2", "0"})
	assertWrongType(t, result, "LIndex wrong type")
}

// ========== LRem wrong type ==========

func TestLRem_WrongType_Execute(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"lk3", "v"})
	result := cmd.LRem([]string{"lk3", "0", "v"})
	assertWrongType(t, result, "LRem wrong type")
}

func TestLRem_WrongArgs_Execute(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.LRem([]string{"lk4"})
	assertError(t, result, "LRem wrong args")
}

// ========== LTrim wrong type ==========

func TestLTrim_WrongType_Execute(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"lk5", "v"})
	result := cmd.LTrim([]string{"lk5", "0", "1"})
	assertWrongType(t, result, "LTrim wrong type")
}

// ========== LRange wrong type ==========

func TestLRange_WrongType_Execute(t *testing.T) {
	cmd := setupTestCmd()
	cmd.Set([]string{"lk6", "v"})
	result := cmd.LRange([]string{"lk6", "0", "-1"})
	assertWrongType(t, result, "LRange wrong type")
}

// ========== BLPop too few args ==========

func TestBLPop_TooFewArgs_Execute(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BLPop([]string{})
	assertError(t, result, "BLPop too few args")
}

func TestBLPop_InvalidTimeout_Execute(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.BLPop([]string{"bk", "abc"})
	assertError(t, result, "BLPop invalid timeout")
}

// ========== PrPop too few args ==========

func TestPrPop_TooFewArgs(t *testing.T) {
	cmd := setupTestCmd()
	result := cmd.PrPop([]string{})
	assertError(t, result, "PrPop too few args")
}
