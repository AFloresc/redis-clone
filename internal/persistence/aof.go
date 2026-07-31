package persistence

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vesal-j/gocache/internal/store"
)

type AOF struct {
	store    *store.Store
	filePath string
	file     *os.File
	writer   *bufio.Writer
	mu       sync.Mutex
	fsync    string
}

func NewAOF(s *store.Store, filePath, fsync string) *AOF {
	return &AOF{
		store:    s,
		filePath: filePath,
		fsync:    fsync,
	}
}

func (a *AOF) Start() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	file, err := os.OpenFile(a.filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open AOF file: %w", err)
	}

	a.file = file
	a.writer = bufio.NewWriter(file)

	return nil
}

func (a *AOF) Stop() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.writer != nil {
		if err := a.writer.Flush(); err != nil {
			return err
		}
	}
	if a.file != nil {
		return a.file.Close()
	}
	return nil
}

func (a *AOF) AppendCommand(cmd string, args ...string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.writer == nil {
		return nil
	}

	parts := make([]string, 0, len(args)+1)
	parts = append(parts, cmd)
	parts = append(parts, args...)

	a.writer.WriteString("*")
	a.writer.WriteString(strconv.Itoa(len(parts)))
	a.writer.WriteString("\r\n")

	for _, part := range parts {
		a.writer.WriteString("$")
		a.writer.WriteString(strconv.Itoa(len(part)))
		a.writer.WriteString("\r\n")
		a.writer.WriteString(part)
		a.writer.WriteString("\r\n")
	}

	if a.fsync == "always" {
		a.writer.Flush()
		a.file.Sync()
	} else if a.fsync == "everysec" {
		a.writer.Flush()
	}

	return nil
}

func (a *AOF) Flush() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.writer != nil {
		return a.writer.Flush()
	}
	return nil
}

func (a *AOF) Rewrite() error {
	a.mu.Lock()
	currentFile := a.file
	a.mu.Unlock()

	if currentFile == nil {
		return fmt.Errorf("AOF file not open")
	}

	tmpPath := a.filePath + ".tmp"
	tmpFile, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	tmpWriter := bufio.NewWriter(tmpFile)

	a.store.RLock()
	for key, obj := range a.store.Caches {
		if obj.TTL > 0 && time.Now().Unix()-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			continue
		}

		switch obj.Type {
		case store.STRING:
			val := obj.Value.(string)
			writeAOFCommand(tmpWriter, "SET", key, val)
			if obj.TTL > 0 {
				secs := int(obj.TTL.Seconds())
				writeAOFCommand(tmpWriter, "EXPIRE", key, strconv.Itoa(secs))
			}
		case store.LIST:
			list := obj.Value.([]string)
			args := append([]string{"RPUSH", key}, list...)
			writeAOFCommand(tmpWriter, args[0], args[1:]...)
		case store.HASH:
			hash := obj.Value.(map[string]string)
			for k, v := range hash {
				writeAOFCommand(tmpWriter, "HSET", key, k, v)
			}
		case store.SET:
			set := obj.Value.(map[string]bool)
			args := []string{"SADD", key}
			for member := range set {
				args = append(args, member)
			}
			writeAOFCommand(tmpWriter, args[0], args[1:]...)
		case store.ZSET:
			zset := obj.Value.(map[string]float64)
			for member, score := range zset {
				writeAOFCommand(tmpWriter, "ZADD", key, fmt.Sprintf("%g", score), member)
			}
		}
	}
	a.store.RUnlock()

	tmpWriter.Flush()
	tmpFile.Close()

	a.mu.Lock()
	defer a.mu.Unlock()

	currentFile.Close()
	os.Remove(a.filePath)
	os.Rename(tmpPath, a.filePath)

	newFile, err := os.OpenFile(a.filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	a.file = newFile
	a.writer = bufio.NewWriter(newFile)

	return nil
}

func writeAOFCommand(writer *bufio.Writer, cmd string, args ...string) {
	parts := append([]string{cmd}, args...)
	writer.WriteString("*")
	writer.WriteString(strconv.Itoa(len(parts)))
	writer.WriteString("\r\n")
	for _, part := range parts {
		writer.WriteString("$")
		writer.WriteString(strconv.Itoa(len(part)))
		writer.WriteString("\r\n")
		writer.WriteString(part)
		writer.WriteString("\r\n")
	}
}

func (a *AOF) Replay() error {
	a.mu.Lock()
	defer a.mu.Unlock()

	file, err := os.Open(a.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "*") {
			continue
		}

		countStr := strings.TrimPrefix(line, "*")
		count, err := strconv.Atoi(countStr)
		if err != nil || count == 0 {
			continue
		}

		args := make([]string, 0, count)
		for i := 0; i < count; i++ {
			dollarLine, err := reader.ReadString('\n')
			if err != nil {
				break
			}
			dollarLine = strings.TrimSpace(dollarLine)
			if !strings.HasPrefix(dollarLine, "$") {
				continue
			}
			argLen, err := strconv.Atoi(strings.TrimPrefix(dollarLine, "$"))
			if err != nil {
				continue
			}
			argBytes := make([]byte, argLen)
			_, err = reader.Read(argBytes)
			if err != nil {
				break
			}
			reader.ReadString('\n')
			args = append(args, string(argBytes))
		}

		if len(args) > 0 {
			cmd := strings.ToUpper(args[0])
			switch cmd {
			case "SET":
				if len(args) >= 3 {
					obj := store.CacheObject{
						Type:  store.STRING,
						Value: args[2],
					}
					a.store.Set(args[1], obj)
				}
			case "DEL":
				for _, key := range args[1:] {
					a.store.Delete(key)
				}
			}
		}
	}

	return nil
}
