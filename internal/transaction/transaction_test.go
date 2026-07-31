package transaction

import (
	"errors"
	"testing"

	"github.com/vesal-j/gocache/internal/store"
)

func TestNewTxManager(t *testing.T) {
	tm := NewTxManager()
	if tm == nil {
		t.Fatal("NewTxManager returned nil")
	}
}

func TestGetOrCreate(t *testing.T) {
	tm := NewTxManager()
	tx := tm.GetOrCreate("client1")
	if tx == nil {
		t.Fatal("expected non-nil transaction")
	}
	if tx.State != TxNone {
		t.Errorf("expected TxNone, got %d", tx.State)
	}
	tx2 := tm.GetOrCreate("client1")
	if tx != tx2 {
		t.Error("expected same transaction object")
	}
}

func TestMultiAndExec(t *testing.T) {
	tm := NewTxManager()

	result := tm.MULTI("client1")
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}

	if !tm.IsInTransaction("client1") {
		t.Fatal("expected client1 to be in transaction")
	}

	result = tm.QueueCommand("client1", "SET", []string{"key1", "value1"})
	if string(result) != "+QUEUED\r\n" {
		t.Errorf("expected +QUEUED, got %s", string(result))
	}

	result = tm.QueueCommand("client1", "GET", []string{"key1"})
	if string(result) != "+QUEUED\r\n" {
		t.Errorf("expected +QUEUED, got %s", string(result))
	}
}

func TestMultiNested(t *testing.T) {
	tm := NewTxManager()
	tm.MULTI("client1")
	result := tm.MULTI("client1")
	if string(result) != "-ERR MULTI calls can not be nested\r\n" {
		t.Errorf("expected MULTI nested error, got %s", string(result))
	}
}

func TestMultiExistingNonMulti(t *testing.T) {
	tm := NewTxManager()
	tm.MULTI("client1")
	tm.EXEC("client1", func(queue []interface{}) []interface{} { return nil })
	result := tm.MULTI("client1")
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestDiscard(t *testing.T) {
	tm := NewTxManager()
	tm.MULTI("client1")
	tm.QueueCommand("client1", "SET", []string{"key1", "value1"})
	result := tm.DISCARD("client1")
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
	if tm.IsInTransaction("client1") {
		t.Fatal("expected client1 to not be in transaction after discard")
	}
}

func TestExecWithoutMulti(t *testing.T) {
	tm := NewTxManager()
	result := tm.EXEC("client1", func(queue []interface{}) []interface{} { return nil })
	if string(result) != "-ERR EXEC without MULTI\r\n" {
		t.Errorf("expected EXEC without MULTI error, got %s", string(result))
	}
}

func TestDiscardWithoutMulti(t *testing.T) {
	tm := NewTxManager()
	result := tm.DISCARD("client1")
	if string(result) != "-ERR DISCARD without MULTI\r\n" {
		t.Errorf("expected DISCARD without MULTI error, got %s", string(result))
	}
}

func TestRemoveClient(t *testing.T) {
	tm := NewTxManager()
	tm.MULTI("client1")
	tm.RemoveClient("client1")
	if tm.IsInTransaction("client1") {
		t.Fatal("expected client1 to not exist after removal")
	}
}

func TestIsInTransactionNonExistent(t *testing.T) {
	tm := NewTxManager()
	if tm.IsInTransaction("nonexistent") {
		t.Error("expected false for non-existent client")
	}
}

func TestQueueCommandNotInMulti(t *testing.T) {
	tm := NewTxManager()
	result := tm.QueueCommand("client1", "SET", []string{"key", "val"})
	if result != nil {
		t.Errorf("expected nil, got %s", string(result))
	}
}

func TestExecResultTypes(t *testing.T) {
	tm := NewTxManager()
	tm.MULTI("client1")
	tm.QueueCommand("client1", "SET", []string{"key1", "value1"})

	result := tm.EXEC("client1", func(queue []interface{}) []interface{} {
		return []interface{}{
			[]byte("+OK\r\n"),
			"string_val",
			int(42),
			int64(100),
			errors.New("some error"),
			nil,
		}
	})

	if result == nil {
		t.Fatal("expected non-nil result")
	}
}

func TestWatch(t *testing.T) {
	tm := NewTxManager()
	s := store.NewStore()
	result := tm.WATCH("client1", []string{"key1"}, s)
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestUnwatch(t *testing.T) {
	tm := NewTxManager()
	result := tm.UNWATCH("client1")
	if string(result) != "+OK\r\n" {
		t.Errorf("expected +OK, got %s", string(result))
	}
}

func TestMultiAfterExec(t *testing.T) {
	tm := NewTxManager()
	tm.MULTI("client1")
	tm.QueueCommand("client1", "SET", []string{"key1", "value1"})
	tm.EXEC("client1", func(queue []interface{}) []interface{} {
		return []interface{}{[]byte("+OK\r\n")}
	})
	if tm.IsInTransaction("client1") {
		t.Error("expected not in transaction after EXEC")
	}
}

func TestMultiAfterDiscard(t *testing.T) {
	tm := NewTxManager()
	tm.MULTI("client1")
	tm.QueueCommand("client1", "SET", []string{"key1", "value1"})
	tm.DISCARD("client1")
	if tm.IsInTransaction("client1") {
		t.Error("expected not in transaction after DISCARD")
	}
}
