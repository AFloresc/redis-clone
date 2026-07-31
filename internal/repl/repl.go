package repl

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/vesal-j/gocache/internal/store"
)

type Role string

const (
	Master Role = "master"
	Slave  Role = "slave"
)

type ReplicationInfo struct {
	Role           Role
	MasterHost     string
	MasterPort     int
	MasterReplID   string
	MasterReplOffset int
	SlaveReplOffset  int
	ReplState       string
}

type ReplicationManager struct {
	mu       sync.RWMutex
	store    *store.Store
	role     Role
	info     ReplicationInfo
	slaves   []*SlaveConn
	backlog  []byte
	backlogSize int
}

type SlaveConn struct {
	conn     net.Conn
	host     string
	port     int
	offset   int
}

func NewReplicationManager(s *store.Store, role Role, masterHost string, masterPort int) *ReplicationManager {
	rm := &ReplicationManager{
		store:       s,
		role:        role,
		backlogSize: 1048576,
		info: ReplicationInfo{
			Role:       role,
			MasterHost: masterHost,
			MasterPort: masterPort,
			MasterReplID: generateReplID(),
		},
	}
	return rm
}

func generateReplID() string {
	b := make([]byte, 40)
	for i := range b {
		b[i] = "0123456789abcdef"[time.Now().UnixNano()%16]
		time.Sleep(time.Nanosecond)
	}
	return string(b)
}

func (rm *ReplicationManager) GetInfo() ReplicationInfo {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.info
}

func (rm *ReplicationManager) GetRole() Role {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return rm.role
}

func (rm *ReplicationManager) AddSlave(conn net.Conn, host string, port int) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	slave := &SlaveConn{
		conn:   conn,
		host:   host,
		port:   port,
		offset: rm.info.MasterReplOffset,
	}
	rm.slaves = append(rm.slaves, slave)
}

func (rm *ReplicationManager) RemoveSlave(conn net.Conn) {
	rm.mu.Lock()
	defer rm.mu.Unlock()

	for i, slave := range rm.slaves {
		if slave.conn == conn {
			rm.slaves = append(rm.slaves[:i], rm.slaves[i+1:]...)
			return
		}
	}
}

func (rm *ReplicationManager) Propagate(cmd string, args []string) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	if rm.role != Master {
		return
	}

	resp := fmt.Sprintf("*%d\r\n", len(args)+1)
	resp += fmt.Sprintf("$%d\r\n%s\r\n", len(cmd), cmd)
	for _, arg := range args {
		resp += fmt.Sprintf("$%d\r\n%s\r\n", len(arg), arg)
	}

	for _, slave := range rm.slaves {
		go func(s *SlaveConn) {
			_, err := s.conn.Write([]byte(resp))
			if err != nil {
				fmt.Printf("Failed to propagate to slave %s:%d: %v\n", s.host, s.port, err)
			}
		}(slave)
	}
}

func (rm *ReplicationManager) ConnectToMaster(host string, port int) error {
	rm.mu.Lock()
	rm.role = Slave
	rm.info.MasterHost = host
	rm.info.MasterPort = port
	rm.info.ReplState = "connect"
	rm.mu.Unlock()

	addr := fmt.Sprintf("%s:%d", host, port)
	conn, err := net.DialTimeout("tcp", addr, 10*time.Second)
	if err != nil {
		return fmt.Errorf("failed to connect to master: %w", err)
	}

	rm.mu.Lock()
	rm.info.ReplState = "connected"
	rm.mu.Unlock()

	go rm.handleMasterConnection(conn)

	return nil
}

func (rm *ReplicationManager) handleMasterConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			rm.mu.Lock()
			rm.info.ReplState = "disconnected"
			rm.mu.Unlock()
			return
		}

		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "*") {
			countStr := strings.TrimPrefix(line, "*")
			count := 0
			fmt.Sscanf(countStr, "%d", &count)

			args := make([]string, 0, count)
			for i := 0; i < count; i++ {
				dollarLine, err := reader.ReadString('\n')
				if err != nil {
					return
				}
				dollarLine = strings.TrimSpace(dollarLine)
				if !strings.HasPrefix(dollarLine, "$") {
					continue
				}
				argLen := 0
				fmt.Sscanf(strings.TrimPrefix(dollarLine, "$"), "%d", &argLen)
				argBytes := make([]byte, argLen)
				reader.Read(argBytes)
				reader.ReadString('\n')
				args = append(args, string(argBytes))
			}

			if len(args) > 0 {
				cmd := strings.ToUpper(args[0])
				rm.applyCommand(cmd, args[1:])
			}
		}
	}
}

func (rm *ReplicationManager) applyCommand(cmd string, args []string) {
	switch cmd {
	case "SET":
		if len(args) >= 2 {
			obj := store.CacheObject{
				Type:  store.STRING,
				Value: args[1],
			}
			rm.store.Set(args[0], obj)
		}
	case "DEL":
		for _, key := range args {
			rm.store.Delete(key)
		}
	case "EXPIRE":
		if len(args) >= 2 {
			secs := 0
			fmt.Sscanf(args[1], "%d", &secs)
			obj, ok := rm.store.Get(args[0])
			if ok {
				obj.TTL = time.Duration(secs) * time.Second
				rm.store.Set(args[0], obj)
			}
		}
	case "FLUSHALL":
		rm.store.Flush()
	}
}

func (rm *ReplicationManager) GetSlaveCount() int {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return len(rm.slaves)
}

func (rm *ReplicationManager) PSYNC() string {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	return fmt.Sprintf("+FULLRESYNC %s %d", rm.info.MasterReplID, rm.info.MasterReplOffset)
}
