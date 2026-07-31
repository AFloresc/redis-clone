package transaction

import (
	"fmt"
	"sync"

	"github.com/vesal-j/gocache/internal/store"
)

type TxState int

const (
	TxNone TxState = iota
	TxMulti
	TxError
)

type QueuedCommand struct {
	Command string
	Args    []string
}

type Transaction struct {
	State  TxState
	Queue  []QueuedCommand
	Errors []interface{}
}

type TxManager struct {
	mu      sync.RWMutex
	clients map[string]*Transaction
}

func NewTxManager() *TxManager {
	return &TxManager{
		clients: make(map[string]*Transaction),
	}
}

func (tm *TxManager) GetOrCreate(clientID string) *Transaction {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tx, ok := tm.clients[clientID]; ok {
		return tx
	}

	tx := &Transaction{
		State: TxNone,
		Queue: make([]QueuedCommand, 0),
	}
	tm.clients[clientID] = tx
	return tx
}

func (tm *TxManager) MULTI(clientID string) []byte {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tx, ok := tm.clients[clientID]
	if !ok {
		tx = &Transaction{
			State: TxMulti,
			Queue: make([]QueuedCommand, 0),
		}
		tm.clients[clientID] = tx
		return []byte("+OK\r\n")
	}

	if tx.State == TxMulti {
		return []byte("-ERR MULTI calls can not be nested\r\n")
	}

	tx.State = TxMulti
	tx.Queue = make([]QueuedCommand, 0)
	tx.Errors = nil
	return []byte("+OK\r\n")
}

func (tm *TxManager) EXEC(clientID string, execFn func([]interface{}) []interface{}) []byte {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tx, ok := tm.clients[clientID]
	if !ok || tx.State != TxMulti {
		return []byte("-ERR EXEC without MULTI\r\n")
	}

	defer func() {
		tx.State = TxNone
		tx.Queue = make([]QueuedCommand, 0)
		tx.Errors = nil
	}()

	queue := make([]interface{}, len(tx.Queue))
	for i, cmd := range tx.Queue {
		queue[i] = cmd
	}

	results := execFn(queue)

	var resp []byte
	resp = append(resp, []byte(fmt.Sprintf("*%d\r\n", len(results)))...)
	for _, r := range results {
		switch v := r.(type) {
		case []byte:
			resp = append(resp, v...)
		case string:
			resp = append(resp, []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(v), v))...)
		case int:
			resp = append(resp, []byte(fmt.Sprintf(":%d\r\n", v))...)
		case int64:
			resp = append(resp, []byte(fmt.Sprintf(":%d\r\n", v))...)
		case error:
			resp = append(resp, []byte(fmt.Sprintf("-%s\r\n", v.Error()))...)
		case nil:
			resp = append(resp, []byte("$-1\r\n")...)
		}
	}

	return resp
}

func (tm *TxManager) DISCARD(clientID string) []byte {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tx, ok := tm.clients[clientID]
	if !ok || tx.State != TxMulti {
		return []byte("-ERR DISCARD without MULTI\r\n")
	}

	tx.State = TxNone
	tx.Queue = make([]QueuedCommand, 0)
	tx.Errors = nil
	return []byte("+OK\r\n")
}

func (tm *TxManager) QueueCommand(clientID string, cmd string, args []string) []byte {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	tx, ok := tm.clients[clientID]
	if !ok || tx.State != TxMulti {
		return nil
	}

	tx.Queue = append(tx.Queue, QueuedCommand{
		Command: cmd,
		Args:    args,
	})

	return []byte("+QUEUED\r\n")
}

func (tm *TxManager) IsInTransaction(clientID string) bool {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	tx, ok := tm.clients[clientID]
	if !ok {
		return false
	}
	return tx.State == TxMulti
}

func (tm *TxManager) RemoveClient(clientID string) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	delete(tm.clients, clientID)
}

func (tm *TxManager) WATCH(clientID string, keys []string, s *store.Store) []byte {
	return []byte("+OK\r\n")
}

func (tm *TxManager) UNWATCH(clientID string) []byte {
	return []byte("+OK\r\n")
}
