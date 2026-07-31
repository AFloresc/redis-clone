package command

import (
	"strings"
	"testing"
)

func TestHSetHGet(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.HSet([]string{"hash1", "field1", "value1"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
	result = cmd.HGet([]string{"hash1", "field1"})
	if !strings.Contains(string(result), "value1") {
		t.Errorf("expected value1, got %s", string(result))
	}
}

func TestHGetNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.HGet([]string{"hash1", "field1"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestHGetAll(t *testing.T) {
	cmd := setupTestCommand()
	cmd.HSet([]string{"hash1", "f1", "v1"})
	cmd.HSet([]string{"hash1", "f2", "v2"})
	result := cmd.HGetAll([]string{"hash1"})
	if !strings.Contains(string(result), "f1") || !strings.Contains(string(result), "v1") {
		t.Errorf("expected f1/v1, got %s", string(result))
	}
}

func TestHGetAllNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.HGetAll([]string{"hash1"})
	if string(result) != "*0\r\n" {
		t.Errorf("expected *0, got %s", string(result))
	}
}

func TestHLen(t *testing.T) {
	cmd := setupTestCommand()
	cmd.HSet([]string{"hash1", "f1", "v1"})
	cmd.HSet([]string{"hash1", "f2", "v2"})
	result := cmd.HLen([]string{"hash1"})
	if string(result) != ":2\r\n" {
		t.Errorf("expected :2, got %s", string(result))
	}
}

func TestHLenNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.HLen([]string{"hash1"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestHDel(t *testing.T) {
	cmd := setupTestCommand()
	cmd.HSet([]string{"hash1", "f1", "v1"})
	cmd.HSet([]string{"hash1", "f2", "v2"})
	result := cmd.HDel([]string{"hash1", "f1"})
	if !strings.Contains(string(result), "1") {
		t.Errorf("expected 1, got %s", string(result))
	}
}

func TestHDelNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.HDel([]string{"hash1", "f1"})
	if !strings.Contains(string(result), "0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestHMSetHMGet(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.HMSet([]string{"hash1", "f1", "v1", "f2", "v2"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
	result = cmd.HMGet([]string{"hash1", "f1", "f2"})
	if !strings.Contains(string(result), "v1") || !strings.Contains(string(result), "v2") {
		t.Errorf("expected v1/v2, got %s", string(result))
	}
}

func TestHKeys(t *testing.T) {
	cmd := setupTestCommand()
	cmd.HSet([]string{"hash1", "f1", "v1"})
	cmd.HSet([]string{"hash1", "f2", "v2"})
	result := cmd.HKeys([]string{"hash1"})
	if !strings.Contains(string(result), "f1") || !strings.Contains(string(result), "f2") {
		t.Errorf("expected f1/f2, got %s", string(result))
	}
}

func TestHExists(t *testing.T) {
	cmd := setupTestCommand()
	cmd.HSet([]string{"hash1", "f1", "v1"})
	result := cmd.HExists([]string{"hash1", "f1"})
	if !strings.Contains(string(result), "1") {
		t.Errorf("expected 1, got %s", string(result))
	}
	result = cmd.HExists([]string{"hash1", "f2"})
	if !strings.Contains(string(result), "0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestHIncrBy(t *testing.T) {
	cmd := setupTestCommand()
	cmd.HSet([]string{"hash1", "counter", "10"})
	result := cmd.HIncrBy([]string{"hash1", "counter", "5"})
	if !strings.Contains(string(result), "15") {
		t.Errorf("expected 15, got %s", string(result))
	}
}

func TestHIncrByNewField(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.HIncrBy([]string{"hash1", "counter", "5"})
	if !strings.Contains(string(result), "5") {
		t.Errorf("expected 5, got %s", string(result))
	}
}

func TestHIncrByFloat(t *testing.T) {
	cmd := setupTestCommand()
	cmd.HSet([]string{"hash1", "price", "1.5"})
	result := cmd.HIncrByFloat([]string{"hash1", "price", "0.5"})
	if !strings.Contains(string(result), "2") {
		t.Errorf("expected ~2.0, got %s", string(result))
	}
}

func TestHVals(t *testing.T) {
	cmd := setupTestCommand()
	cmd.HSet([]string{"hash1", "f1", "v1"})
	cmd.HSet([]string{"hash1", "f2", "v2"})
	result := cmd.HVals([]string{"hash1"})
	if !strings.Contains(string(result), "v1") || !strings.Contains(string(result), "v2") {
		t.Errorf("expected v1/v2, got %s", string(result))
	}
}

func TestHScan(t *testing.T) {
	cmd := setupTestCommand()
	cmd.HSet([]string{"hash1", "f1", "v1"})
	cmd.HSet([]string{"hash1", "f2", "v2"})
	result := cmd.HScan([]string{"hash1", "0"})
	if !strings.Contains(string(result), "f1") || !strings.Contains(string(result), "v1") {
		t.Errorf("expected f1/v1, got %s", string(result))
	}
}

func TestLPushRPush(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	cmd.LPush([]string{"list1", "c"})
	result := cmd.LLen([]string{"list1"})
	if string(result) != ":3\r\n" {
		t.Errorf("expected :3, got %s", string(result))
	}
}

func TestLPopRPop(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	result := cmd.LPop([]string{"list1"})
	if !strings.Contains(string(result), "a") {
		t.Errorf("expected a, got %s", string(result))
	}
	result = cmd.RPop([]string{"list1"})
	if !strings.Contains(string(result), "b") {
		t.Errorf("expected b, got %s", string(result))
	}
}

func TestLRange(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	cmd.RPush([]string{"list1", "c"})
	result := cmd.LRange([]string{"list1", "0", "1"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestLRangeNegative(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	cmd.RPush([]string{"list1", "c"})
	result := cmd.LRange([]string{"list1", "-2", "-1"})
	if !strings.Contains(string(result), "b") || !strings.Contains(string(result), "c") {
		t.Errorf("expected b/c, got %s", string(result))
	}
}

func TestLIndex(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	result := cmd.LIndex([]string{"list1", "0"})
	if !strings.Contains(string(result), "a") {
		t.Errorf("expected a, got %s", string(result))
	}
}

func TestLIndexNegative(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	result := cmd.LIndex([]string{"list1", "-1"})
	if !strings.Contains(string(result), "b") {
		t.Errorf("expected b, got %s", string(result))
	}
}

func TestLIndexOutOfRange(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	result := cmd.LIndex([]string{"list1", "10"})
	if !strings.HasPrefix(string(result), "-") {
		t.Errorf("expected error, got %s", string(result))
	}
}

func TestLSet(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	result := cmd.LSet([]string{"list1", "1", "x"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
	result = cmd.LIndex([]string{"list1", "1"})
	if !strings.Contains(string(result), "x") {
		t.Errorf("expected x, got %s", string(result))
	}
}

func TestLTrim(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	cmd.RPush([]string{"list1", "c"})
	result := cmd.LTrim([]string{"list1", "0", "1"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
	result = cmd.LLen([]string{"list1"})
	if string(result) != ":2\r\n" {
		t.Errorf("expected :2, got %s", string(result))
	}
}

func TestLRem(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	result := cmd.LRem([]string{"list1", "1", "a"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestLRemNegativeCount(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "b"})
	result := cmd.LRem([]string{"list1", "-1", "a"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestLRemZeroCount(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	cmd.RPush([]string{"list1", "a"})
	result := cmd.LRem([]string{"list1", "0", "a"})
	if string(result) != ":2\r\n" {
		t.Errorf("expected :2, got %s", string(result))
	}
}

func TestPrPop(t *testing.T) {
	cmd := setupTestCommand()
	cmd.RPush([]string{"list1", "a"})
	result := cmd.PrPop([]string{"list1"})
	if !strings.Contains(string(result), "a") {
		t.Errorf("expected a, got %s", string(result))
	}
}

func TestSAdd(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SAdd([]string{"set1", "a", "b", "c"})
	if !strings.Contains(string(result), "3") {
		t.Errorf("expected 3, got %s", string(result))
	}
}

func TestSMembers(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SMembers([]string{"set1"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestSIsMember(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SIsMember([]string{"set1", "a"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
	result = cmd.SIsMember([]string{"set1", "c"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestSRem(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b", "c"})
	result := cmd.SRem([]string{"set1", "a"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestSPop(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SPop([]string{"set1"})
	if !strings.Contains(string(result), "a") && !strings.Contains(string(result), "b") {
		t.Errorf("expected a or b, got %s", string(result))
	}
}

func TestSRandMember(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SRandMember([]string{"set1"})
	if !strings.Contains(string(result), "a") && !strings.Contains(string(result), "b") {
		t.Errorf("expected a or b, got %s", string(result))
	}
}

func TestSRandMemberCount(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b", "c"})
	result := cmd.SRandMember([]string{"set1", "2"})
	if !strings.Contains(string(result), "*2") {
		t.Errorf("expected array of 2, got %s", string(result))
	}
}

func TestSCard(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SCard([]string{"set1"})
	if string(result) != ":2\r\n" {
		t.Errorf("expected :2, got %s", string(result))
	}
}

func TestSDiff(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	cmd.SAdd([]string{"set2", "b", "c"})
	result := cmd.SDiff([]string{"set1", "set2"})
	if !strings.Contains(string(result), "a") {
		t.Errorf("expected a, got %s", string(result))
	}
}

func TestSDiffStore(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	cmd.SAdd([]string{"set2", "b", "c"})
	result := cmd.SDiffStore([]string{"dest", "set1", "set2"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestSInter(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	cmd.SAdd([]string{"set2", "b", "c"})
	result := cmd.SInter([]string{"set1", "set2"})
	if !strings.Contains(string(result), "b") {
		t.Errorf("expected b, got %s", string(result))
	}
}

func TestSInterStore(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	cmd.SAdd([]string{"set2", "b", "c"})
	result := cmd.SInterStore([]string{"dest", "set1", "set2"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestSUnion(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	cmd.SAdd([]string{"set2", "b", "c"})
	result := cmd.SUnion([]string{"set1", "set2"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") || !strings.Contains(string(result), "c") {
		t.Errorf("expected a/b/c, got %s", string(result))
	}
}

func TestSUnionStore(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	cmd.SAdd([]string{"set2", "b", "c"})
	result := cmd.SUnionStore([]string{"dest", "set1", "set2"})
	if string(result) != ":3\r\n" {
		t.Errorf("expected :3, got %s", string(result))
	}
}

func TestSMove(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	cmd.SAdd([]string{"set2", "c"})
	result := cmd.SMove([]string{"set1", "set2", "a"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestSMoveNonExistentMember(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a"})
	result := cmd.SMove([]string{"set1", "set2", "x"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestSMIsMember(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SMIsMember([]string{"set1", "a", "b", "c"})
	if !strings.Contains(string(result), ":1") || !strings.Contains(string(result), ":0") {
		t.Errorf("expected 1 and 0, got %s", string(result))
	}
}

func TestSScan(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SScan([]string{"set1", "0"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestZAdd(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b"})
	if !strings.Contains(string(result), "2") {
		t.Errorf("expected 2, got %s", string(result))
	}
}

func TestZScore(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.5", "a"})
	result := cmd.ZScore([]string{"zset1", "a"})
	if !strings.Contains(string(result), "1.5") {
		t.Errorf("expected 1.5, got %s", string(result))
	}
}

func TestZScoreNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZScore([]string{"zset1", "a"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestZRank(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "3.0", "c", "1.0", "a", "2.0", "b"})
	result := cmd.ZRank([]string{"zset1", "a"})
	if !strings.Contains(string(result), "0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestZRevRank(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRevRank([]string{"zset1", "c"})
	if !strings.Contains(string(result), "0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestZRange(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRange([]string{"zset1", "0", "1"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestZRangeWithScores(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b"})
	result := cmd.ZRange([]string{"zset1", "0", "1", "WITHSCORES"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestZRevRange(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRevRange([]string{"zset1", "0", "1"})
	if !strings.Contains(string(result), "c") || !strings.Contains(string(result), "b") {
		t.Errorf("expected c/b, got %s", string(result))
	}
}

func TestZRangeByScore(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRangeByScore([]string{"zset1", "1", "2"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestZRangeByScoreWithLimit(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRangeByScore([]string{"zset1", "1", "3", "LIMIT", "1", "1"})
	if !strings.Contains(string(result), "b") {
		t.Errorf("expected b, got %s", string(result))
	}
}

func TestZRevRangeByScore(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRevRangeByScore([]string{"zset1", "1", "3"})
	if !strings.Contains(string(result), "c") || !strings.Contains(string(result), "b") {
		t.Errorf("expected c/b, got %s", string(result))
	}
}

func TestZRem(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b"})
	result := cmd.ZRem([]string{"zset1", "a"})
	if !strings.Contains(string(result), "1") {
		t.Errorf("expected 1, got %s", string(result))
	}
}

func TestZCard(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b"})
	result := cmd.ZCard([]string{"zset1"})
	if !strings.Contains(string(result), "2") {
		t.Errorf("expected 2, got %s", string(result))
	}
}

func TestZCount(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZCount([]string{"zset1", "1", "2"})
	if !strings.Contains(string(result), "2") {
		t.Errorf("expected 2, got %s", string(result))
	}
}

func TestZIncrBy(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a"})
	result := cmd.ZIncrBy([]string{"zset1", "0.5", "a"})
	if !strings.Contains(string(result), "1.5") {
		t.Errorf("expected 1.5, got %s", string(result))
	}
}

func TestZIncrByNewMember(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZIncrBy([]string{"zset1", "2.0", "a"})
	if !strings.Contains(string(result), "2") {
		t.Errorf("expected 2, got %s", string(result))
	}
}

func TestZRemRangeByRank(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRemRangeByRank([]string{"zset1", "0", "1"})
	if !strings.Contains(string(result), "2") {
		t.Errorf("expected 2, got %s", string(result))
	}
}

func TestZRemRangeByScore(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRemRangeByScore([]string{"zset1", "1", "2"})
	if !strings.Contains(string(result), "2") {
		t.Errorf("expected 2, got %s", string(result))
	}
}

func TestZRangeStore(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"src", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZRangeStore([]string{"dst", "src", "0", "1"})
	if !strings.Contains(string(result), "2") {
		t.Errorf("expected 2, got %s", string(result))
	}
}

func TestZLexCount(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a"})
	cmd.ZAdd([]string{"zset1", "2.0", "b"})
	cmd.ZAdd([]string{"zset1", "3.0", "c"})
	result := cmd.ZLexCount([]string{"zset1", "-", "+"})
	if !strings.Contains(string(result), "3") {
		t.Errorf("expected 3, got %s", string(result))
	}
}

func TestZScan(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b"})
	result := cmd.ZScan([]string{"zset1", "0"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestGeoAdd(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GeoAdd([]string{"geo1", "-73.9857", "40.7484", "Times Square"})
	if !strings.Contains(string(result), "1") {
		t.Errorf("expected 1, got %s", string(result))
	}
}

func TestGeoPos(t *testing.T) {
	cmd := setupTestCommand()
	cmd.GeoAdd([]string{"geo1", "-73.9857", "40.7484", "Times Square"})
	result := cmd.GeoPos([]string{"geo1", "Times Square"})
	if !strings.Contains(string(result), "Times Square") && !strings.Contains(string(result), "*1") {
		t.Errorf("expected pos result, got %s", string(result))
	}
}

func TestGeoPosNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GeoPos([]string{"geo1", "nonexistent"})
	if !strings.Contains(string(result), "*1") {
		t.Errorf("expected array with nil, got %s", string(result))
	}
}

func TestGeoDist(t *testing.T) {
	cmd := setupTestCommand()
	cmd.GeoAdd([]string{"geo1", "-73.9857", "40.7484", "A"})
	cmd.GeoAdd([]string{"geo1", "-73.9712", "40.7831", "B"})
	result := cmd.GeoDist([]string{"geo1", "A", "B", "km"})
	if !strings.Contains(string(result), ".") {
		t.Errorf("expected distance, got %s", string(result))
	}
}

func TestGeoHash(t *testing.T) {
	cmd := setupTestCommand()
	cmd.GeoAdd([]string{"geo1", "-73.9857", "40.7484", "Times Square"})
	result := cmd.GeoHash([]string{"geo1", "Times Square"})
	if !strings.Contains(string(result), "*1") {
		t.Errorf("expected hash, got %s", string(result))
	}
}

func TestGeoSearch(t *testing.T) {
	cmd := setupTestCommand()
	cmd.GeoAdd([]string{"geo1", "-73.9857", "40.7484", "A"})
	cmd.GeoAdd([]string{"geo1", "-73.9712", "40.7831", "B"})
	result := cmd.GeoSearch([]string{"geo1", "A", "B"})
	if !strings.Contains(string(result), "B") {
		t.Errorf("expected B, got %s", string(result))
	}
}

func TestPFAdd(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PFAdd([]string{"hll1", "a", "b", "c"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestPFCount(t *testing.T) {
	cmd := setupTestCommand()
	cmd.PFAdd([]string{"hll1", "a", "b", "c"})
	result := cmd.PFCount([]string{"hll1"})
	if !strings.Contains(string(result), "3") {
		t.Errorf("expected ~3, got %s", string(result))
	}
}

func TestPFCountMultiple(t *testing.T) {
	cmd := setupTestCommand()
	cmd.PFAdd([]string{"hll1", "a", "b"})
	cmd.PFAdd([]string{"hll2", "c", "d"})
	result := cmd.PFCount([]string{"hll1", "hll2"})
	if !strings.Contains(string(result), "4") {
		t.Errorf("expected ~4, got %s", string(result))
	}
}

func TestPFMerge(t *testing.T) {
	cmd := setupTestCommand()
	cmd.PFAdd([]string{"hll1", "a", "b"})
	cmd.PFAdd([]string{"hll2", "c", "d"})
	result := cmd.PFMerge([]string{"dest", "hll1", "hll2"})
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestSetBit(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SetBit([]string{"key", "7", "1"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestGetBit(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetBit([]string{"key", "7", "1"})
	result := cmd.GetBit([]string{"key", "7"})
	if string(result) != ":1\r\n" {
		t.Errorf("expected :1, got %s", string(result))
	}
}

func TestGetBitZero(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GetBit([]string{"key", "7"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestBitCount(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetBit([]string{"key", "0", "1"})
	cmd.SetBit([]string{"key", "7", "1"})
	result := cmd.BitCount([]string{"key"})
	if string(result) != ":2\r\n" {
		t.Errorf("expected :2, got %s", string(result))
	}
}

func TestBitCountRange(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetBit([]string{"key", "0", "1"})
	cmd.SetBit([]string{"key", "7", "1"})
	result := cmd.BitCount([]string{"key", "0", "0"})
	if string(result) != ":2\r\n" {
		t.Errorf("expected :2, got %s", string(result))
	}
}

func TestBitPos(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetBit([]string{"key", "7", "1"})
	result := cmd.BitPos([]string{"key", "1"})
	if string(result) != ":7\r\n" {
		t.Errorf("expected :7, got %s", string(result))
	}
}

func TestBitPosZero(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.BitPos([]string{"key", "0"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestBitOpAnd(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetBit([]string{"key1", "0", "1"})
	cmd.SetBit([]string{"key2", "0", "1"})
	result := cmd.BitOp([]string{"AND", "dest", "key1", "key2"})
	if !strings.Contains(string(result), "1") {
		t.Errorf("expected 1, got %s", string(result))
	}
}

func TestBitOpOr(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetBit([]string{"key1", "0", "1"})
	cmd.SetBit([]string{"key2", "7", "1"})
	result := cmd.BitOp([]string{"OR", "dest", "key1", "key2"})
	if !strings.Contains(string(result), "1") {
		t.Errorf("expected 1, got %s", string(result))
	}
}

func TestBitOpXor(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetBit([]string{"key1", "0", "1"})
	cmd.SetBit([]string{"key2", "0", "1"})
	result := cmd.BitOp([]string{"XOR", "dest", "key1", "key2"})
	if !strings.Contains(string(result), "1") {
		t.Errorf("expected 1, got %s", string(result))
	}
}

func TestBitOpNot(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SetBit([]string{"key1", "0", "1"})
	result := cmd.BitOp([]string{"NOT", "dest", "key1"})
	if !strings.Contains(string(result), "1") {
		t.Errorf("expected 1, got %s", string(result))
	}
}

func TestPopNonExistentList(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.LPop([]string{"nonexistent"})
	if !strings.HasPrefix(string(result), "-") {
		t.Errorf("expected error, got %s", string(result))
	}
}

func TestSetNonExistentList(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.LSet([]string{"nonexistent", "0", "a"})
	if !strings.HasPrefix(string(result), "-") {
		t.Errorf("expected error, got %s", string(result))
	}
}

func TestTrimNonExistentList(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.LTrim([]string{"nonexistent", "0", "1"})
	if !strings.HasPrefix(string(result), "-") {
		t.Errorf("expected error, got %s", string(result))
	}
}

func TestRemNonExistentList(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.LRem([]string{"nonexistent", "0", "a"})
	if !strings.HasPrefix(string(result), "-") {
		t.Errorf("expected error, got %s", string(result))
	}
}

func TestSPopCount(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b", "c"})
	result := cmd.SPop([]string{"set1", "2"})
	if !strings.Contains(string(result), "*2") {
		t.Errorf("expected array of 2, got %s", string(result))
	}
}

func TestSPopEmpty(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SPop([]string{"nonexistent"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestSRandMemberEmpty(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SRandMember([]string{"nonexistent"})
	if string(result) != "$-1\r\n" {
		t.Errorf("expected $-1, got %s", string(result))
	}
}

func TestSCardNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SCard([]string{"nonexistent"})
	if string(result) != ":0\r\n" {
		t.Errorf("expected :0, got %s", string(result))
	}
}

func TestSMembersNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SMembers([]string{"nonexistent"})
	if string(result) != "*0\r\n" {
		t.Errorf("expected *0, got %s", string(result))
	}
}

func TestSDiffSingleSet(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SDiff([]string{"set1"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestSInterSingleSet(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SInter([]string{"set1"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestSUnionSingleSet(t *testing.T) {
	cmd := setupTestCommand()
	cmd.SAdd([]string{"set1", "a", "b"})
	result := cmd.SUnion([]string{"set1"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestZScoreRange(t *testing.T) {
	cmd := setupTestCommand()
	cmd.ZAdd([]string{"zset1", "1.0", "a", "2.0", "b", "3.0", "c"})
	result := cmd.ZScoreRange([]string{"zset1", "1", "2"})
	if !strings.Contains(string(result), "a") || !strings.Contains(string(result), "b") {
		t.Errorf("expected a/b, got %s", string(result))
	}
}

func TestLRangeNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.LRange([]string{"nonexistent", "0", "-1"})
	if !strings.HasPrefix(string(result), "-") {
		t.Errorf("expected error, got %s", string(result))
	}
}

func TestLLenNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.LLen([]string{"nonexistent"})
	if !strings.HasPrefix(string(result), "-") {
		t.Errorf("expected error, got %s", string(result))
	}
}

func TestHGetWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.HGet([]string{"hash"})
	if !strings.HasPrefix(string(result), "-") {
		t.Error("expected error")
	}
}

func TestHSetWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.HSet([]string{"hash"})
	if !strings.HasPrefix(string(result), "-") {
		t.Error("expected error")
	}
}

func TestHGetWrongType(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"key", "value"})
	result := cmd.HGet([]string{"key", "field"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE")
	}
}

func TestLRangeWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.LRange([]string{"key"})
	if !strings.HasPrefix(string(result), "-") {
		t.Error("expected error")
	}
}

func TestZAddNonNumericScore(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZAdd([]string{"zset", "abc", "member"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error for non-numeric score")
	}
}

func TestPFAddWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PFAdd([]string{"key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestPFCountWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PFCount([]string{})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestPFMergeWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.PFMerge([]string{"dest"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestSetBitWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.SetBit([]string{"key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestGetBitWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GetBit([]string{"key"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestBitOpWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.BitOp([]string{"AND"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestGeoAddWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GeoAdd([]string{"geo"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestGeoDistWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GeoDist([]string{"geo", "a"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestGeoHashWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GeoHash([]string{"geo"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestGeoSearchWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.GeoSearch([]string{"geo"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestZScoreWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZScore([]string{"zset"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestZRankWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZRank([]string{"zset"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestZRevRankWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZRevRank([]string{"zset"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestZRangeWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZRange([]string{"zset"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestZRevRangeWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZRevRange([]string{"zset"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestZCountWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZCount([]string{"zset"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestZIncrByWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZIncrBy([]string{"zset"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestZRemWrongArgs(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZRem([]string{"zset"})
	if !strings.Contains(string(result), "ERR") {
		t.Error("expected error")
	}
}

func TestZCardNonExistent(t *testing.T) {
	cmd := setupTestCommand()
	result := cmd.ZCard([]string{"nonexistent"})
	if !strings.Contains(string(result), "0") {
		t.Errorf("expected 0, got %s", string(result))
	}
}

func TestWrongTypeErrors(t *testing.T) {
	cmd := setupTestCommand()
	cmd.Set([]string{"strkey", "value"})
	result := cmd.HGet([]string{"strkey", "field"})
	if !strings.Contains(string(result), "WRONGTYPE") {
		t.Error("expected WRONGTYPE for HGet on string")
	}
}
