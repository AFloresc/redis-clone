package command

import (
	"fmt"
	"strings"
	"time"

	"github.com/vesal-j/gocache/internal/store"
	"github.com/vesal-j/gocache/internal/utils"
)

func (c *CommandImpl) SAdd(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'sadd' command")
	}

	key := args[0]
	members := args[1:]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if ok && obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	var set map[string]bool
	if !ok {
		set = make(map[string]bool)
	} else {
		set = obj.Value.(map[string]bool)
	}

	added := 0
	for _, member := range members {
		if !set[member] {
			set[member] = true
			added++
		}
	}

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.SET,
		Value:     set,
		CreatedAt: time.Now().Unix(),
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%d", added))
}

func (c *CommandImpl) SMembers(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'smembers' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP([]string{})
	}

	if obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	set := obj.Value.(map[string]bool)
	members := make([]string, 0, len(set))
	for member := range set {
		members = append(members, member)
	}

	return utils.MustEncodeRESP(members)
}

func (c *CommandImpl) SIsMember(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'sismember' command")
	}

	key := args[0]
	member := args[1]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":0\r\n")
	}

	if obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	set := obj.Value.(map[string]bool)
	if set[member] {
		return []byte(":1\r\n")
	}
	return []byte(":0\r\n")
}

func (c *CommandImpl) SRem(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'srem' command")
	}

	key := args[0]
	members := args[1:]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":0\r\n")
	}

	if obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	set := obj.Value.(map[string]bool)
	removed := 0
	for _, member := range members {
		if set[member] {
			delete(set, member)
			removed++
		}
	}

	if len(set) == 0 {
		delete(c.Store.Caches, key)
	} else {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.SET,
			Value:     set,
			CreatedAt: obj.CreatedAt,
			TTL:       obj.TTL,
		}
	}

	return []byte(fmt.Sprintf(":%d\r\n", removed))
}

func (c *CommandImpl) SPop(args []string) []byte {
	if len(args) < 1 || len(args) > 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'spop' command")
	}

	key := args[0]
	count := 1
	if len(args) == 2 {
		fmt.Sscanf(args[1], "%d", &count)
	}

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte("$-1\r\n")
	}

	if obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	set := obj.Value.(map[string]bool)
	if count > len(set) {
		count = len(set)
	}

	popped := make([]string, 0, count)
	for member := range set {
		if len(popped) >= count {
			break
		}
		popped = append(popped, member)
		delete(set, member)
	}

	if len(set) == 0 {
		delete(c.Store.Caches, key)
	} else {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.SET,
			Value:     set,
			CreatedAt: obj.CreatedAt,
			TTL:       obj.TTL,
		}
	}

	if count == 1 && len(popped) == 1 {
		return utils.MustEncodeRESP(popped[0])
	}
	return utils.MustEncodeRESP(popped)
}

func (c *CommandImpl) SRandMember(args []string) []byte {
	if len(args) < 1 || len(args) > 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'srandmember' command")
	}

	key := args[0]
	count := 1
	if len(args) == 2 {
		fmt.Sscanf(args[1], "%d", &count)
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte("$-1\r\n")
	}

	if obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	set := obj.Value.(map[string]bool)
	members := make([]string, 0, len(set))
	for member := range set {
		members = append(members, member)
	}

	if count > len(members) {
		count = len(members)
	}

	result := make([]string, 0, count)
	for i := 0; i < count; i++ {
		idx := time.Now().UnixNano() % int64(len(members))
		result = append(result, members[idx])
	}

	if count == 1 && len(result) == 1 {
		return utils.MustEncodeRESP(result[0])
	}
	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) SCard(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'scard' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte(":0\r\n")
	}

	if obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	set := obj.Value.(map[string]bool)
	return []byte(fmt.Sprintf(":%d\r\n", len(set)))
}

func (c *CommandImpl) SDiff(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'sdiff' command")
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	key := args[0]
	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP([]string{})
	}

	if obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	baseSet := obj.Value.(map[string]bool)
	resultSet := make(map[string]bool)
	for member := range baseSet {
		resultSet[member] = true
	}

	for _, otherKey := range args[1:] {
		otherObj, ok := c.Store.Caches[otherKey]
		if !ok || otherObj.Type != store.SET {
			continue
		}
		otherSet := otherObj.Value.(map[string]bool)
		for member := range otherSet {
			delete(resultSet, member)
		}
	}

	result := make([]string, 0, len(resultSet))
	for member := range resultSet {
		result = append(result, member)
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) SDiffStore(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'sdiffstore' command")
	}

	destination := args[0]
	keys := args[1:]

	c.Store.Lock()
	defer c.Store.Unlock()

	resultSet := make(map[string]bool)

	for i, key := range keys {
		obj, ok := c.Store.Caches[key]
		if !ok || obj.Type != store.SET {
			if i == 0 {
				c.Store.Caches[destination] = store.CacheObject{
					Type:      store.SET,
					Value:     resultSet,
					CreatedAt: time.Now().Unix(),
				}
				return []byte(":0\r\n")
			}
			continue
		}

		set := obj.Value.(map[string]bool)
		if i == 0 {
			for member := range set {
				resultSet[member] = true
			}
		} else {
			for member := range set {
				delete(resultSet, member)
			}
		}
	}

	c.Store.Caches[destination] = store.CacheObject{
		Type:      store.SET,
		Value:     resultSet,
		CreatedAt: time.Now().Unix(),
	}

	return []byte(fmt.Sprintf(":%d\r\n", len(resultSet)))
}

func (c *CommandImpl) SInter(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'sinter' command")
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	key := args[0]
	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP([]string{})
	}

	if obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	baseSet := obj.Value.(map[string]bool)
	resultSet := make(map[string]bool)
	for member := range baseSet {
		resultSet[member] = true
	}

	for _, otherKey := range args[1:] {
		otherObj, ok := c.Store.Caches[otherKey]
		if !ok || otherObj.Type != store.SET {
			return utils.MustEncodeRESP([]string{})
		}
		otherSet := otherObj.Value.(map[string]bool)
		for member := range resultSet {
			if !otherSet[member] {
				delete(resultSet, member)
			}
		}
	}

	result := make([]string, 0, len(resultSet))
	for member := range resultSet {
		result = append(result, member)
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) SInterStore(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'sinterstore' command")
	}

	destination := args[0]
	keys := args[1:]

	c.Store.Lock()
	defer c.Store.Unlock()

	resultSet := make(map[string]bool)

	for i, key := range keys {
		obj, ok := c.Store.Caches[key]
		if !ok || obj.Type != store.SET {
			return []byte(":0\r\n")
		}

		set := obj.Value.(map[string]bool)
		if i == 0 {
			for member := range set {
				resultSet[member] = true
			}
		} else {
			for member := range resultSet {
				if !set[member] {
					delete(resultSet, member)
				}
			}
		}
	}

	c.Store.Caches[destination] = store.CacheObject{
		Type:      store.SET,
		Value:     resultSet,
		CreatedAt: time.Now().Unix(),
	}

	return []byte(fmt.Sprintf(":%d\r\n", len(resultSet)))
}

func (c *CommandImpl) SUnion(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'sunion' command")
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	resultSet := make(map[string]bool)

	for _, key := range args {
		obj, ok := c.Store.Caches[key]
		if !ok || obj.Type != store.SET {
			continue
		}
		set := obj.Value.(map[string]bool)
		for member := range set {
			resultSet[member] = true
		}
	}

	result := make([]string, 0, len(resultSet))
	for member := range resultSet {
		result = append(result, member)
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) SUnionStore(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'sunionstore' command")
	}

	destination := args[0]
	keys := args[1:]

	c.Store.Lock()
	defer c.Store.Unlock()

	resultSet := make(map[string]bool)

	for _, key := range keys {
		obj, ok := c.Store.Caches[key]
		if !ok || obj.Type != store.SET {
			continue
		}
		set := obj.Value.(map[string]bool)
		for member := range set {
			resultSet[member] = true
		}
	}

	c.Store.Caches[destination] = store.CacheObject{
		Type:      store.SET,
		Value:     resultSet,
		CreatedAt: time.Now().Unix(),
	}

	return []byte(fmt.Sprintf(":%d\r\n", len(resultSet)))
}

func (c *CommandImpl) SMove(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'smove' command")
	}

	source := args[0]
	destination := args[1]
	member := args[2]

	c.Store.Lock()
	defer c.Store.Unlock()

	sourceObj, ok := c.Store.Caches[source]
	if !ok || sourceObj.Type != store.SET {
		return []byte(":0\r\n")
	}

	sourceSet := sourceObj.Value.(map[string]bool)
	if !sourceSet[member] {
		return []byte(":0\r\n")
	}

	delete(sourceSet, member)

	var destSet map[string]bool
	destObj, ok := c.Store.Caches[destination]
	if ok {
		if destObj.Type != store.SET {
			return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
		}
		destSet = destObj.Value.(map[string]bool)
	} else {
		destSet = make(map[string]bool)
	}

	destSet[member] = true

	if len(sourceSet) == 0 {
		delete(c.Store.Caches, source)
	} else {
		c.Store.Caches[source] = store.CacheObject{
			Type:      store.SET,
			Value:     sourceSet,
			CreatedAt: sourceObj.CreatedAt,
			TTL:       sourceObj.TTL,
		}
	}

	c.Store.Caches[destination] = store.CacheObject{
		Type:      store.SET,
		Value:     destSet,
		CreatedAt: time.Now().Unix(),
	}

	return []byte(":1\r\n")
}

func (c *CommandImpl) SMIsMember(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'smismember' command")
	}

	key := args[0]
	members := args[1:]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		result := make([]interface{}, len(members))
		for i := range result {
			result[i] = 0
		}
		return utils.MustEncodeRESP(result)
	}

	if obj.Type != store.SET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	set := obj.Value.(map[string]bool)
	result := make([]interface{}, len(members))
	for i, member := range members {
		if set[member] {
			result[i] = 1
		} else {
			result[i] = 0
		}
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) SScan(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'sscan' command")
	}

	key := args[0]
	cursor := args[1]
	count := 10
	pattern := "*"

	for i := 2; i < len(args); i++ {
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

	obj, ok := c.Store.Caches[key]
	if !ok || obj.Type != store.SET {
		return utils.MustEncodeRESP([]interface{}{"0", []string{}})
	}

	set := obj.Value.(map[string]bool)
	members := make([]string, 0, len(set))
	for member := range set {
		if pattern == "*" || matchGlobSimple(pattern, member) {
			members = append(members, member)
		}
	}

	startIdx := 0
	if cursor != "" && cursor != "0" {
		for i, m := range members {
			if m > cursor {
				startIdx = i
				break
			}
		}
	}

	endIdx := startIdx + count
	if endIdx > len(members) {
		endIdx = len(members)
	}

	result := members[startIdx:endIdx]
	nextCursor := "0"
	if endIdx < len(members) {
		nextCursor = members[endIdx]
	}

	return utils.MustEncodeRESP([]interface{}{nextCursor, result})
}
