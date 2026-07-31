package repl

import (
	"net"
	"testing"
	"time"

	"github.com/vesal-j/gocache/internal/store"
)

func TestNewReplicationManager(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)
	if rm == nil {
		t.Fatal("NewReplicationManager returned nil")
	}
}

func TestGetRole(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)

	if rm.GetRole() != Master {
		t.Errorf("expected Master, got %s", rm.GetRole())
	}
}

func TestGetInfo(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)

	info := rm.GetInfo()
	if info.Role != Master {
		t.Errorf("expected Master role, got %s", info.Role)
	}
	if info.MasterHost != "localhost" {
		t.Errorf("expected localhost, got %s", info.MasterHost)
	}
	if info.MasterPort != 6379 {
		t.Errorf("expected 6379, got %d", info.MasterPort)
	}
}

func TestAddSlave(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)

	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	defer listener.Close()

	conn, _ := net.Dial("tcp", listener.Addr().String())
	defer conn.Close()

	rm.AddSlave(conn, "127.0.0.1", 6380)

	if rm.GetSlaveCount() != 1 {
		t.Errorf("expected 1 slave, got %d", rm.GetSlaveCount())
	}
}

func TestRemoveSlave(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)

	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	defer listener.Close()

	conn, _ := net.Dial("tcp", listener.Addr().String())
	defer conn.Close()

	rm.AddSlave(conn, "127.0.0.1", 6380)
	rm.RemoveSlave(conn)

	if rm.GetSlaveCount() != 0 {
		t.Errorf("expected 0 slaves, got %d", rm.GetSlaveCount())
	}
}

func TestRemoveSlaveNotFound(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)

	listener, _ := net.Listen("tcp", "127.0.0.1:0")
	defer listener.Close()

	conn, _ := net.Dial("tcp", listener.Addr().String())
	defer conn.Close()

	rm.RemoveSlave(conn)

	if rm.GetSlaveCount() != 0 {
		t.Errorf("expected 0 slaves, got %d", rm.GetSlaveCount())
	}
}

func TestPSYNC(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)

	result := rm.PSYNC()
	if result == "" {
		t.Fatal("expected non-empty PSYNC response")
	}
	if len(result) < 12 {
		t.Error("PSYNC response too short")
	}
}

func TestGetSlaveCount(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)

	if rm.GetSlaveCount() != 0 {
		t.Errorf("expected 0 slaves, got %d", rm.GetSlaveCount())
	}
}

func TestPropagateNotMaster(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	rm.Propagate("SET", []string{"key", "value"})
}

func TestPropagateNoSlaves(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)

	rm.Propagate("SET", []string{"key", "value"})
}

func TestConnectToMasterInvalidHost(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	err := rm.ConnectToMaster("192.0.2.1", 1) // TEST-NET-2, non-routable
	if err == nil {
		t.Fatal("expected error for invalid host")
	}
}

func TestApplyCommandSet(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	rm.applyCommand("SET", []string{"key1", "value1"})

	obj, ok := s.Get("key1")
	if !ok || obj.Value.(string) != "value1" {
		t.Error("SET command not applied")
	}
}

func TestApplyCommandSetNoArgs(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	rm.applyCommand("SET", []string{})
}

func TestApplyCommandDel(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1"})
	s.Set("key2", store.CacheObject{Type: store.STRING, Value: "v2"})

	rm.applyCommand("DEL", []string{"key1"})

	if s.Exists("key1") {
		t.Error("expected key1 to be deleted")
	}
	if !s.Exists("key2") {
		t.Error("expected key2 to still exist")
	}
}

func TestApplyCommandExpire(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1"})

	rm.applyCommand("EXPIRE", []string{"key1", "60"})

	obj, ok := s.Get("key1")
	if !ok {
		t.Fatal("expected key1 to exist")
	}
	if obj.TTL != 60*time.Second {
		t.Errorf("expected TTL 60s, got %v", obj.TTL)
	}
}

func TestApplyCommandExpireNonExistent(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	rm.applyCommand("EXPIRE", []string{"nonexistent", "60"})
}

func TestApplyCommandFlushall(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	s.Set("key1", store.CacheObject{Type: store.STRING, Value: "v1"})

	rm.applyCommand("FLUSHALL", []string{})

	if s.Len() != 0 {
		t.Error("expected store to be empty after FLUSHALL")
	}
}

func TestApplyCommandUnknown(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	rm.applyCommand("UNKNOWN", []string{"arg1"})
}

func TestGenerateReplID(t *testing.T) {
	id := generateReplID()
	if len(id) != 40 {
		t.Errorf("expected 40 chars, got %d", len(id))
	}
}

func TestPropagateWithSlave(t *testing.T) {
	s := store.NewStore()
	rm := NewReplicationManager(s, Master, "localhost", 6379)

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer listener.Close()

	go func() {
		conn, _ := listener.Accept()
		defer conn.Close()
		buf := make([]byte, 4096)
		conn.Read(buf)
	}()

	conn, _ := net.Dial("tcp", listener.Addr().String())
	defer conn.Close()

	rm.AddSlave(conn, "127.0.0.1", 6380)

	rm.Propagate("SET", []string{"key", "value"})
	time.Sleep(50 * time.Millisecond)
}

func TestConnectToMaster(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer listener.Close()

	go func() {
		conn, _ := listener.Accept()
		defer conn.Close()
		buf := make([]byte, 4096)
		conn.Read(buf)
	}()

	addr := listener.Addr().(*net.TCPAddr)
	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	err = rm.ConnectToMaster(addr.IP.String(), addr.Port)
	if err != nil {
		t.Fatalf("failed to connect to master: %v", err)
	}

	info := rm.GetInfo()
	if info.ReplState != "connected" {
		t.Errorf("expected connected state, got %s", info.ReplState)
	}

	time.Sleep(100 * time.Millisecond)
}

func TestHandleMasterConnection(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer listener.Close()

	s := store.NewStore()
	rm := NewReplicationManager(s, Slave, "localhost", 6379)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()

		// Send SET command in RESP format
		_, _ = conn.Write([]byte("*3\r\n$3\r\nSET\r\n$3\r\nfoo\r\n$3\r\nbar\r\n"))
		time.Sleep(50 * time.Millisecond)

		// Send DEL command
		_, _ = conn.Write([]byte("*2\r\n$3\r\nDEL\r\n$3\r\nfoo\r\n"))
		time.Sleep(50 * time.Millisecond)

		// Send EXPIRE command
		_, _ = conn.Write([]byte("*3\r\n$6\r\nEXPIRE\r\n$3\r\nbaz\r\n$2\r\n60\r\n"))
		time.Sleep(50 * time.Millisecond)

		// Send FLUSHALL command
		_, _ = conn.Write([]byte("*1\r\n$8\r\nFLUSHALL\r\n"))
		time.Sleep(50 * time.Millisecond)
	}()

	addr := listener.Addr().(*net.TCPAddr)

	rm.mu.Lock()
	rm.role = Slave
	rm.info.MasterHost = addr.IP.String()
	rm.info.MasterPort = addr.Port
	rm.info.ReplState = "connect"
	rm.mu.Unlock()

	conn, err := net.DialTimeout("tcp", addr.String(), 5*time.Second)
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}

	rm.mu.Lock()
	rm.info.ReplState = "connected"
	rm.mu.Unlock()

	go rm.handleMasterConnection(conn)

	time.Sleep(500 * time.Millisecond)

	rm.mu.RLock()
	state := rm.info.ReplState
	rm.mu.RUnlock()

	if state != "disconnected" {
		t.Errorf("expected disconnected state, got %s", state)
	}
}

func TestRoleConstants(t *testing.T) {
	if Master != "master" {
		t.Error("Master constant mismatch")
	}
	if Slave != "slave" {
		t.Error("Slave constant mismatch")
	}
}
