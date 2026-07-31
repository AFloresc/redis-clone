package command

import (
	"fmt"
	"math"
	"math/bits"
	"time"

	"github.com/vesal-j/gocache/internal/store"
	"github.com/vesal-j/gocache/internal/utils"
)

type HyperLogLog struct {
	Registers [16384]uint8
}

func (h *HyperLogLog) Add(value string) bool {
	hash := murmurHash3(value)
	idx := hash & 0x3FFF
	w := hash >> 14
	w = w | (1 << 30)
	leadingZeros := uint8(bits.LeadingZeros32(w)) + 1

	if leadingZeros > h.Registers[idx] {
		h.Registers[idx] = leadingZeros
		return true
	}
	return false
}

func (h *HyperLogLog) Count() uint64 {
	var sum float64
	for _, val := range h.Registers {
		sum += 1.0 / float64(uint32(1)<<val)
	}

	alpha := 0.7213 / (1.0 + 1.079/16384)
	rawCount := alpha * float64(16384*16384) / sum

	if rawCount <= 5*16384/2.0 {
		empty := 0
		for _, val := range h.Registers {
			if val == 0 {
				empty++
			}
		}
		if empty > 0 {
			return uint64(float64(16384) * math.Log(float64(16384)/float64(empty)))
		}
	}

	if rawCount > (1<<32)/30.0 {
		return uint64(-4294967296 * math.Log(1.0-rawCount/4294967296.0))
	}

	return uint64(rawCount)
}

func (h *HyperLogLog) Merge(other *HyperLogLog) {
	for i := 0; i < 16384; i++ {
		if other.Registers[i] > h.Registers[i] {
			h.Registers[i] = other.Registers[i]
		}
	}
}

func murmurHash3(key string) uint32 {
	data := []byte(key)
	const (
		m = 0x5bd1e995
		r = 24
	)
	h := uint32(len(data))
	for i := 0; i+4 <= len(data); i += 4 {
		k := uint32(data[i]) | uint32(data[i+1])<<8 | uint32(data[i+2])<<16 | uint32(data[i+3])<<24
		k *= m
		k ^= k >> r
		k *= m
		h *= m
		h ^= k
	}
	remaining := len(data) & 3
	if remaining >= 3 {
		h ^= uint32(data[len(data)-3]) << 16
	}
	if remaining >= 2 {
		h ^= uint32(data[len(data)-2]) << 8
	}
	if remaining >= 1 {
		h ^= uint32(data[len(data)-1])
		h *= m
	}
	h ^= h >> 13
	h *= m
	h ^= h >> 15
	return h
}

func (c *CommandImpl) PFAdd(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'pfadd' command")
	}

	key := args[0]
	elements := args[1:]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if ok && obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	var hll HyperLogLog
	if ok {
		if data, ok := obj.Value.(string); ok && len(data) == 16384 {
			for i := 0; i < 16384; i++ {
				hll.Registers[i] = data[i]
			}
		}
	}

	changed := false
	for _, elem := range elements {
		if hll.Add(elem) {
			changed = true
		}
	}

	data := make([]byte, 16384)
	for i := 0; i < 16384; i++ {
		data[i] = hll.Registers[i]
	}

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     string(data),
		CreatedAt: time.Now().Unix(),
	}

	if changed {
		return []byte(":1\r\n")
	}
	return []byte(":0\r\n")
}

func (c *CommandImpl) PFCount(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'pfcount' command")
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	var merged HyperLogLog
	for _, key := range args {
		obj, ok := c.Store.Caches[key]
		if !ok {
			continue
		}
		if obj.Type != store.STRING {
			continue
		}
		if data, ok := obj.Value.(string); ok && len(data) == 16384 {
			var hll HyperLogLog
			for i := 0; i < 16384; i++ {
				hll.Registers[i] = data[i]
			}
			merged.Merge(&hll)
		}
	}

	return []byte(fmt.Sprintf(":%d\r\n", merged.Count()))
}

func (c *CommandImpl) PFMerge(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'pfmerge' command")
	}

	destination := args[0]
	sourceKeys := args[1:]

	c.Store.Lock()
	defer c.Store.Unlock()

	var merged HyperLogLog

	for _, key := range sourceKeys {
		obj, ok := c.Store.Caches[key]
		if !ok {
			continue
		}
		if obj.Type != store.STRING {
			continue
		}
		if data, ok := obj.Value.(string); ok && len(data) == 16384 {
			var hll HyperLogLog
			for i := 0; i < 16384; i++ {
				hll.Registers[i] = data[i]
			}
			merged.Merge(&hll)
		}
	}

	data := make([]byte, 16384)
	for i := 0; i < 16384; i++ {
		data[i] = merged.Registers[i]
	}

	c.Store.Caches[destination] = store.CacheObject{
		Type:      store.STRING,
		Value:     string(data),
		CreatedAt: time.Now().Unix(),
	}

	return []byte("+OK\r\n")
}
