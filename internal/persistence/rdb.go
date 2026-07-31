package persistence

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sync"
	"time"

	"github.com/vesal-j/gocache/internal/store"
)

type RDB struct {
	store    *store.Store
	filePath string
	mu       sync.Mutex
}

func NewRDB(s *store.Store, filePath string) *RDB {
	return &RDB{
		store:    s,
		filePath: filePath,
	}
}

const (
	rdbTypeString byte = 0
	rdbTypeList   byte = 1
	rdbTypeHash   byte = 2
	rdbTypeSet    byte = 3
	rdbTypeZSet   byte = 4
	rdbFlagExpiry byte = 0xFD
	rdbFlagEOF    byte = 0xFF
)

func (r *RDB) Save() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	file, err := os.Create(r.filePath)
	if err != nil {
		return fmt.Errorf("failed to create RDB file: %w", err)
	}
	defer file.Close()

	writer := bufio.NewWriter(file)

	writer.Write([]byte("REDIS0001"))

	r.store.RLock()
	defer r.store.RUnlock()

	now := time.Now().Unix()

	for key, obj := range r.store.Caches {
		if obj.TTL > 0 && now-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			continue
		}

		if obj.TTL > 0 {
			writer.WriteByte(rdbFlagExpiry)
			ttlMs := (obj.CreatedAt + int64(obj.TTL.Seconds()) - now) * 1000
			if ttlMs < 0 {
				ttlMs = 0
			}
			var buf [4]byte
			binary.LittleEndian.PutUint32(buf[:], uint32(ttlMs))
			writer.Write(buf[:])
		}

		switch obj.Type {
		case store.STRING:
			writer.WriteByte(rdbTypeString)
			writeString(writer, key)
			writeString(writer, obj.Value.(string))

		case store.LIST:
			writer.WriteByte(rdbTypeList)
			writeString(writer, key)
			list := obj.Value.([]string)
			writer.WriteByte(byte(len(list)))
			for _, item := range list {
				writeString(writer, item)
			}

		case store.HASH:
			writer.WriteByte(rdbTypeHash)
			writeString(writer, key)
			hash := obj.Value.(map[string]string)
			writer.WriteByte(byte(len(hash)))
			for k, v := range hash {
				writeString(writer, k)
				writeString(writer, v)
			}

		case store.SET:
			writer.WriteByte(rdbTypeSet)
			writeString(writer, key)
			set := obj.Value.(map[string]bool)
			writer.WriteByte(byte(len(set)))
			for member := range set {
				writeString(writer, member)
			}

		case store.ZSET:
			writer.WriteByte(rdbTypeZSet)
			writeString(writer, key)
			zset := obj.Value.(map[string]float64)
			writer.WriteByte(byte(len(zset)))
			for member, score := range zset {
				writeString(writer, member)
				var scoreBuf [8]byte
				binary.LittleEndian.PutUint64(scoreBuf[:], uint64(int64(score*1000)))
				writer.Write(scoreBuf[:])
			}
		}
	}

	writer.WriteByte(rdbFlagEOF)
	checksum := crc32.ChecksumIEEE(nil)
	var csum [4]byte
	binary.LittleEndian.PutUint32(csum[:], checksum)
	writer.Write(csum[:])

	return writer.Flush()
}

func writeString(w *bufio.Writer, s string) {
	b := []byte(s)
	w.WriteByte(byte(len(b)))
	w.Write(b)
}

func readString(r *bufio.Reader) (string, error) {
	lenByte, err := r.ReadByte()
	if err != nil {
		return "", err
	}
	buf := make([]byte, lenByte)
	_, err = r.Read(buf)
	if err != nil {
		return "", err
	}
	return string(buf), nil
}

func (r *RDB) Load() error {
	file, err := os.Open(r.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to open RDB file: %w", err)
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	header := make([]byte, 9)
	_, err = io.ReadFull(reader, header)
	if err != nil {
		return fmt.Errorf("failed to read RDB header: %w", err)
	}

	if string(header) != "REDIS0001" {
		return fmt.Errorf("invalid RDB file format")
	}

	for {
		b, err := reader.ReadByte()
		if err != nil {
			break
		}

		switch b {
		case rdbFlagEOF:
			return nil

		case rdbFlagExpiry:
			ttlBuf := make([]byte, 4)
			_, err = reader.Read(ttlBuf)
			if err != nil {
				return fmt.Errorf("failed to read TTL: %w", err)
			}
			ttlMs := int64(binary.LittleEndian.Uint32(ttlBuf))

			typeByte, err := reader.ReadByte()
			if err != nil {
				return fmt.Errorf("failed to read type: %w", err)
			}

			key, err := readString(reader)
			if err != nil {
				return err
			}

			r.loadEntry(reader, key, typeByte, ttlMs)

		default:
			key, err := readString(reader)
			if err != nil {
				return err
			}

			r.loadEntry(reader, key, b, 0)
		}
	}

	return nil
}

func (r *RDB) loadEntry(reader *bufio.Reader, key string, typeByte byte, ttlMs int64) {
	switch typeByte {
	case rdbTypeString:
		val, err := readString(reader)
		if err != nil {
			return
		}
		obj := store.CacheObject{Type: store.STRING, Value: val}
		if ttlMs > 0 {
			obj.TTL = time.Duration(ttlMs) * time.Millisecond
			obj.CreatedAt = time.Now().Unix() - int64(obj.TTL.Seconds())
		}
		r.store.Set(key, obj)

	case rdbTypeList:
		countByte, _ := reader.ReadByte()
		list := make([]string, countByte)
		for i := 0; i < int(countByte); i++ {
			item, err := readString(reader)
			if err != nil {
				return
			}
			list[i] = item
		}
		obj := store.CacheObject{Type: store.LIST, Value: list}
		if ttlMs > 0 {
			obj.TTL = time.Duration(ttlMs) * time.Millisecond
			obj.CreatedAt = time.Now().Unix() - int64(obj.TTL.Seconds())
		}
		r.store.Set(key, obj)

	case rdbTypeHash:
		countByte, _ := reader.ReadByte()
		hash := make(map[string]string)
		for i := 0; i < int(countByte); i++ {
			k, err := readString(reader)
			if err != nil {
				return
			}
			v, err := readString(reader)
			if err != nil {
				return
			}
			hash[k] = v
		}
		obj := store.CacheObject{Type: store.HASH, Value: hash}
		if ttlMs > 0 {
			obj.TTL = time.Duration(ttlMs) * time.Millisecond
			obj.CreatedAt = time.Now().Unix() - int64(obj.TTL.Seconds())
		}
		r.store.Set(key, obj)

	case rdbTypeSet:
		countByte, _ := reader.ReadByte()
		set := make(map[string]bool)
		for i := 0; i < int(countByte); i++ {
			m, err := readString(reader)
			if err != nil {
				return
			}
			set[m] = true
		}
		obj := store.CacheObject{Type: store.SET, Value: set}
		if ttlMs > 0 {
			obj.TTL = time.Duration(ttlMs) * time.Millisecond
			obj.CreatedAt = time.Now().Unix() - int64(obj.TTL.Seconds())
		}
		r.store.Set(key, obj)

	case rdbTypeZSet:
		countByte, _ := reader.ReadByte()
		zset := make(map[string]float64)
		for i := 0; i < int(countByte); i++ {
			m, err := readString(reader)
			if err != nil {
				return
			}
			scoreBuf := make([]byte, 8)
			_, err = reader.Read(scoreBuf)
			if err != nil {
				return
			}
			score := float64(int64(binary.LittleEndian.Uint64(scoreBuf))) / 1000.0
			zset[m] = score
		}
		obj := store.CacheObject{Type: store.ZSET, Value: zset}
		if ttlMs > 0 {
			obj.TTL = time.Duration(ttlMs) * time.Millisecond
			obj.CreatedAt = time.Now().Unix() - int64(obj.TTL.Seconds())
		}
		r.store.Set(key, obj)
	}
}
