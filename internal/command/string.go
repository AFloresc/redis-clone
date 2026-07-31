package command

import (
	"fmt"
	"strings"
	"time"

	"github.com/vesal-j/gocache/internal/store"
	"github.com/vesal-j/gocache/internal/utils"
)

func (c *CommandImpl) Ping(args []string) []byte {
	if len(args) == 0 {
		return []byte("+PONG\r\n")
	}
	return []byte(fmt.Sprintf("+%s\r\n", args[0]))
}

func (c *CommandImpl) Set(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'set' command")
	}

	key := args[0]
	value := args[1]
	var ttl time.Duration
	setNX := false
	setXX := false

	for i := 2; i < len(args); i++ {
		switch strings.ToUpper(args[i]) {
		case "EX":
			if i+1 < len(args) {
				secs := 0
				fmt.Sscanf(args[i+1], "%d", &secs)
				ttl = time.Duration(secs) * time.Second
				i++
			}
		case "PX":
			if i+1 < len(args) {
				ms := 0
				fmt.Sscanf(args[i+1], "%d", &ms)
				ttl = time.Duration(ms) * time.Millisecond
				i++
			}
		case "NX":
			setNX = true
		case "XX":
			setXX = true
		case "KEEPTTL":
			// Keep existing TTL
		}
	}

	c.Store.Lock()
	defer c.Store.Unlock()

	if setNX {
		if _, ok := c.Store.Caches[key]; ok {
			return []byte("$-1\r\n")
		}
	}

	if setXX {
		if _, ok := c.Store.Caches[key]; !ok {
			return []byte("$-1\r\n")
		}
	}

	obj := store.CacheObject{
		Type:      store.STRING,
		Value:     value,
		CreatedAt: time.Now().Unix(),
	}

	if ttl > 0 {
		obj.TTL = ttl
	}

	c.Store.Caches[key] = obj

	return []byte("+OK\r\n")
}

func (c *CommandImpl) Get(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'get' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte("$-1\r\n")
	}

	if obj.TTL > 0 && time.Now().Unix()-obj.CreatedAt > int64(obj.TTL.Seconds()) {
		return []byte("$-1\r\n")
	}

	if obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	value := obj.Value.(string)
	return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(value), value))
}

func (c *CommandImpl) Del(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'del' command")
	}

	c.Store.Lock()
	defer c.Store.Unlock()

	deleted := 0
	for _, key := range args {
		if _, ok := c.Store.Caches[key]; ok {
			delete(c.Store.Caches, key)
			deleted++
		}
	}

	return []byte(fmt.Sprintf(":%d\r\n", deleted))
}

func (c *CommandImpl) Exists(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'exists' command")
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	count := 0
	now := time.Now().Unix()
	for _, key := range args {
		if obj, ok := c.Store.Caches[key]; ok {
			if obj.TTL > 0 && now-obj.CreatedAt > int64(obj.TTL.Seconds()) {
				continue
			}
			count++
		}
	}

	return []byte(fmt.Sprintf(":%d\r\n", count))
}

func (c *CommandImpl) Incr(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'incr' command")
	}

	key := args[0]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.STRING,
			Value:     "1",
			CreatedAt: time.Now().Unix(),
		}
		return []byte(":1\r\n")
	}

	if obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	val := obj.Value.(string)
	var num int64
	_, err := fmt.Sscanf(val, "%d", &num)
	if err != nil {
		return utils.ToRESPError("ERR value is not an integer or out of range")
	}

	num++
	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     fmt.Sprintf("%d", num),
		CreatedAt: obj.CreatedAt,
		TTL:       obj.TTL,
	}

	return []byte(fmt.Sprintf(":%d\r\n", num))
}

func (c *CommandImpl) Decr(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'decr' command")
	}

	key := args[0]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.STRING,
			Value:     "-1",
			CreatedAt: time.Now().Unix(),
		}
		return []byte(":-1\r\n")
	}

	if obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	val := obj.Value.(string)
	var num int64
	_, err := fmt.Sscanf(val, "%d", &num)
	if err != nil {
		return utils.ToRESPError("ERR value is not an integer or out of range")
	}

	num--
	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     fmt.Sprintf("%d", num),
		CreatedAt: obj.CreatedAt,
		TTL:       obj.TTL,
	}

	return []byte(fmt.Sprintf(":%d\r\n", num))
}

func (c *CommandImpl) IncrBy(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'incrby' command")
	}

	key := args[0]
	var increment int64
	_, err := fmt.Sscanf(args[1], "%d", &increment)
	if err != nil {
		return utils.ToRESPError("ERR value is not an integer or out of range")
	}

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.STRING,
			Value:     fmt.Sprintf("%d", increment),
			CreatedAt: time.Now().Unix(),
		}
		return []byte(fmt.Sprintf(":%d\r\n", increment))
	}

	if obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	val := obj.Value.(string)
	var num int64
	_, err = fmt.Sscanf(val, "%d", &num)
	if err != nil {
		return utils.ToRESPError("ERR value is not an integer or out of range")
	}

	num += increment
	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     fmt.Sprintf("%d", num),
		CreatedAt: obj.CreatedAt,
		TTL:       obj.TTL,
	}

	return []byte(fmt.Sprintf(":%d\r\n", num))
}

func (c *CommandImpl) DecrBy(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'decrby' command")
	}

	key := args[0]
	var decrement int64
	_, err := fmt.Sscanf(args[1], "%d", &decrement)
	if err != nil {
		return utils.ToRESPError("ERR value is not an integer or out of range")
	}

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.STRING,
			Value:     fmt.Sprintf("-%d", decrement),
			CreatedAt: time.Now().Unix(),
		}
		return []byte(fmt.Sprintf(":%d\r\n", -decrement))
	}

	if obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	val := obj.Value.(string)
	var num int64
	_, err = fmt.Sscanf(val, "%d", &num)
	if err != nil {
		return utils.ToRESPError("ERR value is not an integer or out of range")
	}

	num -= decrement
	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     fmt.Sprintf("%d", num),
		CreatedAt: obj.CreatedAt,
		TTL:       obj.TTL,
	}

	return []byte(fmt.Sprintf(":%d\r\n", num))
}

func (c *CommandImpl) Append(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'append' command")
	}

	key := args[0]
	value := args[1]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.STRING,
			Value:     value,
			CreatedAt: time.Now().Unix(),
		}
		return []byte(fmt.Sprintf(":%d\r\n", len(value)))
	}

	if obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	existing := obj.Value.(string)
	newValue := existing + value
	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     newValue,
		CreatedAt: obj.CreatedAt,
		TTL:       obj.TTL,
	}

	return []byte(fmt.Sprintf(":%d\r\n", len(newValue)))
}

func (c *CommandImpl) SetEX(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'setex' command")
	}

	key := args[0]
	var ttl time.Duration
	secs := 0
	fmt.Sscanf(args[1], "%d", &secs)
	ttl = time.Duration(secs) * time.Second
	value := args[2]

	c.Store.Lock()
	defer c.Store.Unlock()

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     value,
		TTL:       ttl,
		CreatedAt: time.Now().Unix(),
	}

	return []byte("+OK\r\n")
}

func (c *CommandImpl) SetNX(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'setnx' command")
	}

	key := args[0]
	value := args[1]

	c.Store.Lock()
	defer c.Store.Unlock()

	if _, ok := c.Store.Caches[key]; ok {
		return []byte(":0\r\n")
	}

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     value,
		CreatedAt: time.Now().Unix(),
	}

	return []byte(":1\r\n")
}

func (c *CommandImpl) PSetEX(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'psetex' command")
	}

	key := args[0]
	var ttl time.Duration
	ms := 0
	fmt.Sscanf(args[1], "%d", &ms)
	ttl = time.Duration(ms) * time.Millisecond
	value := args[2]

	c.Store.Lock()
	defer c.Store.Unlock()

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     value,
		TTL:       ttl,
		CreatedAt: time.Now().Unix(),
	}

	return []byte("+OK\r\n")
}

func (c *CommandImpl) MSet(args []string) []byte {
	if len(args) < 2 || len(args)%2 != 0 {
		return utils.ToRESPError("ERR wrong number of arguments for 'mset' command")
	}

	c.Store.Lock()
	defer c.Store.Unlock()

	for i := 0; i < len(args); i += 2 {
		key := args[i]
		value := args[i+1]
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.STRING,
			Value:     value,
			CreatedAt: time.Now().Unix(),
		}
	}

	return []byte("+OK\r\n")
}

func (c *CommandImpl) MGet(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'mget' command")
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	result := make([]interface{}, len(args))
	for i, key := range args {
		obj, ok := c.Store.Caches[key]
		if !ok {
			result[i] = nil
			continue
		}
		if obj.TTL > 0 && time.Now().Unix()-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			result[i] = nil
			continue
		}
		if obj.Type != store.STRING {
			result[i] = nil
			continue
		}
		result[i] = obj.Value.(string)
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) MSetNX(args []string) []byte {
	if len(args) < 2 || len(args)%2 != 0 {
		return utils.ToRESPError("ERR wrong number of arguments for 'msetnx' command")
	}

	c.Store.Lock()
	defer c.Store.Unlock()

	for i := 0; i < len(args); i += 2 {
		if _, ok := c.Store.Caches[args[i]]; ok {
			return []byte(":0\r\n")
		}
	}

	for i := 0; i < len(args); i += 2 {
		c.Store.Caches[args[i]] = store.CacheObject{
			Type:      store.STRING,
			Value:     args[i+1],
			CreatedAt: time.Now().Unix(),
		}
	}

	return []byte(":1\r\n")
}

func (c *CommandImpl) GetSet(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'getset' command")
	}

	key := args[0]
	value := args[1]

	c.Store.Lock()
	defer c.Store.Unlock()

	oldValue := ""
	if obj, ok := c.Store.Caches[key]; ok {
		if obj.Type != store.STRING {
			return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
		}
		oldValue = obj.Value.(string)
	}

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.STRING,
		Value:     value,
		CreatedAt: time.Now().Unix(),
	}

	if oldValue == "" {
		return []byte("$-1\r\n")
	}
	return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(oldValue), oldValue))
}

func (c *CommandImpl) Expire(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'expire' command")
	}

	key := args[0]
	secs := 0
	fmt.Sscanf(args[1], "%d", &secs)

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":0\r\n")
	}

	obj.TTL = time.Duration(secs) * time.Second
	obj.CreatedAt = time.Now().Unix()
	c.Store.Caches[key] = obj

	return []byte(":1\r\n")
}

func (c *CommandImpl) ExpireAt(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'expireat' command")
	}

	key := args[0]
	var timestamp int64
	fmt.Sscanf(args[1], "%d", &timestamp)

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":0\r\n")
	}

	remaining := timestamp - time.Now().Unix()
	if remaining <= 0 {
		delete(c.Store.Caches, key)
		return []byte(":1\r\n")
	}

	obj.TTL = time.Duration(remaining) * time.Second
	obj.CreatedAt = time.Now().Unix()
	c.Store.Caches[key] = obj

	return []byte(":1\r\n")
}

func (c *CommandImpl) Persist(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'persist' command")
	}

	key := args[0]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":0\r\n")
	}

	if obj.TTL == 0 {
		return []byte(":0\r\n")
	}

	obj.TTL = 0
	c.Store.Caches[key] = obj

	return []byte(":1\r\n")
}

func (c *CommandImpl) PExpire(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'pexpire' command")
	}

	key := args[0]
	ms := 0
	fmt.Sscanf(args[1], "%d", &ms)

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":0\r\n")
	}

	obj.TTL = time.Duration(ms) * time.Millisecond
	obj.CreatedAt = time.Now().Unix()
	c.Store.Caches[key] = obj

	return []byte(":1\r\n")
}

func (c *CommandImpl) PExpireAt(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'pexpireat' command")
	}

	key := args[0]
	var timestampMs int64
	fmt.Sscanf(args[1], "%d", &timestampMs)

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":0\r\n")
	}

	nowMs := time.Now().UnixMilli()
	remaining := timestampMs - nowMs
	if remaining <= 0 {
		delete(c.Store.Caches, key)
		return []byte(":1\r\n")
	}

	obj.TTL = time.Duration(remaining) * time.Millisecond
	obj.CreatedAt = time.Now().Unix()
	c.Store.Caches[key] = obj

	return []byte(":1\r\n")
}

func (c *CommandImpl) TTL(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'ttl' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":-2\r\n")
	}

	if obj.TTL == 0 {
		return []byte(":-1\r\n")
	}

	remaining := obj.CreatedAt + int64(obj.TTL.Seconds()) - time.Now().Unix()
	if remaining <= 0 {
		return []byte(":-2\r\n")
	}

	return []byte(fmt.Sprintf(":%d\r\n", remaining))
}

func (c *CommandImpl) PTTL(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'pttl' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":-2\r\n")
	}

	if obj.TTL == 0 {
		return []byte(":-1\r\n")
	}

	remainingMs := (obj.CreatedAt + int64(obj.TTL.Seconds()) - time.Now().Unix()) * 1000
	if remainingMs <= 0 {
		return []byte(":-2\r\n")
	}

	return []byte(fmt.Sprintf(":%d\r\n", remainingMs))
}

func (c *CommandImpl) Keys(args []string) []byte {
	pattern := "*"
	if len(args) > 0 {
		pattern = args[0]
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	keys := make([]string, 0)
	now := time.Now().Unix()
	for key, obj := range c.Store.Caches {
		if obj.TTL > 0 && now-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			continue
		}
		if pattern == "*" || matchGlobSimple(pattern, key) {
			keys = append(keys, key)
		}
	}

	return utils.MustEncodeRESP(keys)
}

func (c *CommandImpl) Rename(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'rename' command")
	}

	source := args[0]
	destination := args[1]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[source]
	if !ok {
		return utils.ToRESPError("ERR no such key")
	}

	c.Store.Caches[destination] = obj
	delete(c.Store.Caches, source)

	return []byte("+OK\r\n")
}

func (c *CommandImpl) RenameNX(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'renamenx' command")
	}

	source := args[0]
	destination := args[1]

	c.Store.Lock()
	defer c.Store.Unlock()

	if _, ok := c.Store.Caches[destination]; ok {
		return []byte(":0\r\n")
	}

	obj, ok := c.Store.Caches[source]
	if !ok {
		return utils.ToRESPError("ERR no such key")
	}

	c.Store.Caches[destination] = obj
	delete(c.Store.Caches, source)

	return []byte(":1\r\n")
}

func (c *CommandImpl) FlushAll(args []string) []byte {
	c.Store.Lock()
	defer c.Store.Unlock()
	c.Store.Caches = make(map[string]store.CacheObject)
	return []byte("+OK\r\n")
}

func (c *CommandImpl) FlushDB(args []string) []byte {
	c.Store.Lock()
	defer c.Store.Unlock()
	c.Store.Caches = make(map[string]store.CacheObject)
	return []byte("+OK\r\n")
}

func (c *CommandImpl) Strlen(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'strlen' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":0\r\n")
	}

	if obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	value := obj.Value.(string)
	return []byte(fmt.Sprintf(":%d\r\n", len(value)))
}

func (c *CommandImpl) Getrange(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'getrange' command")
	}

	key := args[0]
	var start, end int
	fmt.Sscanf(args[1], "%d", &start)
	fmt.Sscanf(args[2], "%d", &end)

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte("$-1\r\n")
	}

	if obj.Type != store.STRING {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	value := obj.Value.(string)
	strLen := len(value)

	if start < 0 {
		start = strLen + start
	}
	if end < 0 {
		end = strLen + end
	}
	if start < 0 {
		start = 0
	}
	if end >= strLen {
		end = strLen - 1
	}
	if start > end {
		return []byte("$-1\r\n")
	}

	result := value[start : end+1]
	return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(result), result))
}

func (c *CommandImpl) Type(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'type' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte("+none\r\n")
	}

	return []byte(fmt.Sprintf("+%s\r\n", obj.Type))
}

func (c *CommandImpl) DBSIZE(args []string) []byte {
	c.Store.RLock()
	defer c.Store.RUnlock()

	count := 0
	now := time.Now().Unix()
	for _, obj := range c.Store.Caches {
		if obj.TTL > 0 && now-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			continue
		}
		count++
	}

	return []byte(fmt.Sprintf(":%d\r\n", count))
}

func (c *CommandImpl) Auth(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'auth' command")
	}

	password := args[0]

	if c.ACL.RequireAuth(password) {
		return []byte("+OK\r\n")
	}

	return utils.ToRESPError("ERR invalid password")
}

func (c *CommandImpl) Client(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'client' command")
	}

	subcommand := strings.ToUpper(args[0])
	switch subcommand {
	case "LIST":
		return []byte("$-1\r\n")
	case "SETNAME":
		return []byte("+OK\r\n")
	case "GETNAME":
		return []byte("$-1\r\n")
	case "ID":
		return []byte(":0\r\n")
	default:
		return utils.ToRESPError("ERR unknown CLIENT subcommand")
	}
}

func (c *CommandImpl) Config(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'config' command")
	}

	subcommand := strings.ToUpper(args[0])
	key := strings.ToLower(args[1])

	switch subcommand {
	case "GET":
		result := []interface{}{
			key,
			"16",
		}
		return utils.MustEncodeRESP(result)
	case "SET":
		return []byte("+OK\r\n")
	case "RESETSTAT":
		return []byte("+OK\r\n")
	default:
		return utils.ToRESPError("ERR unknown CONFIG subcommand")
	}
}

func (c *CommandImpl) Info(args []string) []byte {
	info := "# Server\r\n" +
		"redis_version:7.0.0\r\n" +
		"redis_mode:standalone\r\n" +
		"os:Linux\r\n" +
		"tcp_port:6380\r\n" +
		"uptime_in_seconds:0\r\n" +
		"uptime_in_days:0\r\n" +
		"\r\n# Clients\r\n" +
		"connected_clients:1\r\n" +
		"blocked_clients:0\r\n" +
		"\r\n# Memory\r\n" +
		"used_memory:0\r\n" +
		"used_memory_human:0B\r\n" +
		"\r\n# Persistence\r\n" +
		"rdb_last_save_time:0\r\n" +
		"\r\n# Stats\r\n" +
		"total_connections_received:0\r\n" +
		"total_commands_processed:0\r\n"

	return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(info), info))
}

func (c *CommandImpl) Memory(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'memory' command")
	}

	subcommand := strings.ToUpper(args[0])
	switch subcommand {
	case "USAGE":
		return []byte(":0\r\n")
	case "DOCTOR":
		return []byte("$-1\r\n")
	case "STATS":
		return []byte("$-1\r\n")
	case "MALLOC-STATS":
		return []byte("$-1\r\n")
	default:
		return utils.ToRESPError("ERR unknown MEMORY subcommand")
	}
}

func (c *CommandImpl) Scan(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'scan' command")
	}

	cursor := args[0]
	count := 10
	pattern := "*"

	for i := 1; i < len(args); i++ {
		switch strings.ToUpper(args[i]) {
		case "COUNT":
			if i+1 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &count)
				i++
			}
		case "MATCH":
			if i+1 < len(args) {
				pattern = args[i+1]
				i++
			}
		}
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	keys := make([]string, 0)
	now := time.Now().Unix()
	for key, obj := range c.Store.Caches {
		if obj.TTL > 0 && now-obj.CreatedAt > int64(obj.TTL.Seconds()) {
			continue
		}
		if pattern == "*" || matchGlobSimple(pattern, key) {
			keys = append(keys, key)
		}
	}

	startIdx := 0
	if cursor != "" && cursor != "0" {
		for i, k := range keys {
			if k > cursor {
				startIdx = i
				break
			}
		}
	}

	endIdx := startIdx + count
	if endIdx > len(keys) {
		endIdx = len(keys)
	}

	result := keys[startIdx:endIdx]
	nextCursor := "0"
	if endIdx < len(keys) {
		nextCursor = keys[endIdx]
	}

	return utils.MustEncodeRESP([]interface{}{nextCursor, result})
}

func (c *CommandImpl) Command(args []string) []byte {
	return utils.MustEncodeRESP([]string{})
}

func matchGlobSimple(pattern, s string) bool {
	if pattern == "*" {
		return true
	}
	pi, si := 0, 0
	for pi < len(pattern) && si < len(s) {
		if pattern[pi] == '*' {
			pi++
			if pi >= len(pattern) {
				return true
			}
			for i := si; i <= len(s); i++ {
				if matchGlobSimple(pattern[pi:], s[i:]) {
					return true
				}
			}
			return false
		} else if pattern[pi] == '?' {
			pi++
			si++
		} else if pattern[pi] != s[si] {
			return false
		} else {
			pi++
			si++
		}
	}
	return pi == len(pattern) && si == len(s)
}

