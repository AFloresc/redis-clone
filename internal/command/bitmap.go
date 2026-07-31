package command

import (
	"fmt"
	"time"

	"github.com/vesal-j/gocache/internal/store"
	"github.com/vesal-j/gocache/internal/utils"
)

func (c *CommandImpl) SetBit(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'setbit' command")
	}

	key := args[0]
	var offset int64
	_, err := fmt.Sscanf(args[1], "%d", &offset)
	if err != nil {
		return utils.ToRESPError("ERR value is not an integer or out of range")
	}

	var value int
	_, err = fmt.Sscanf(args[2], "%d", &value)
	if err != nil || (value != 0 && value != 1) {
		return utils.ToRESPError("ERR bit is not an integer or out of range")
	}

	byteIndex := offset / 8
	bitIndex := 7 - (offset % 8)

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if ok && obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	var data []byte
	if ok {
		if str, ok := obj.Value.(string); ok {
			data = []byte(str)
		}
	}

	for int64(len(data)) <= byteIndex {
		data = append(data, 0)
	}

	oldBit := (data[byteIndex] >> bitIndex) & 1

	if value == 1 {
		data[byteIndex] |= 1 << bitIndex
	} else {
		data[byteIndex] &^= 1 << bitIndex
	}

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     string(data),
		CreatedAt: time.Now().Unix(),
	}

	return []byte(fmt.Sprintf(":%d\r\n", oldBit))
}

func (c *CommandImpl) GetBit(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'getbit' command")
	}

	key := args[0]
	var offset int64
	_, err := fmt.Sscanf(args[1], "%d", &offset)
	if err != nil {
		return utils.ToRESPError("ERR value is not an integer or out of range")
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok || obj.Type != store.STRING {
		return []byte(":0\r\n")
	}

	data := []byte(obj.Value.(string))
	byteIndex := offset / 8
	bitIndex := 7 - (offset % 8)

	if int64(len(data)) <= byteIndex {
		return []byte(":0\r\n")
	}

	bit := (data[byteIndex] >> bitIndex) & 1
	return []byte(fmt.Sprintf(":%d\r\n", bit))
}

func (c *CommandImpl) BitCount(args []string) []byte {
	if len(args) < 1 || len(args) > 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'bitcount' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok || obj.Type != store.STRING {
		return []byte(":0\r\n")
	}

	data := []byte(obj.Value.(string))
	count := 0

	var start, end int64
	start = 0
	end = int64(len(data) - 1)

	if len(args) >= 3 {
		fmt.Sscanf(args[1], "%d", &start)
		fmt.Sscanf(args[2], "%d", &end)
	}

	if start < 0 {
		start = int64(len(data)) + start
	}
	if end < 0 {
		end = int64(len(data)) + end
	}
	if start < 0 {
		start = 0
	}
	if end >= int64(len(data)) {
		end = int64(len(data)) - 1
	}

	for i := start; i <= end; i++ {
		count += bitsCount8(data[i])
	}

	return []byte(fmt.Sprintf(":%d\r\n", count))
}

func (c *CommandImpl) BitPos(args []string) []byte {
	if len(args) < 2 || len(args) > 4 {
		return utils.ToRESPError("ERR wrong number of arguments for 'bitpos' command")
	}

	key := args[0]
	var bit int
	_, err := fmt.Sscanf(args[1], "%d", &bit)
	if err != nil || (bit != 0 && bit != 1) {
		return utils.ToRESPError("ERR value is not an integer or out of range")
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok || obj.Type != store.STRING {
		return []byte(":0\r\n")
	}

	data := []byte(obj.Value.(string))

	var start, end int64
	start = 0
	end = int64(len(data) - 1)

	if len(args) >= 4 {
		fmt.Sscanf(args[2], "%d", &start)
		fmt.Sscanf(args[3], "%d", &end)
	}

	if start < 0 {
		start = int64(len(data)) + start
	}
	if end < 0 {
		end = int64(len(data)) + end
	}

	for i := start; i <= end; i++ {
		for b := 7; b >= 0; b-- {
			bitVal := (data[i] >> uint(b)) & 1
			if bitVal == uint8(bit) {
				return []byte(fmt.Sprintf(":%d\r\n", int64(i)*8+int64(7-b)))
			}
		}
	}

	return []byte(":-1\r\n")
}

func (c *CommandImpl) BitOp(args []string) []byte {
	if len(args) < 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'bitop' command")
	}

	operation := args[0]
	destination := args[1]
	sourceKeys := args[2:]

	c.Store.Lock()
	defer c.Store.Unlock()

	var result []byte
	first := true

	for _, key := range sourceKeys {
		obj, ok := c.Store.Caches[key]
		if !ok || obj.Type != store.STRING {
			if first {
				result = make([]byte, 0)
				first = false
			}
			continue
		}

		data := []byte(obj.Value.(string))
		if first {
			result = make([]byte, len(data))
			copy(result, data)
			first = false
			continue
		}

		maxLen := len(data)
		if len(result) > maxLen {
			maxLen = len(result)
		}

		newResult := make([]byte, maxLen)
		for i := 0; i < maxLen; i++ {
			var b1, b2 byte
			if i < len(result) {
				b1 = result[i]
			}
			if i < len(data) {
				b2 = data[i]
			}

			switch operation {
			case "AND":
				newResult[i] = b1 & b2
			case "OR":
				newResult[i] = b1 | b2
			case "XOR":
				newResult[i] = b1 ^ b2
			}
		}
		result = newResult
	}

	if operation == "NOT" && len(sourceKeys) == 1 {
		for i := range result {
			result[i] = ^result[i]
		}
	}

	c.Store.Caches[destination] = store.CacheObject{
		Type:      store.STRING,
		Value:     string(result),
		CreatedAt: time.Now().Unix(),
	}

	return []byte(fmt.Sprintf(":%d\r\n", len(result)))
}

func bitsCount8(b byte) int {
	count := 0
	for b != 0 {
		count += int(b & 1)
		b >>= 1
	}
	return count
}
