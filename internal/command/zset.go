package command

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/vesal-j/gocache/internal/store"
	"github.com/vesal-j/gocache/internal/utils"
)

func (c *CommandImpl) ZAdd(args []string) []byte {
	if len(args) < 3 || len(args)%2 == 0 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zadd' command")
	}

	key := args[0]
	members := args[1:]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if ok && obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	var zset map[string]float64
	if !ok {
		zset = make(map[string]float64)
	} else {
		zset = obj.Value.(map[string]float64)
	}

	added := 0
	for i := 0; i < len(members); i += 2 {
		var score float64
		_, err := fmt.Sscanf(members[i], "%f", &score)
		if err != nil {
			return utils.ToRESPError("ERR value is not a valid float")
		}
		member := members[i+1]
		if _, exists := zset[member]; !exists {
			added++
		}
		zset[member] = score
	}

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.ZSET,
		Value:     zset,
		CreatedAt: time.Now().Unix(),
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%d", added))
}

func (c *CommandImpl) ZScore(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zscore' command")
	}

	key := args[0]
	member := args[1]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte("$-1\r\n")
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	score, ok := zset[member]
	if !ok {
		return []byte("$-1\r\n")
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%g", score))
}

func (c *CommandImpl) ZRank(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zrank' command")
	}

	key := args[0]
	member := args[1]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte("$-1\r\n")
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	sorted := sortedMembers(zset)

	for i, m := range sorted {
		if m == member {
			return utils.MustEncodeRESP(fmt.Sprintf("%d", i))
		}
	}

	return []byte("$-1\r\n")
}

func (c *CommandImpl) ZRevRank(args []string) []byte {
	if len(args) != 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zrevrank' command")
	}

	key := args[0]
	member := args[1]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return []byte("$-1\r\n")
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	sorted := sortedMembersRev(zset)

	for i, m := range sorted {
		if m == member {
			return utils.MustEncodeRESP(fmt.Sprintf("%d", i))
		}
	}

	return []byte("$-1\r\n")
}

func (c *CommandImpl) ZRange(args []string) []byte {
	if len(args) < 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zrange' command")
	}

	key := args[0]
	var start, stop int
	fmt.Sscanf(args[1], "%d", &start)
	fmt.Sscanf(args[2], "%d", &stop)

	withScores := false
	for i := 3; i < len(args); i++ {
		if strings.ToUpper(args[i]) == "WITHSCORES" {
			withScores = true
		}
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP([]string{})
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	sorted := sortedMembers(zset)

	start, stop = normalizeRange(start, stop, len(sorted))
	if start >= stop {
		return utils.MustEncodeRESP([]string{})
	}

	if withScores {
		result := make([]interface{}, 0, (stop-start)*2)
		for i := start; i < stop; i++ {
			result = append(result, sorted[i])
			result = append(result, fmt.Sprintf("%g", zset[sorted[i]]))
		}
		return utils.MustEncodeRESP(result)
	}

	result := make([]string, stop-start)
	for i := start; i < stop; i++ {
		result[i-start] = sorted[i]
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) ZRevRange(args []string) []byte {
	if len(args) < 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zrevrange' command")
	}

	key := args[0]
	var start, stop int
	fmt.Sscanf(args[1], "%d", &start)
	fmt.Sscanf(args[2], "%d", &stop)

	withScores := false
	for i := 3; i < len(args); i++ {
		if strings.ToUpper(args[i]) == "WITHSCORES" {
			withScores = true
		}
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP([]string{})
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	sorted := sortedMembersRev(zset)

	start, stop = normalizeRange(start, stop, len(sorted))
	if start >= stop {
		return utils.MustEncodeRESP([]string{})
	}

	if withScores {
		result := make([]interface{}, 0, (stop-start)*2)
		for i := start; i < stop; i++ {
			result = append(result, sorted[i])
			result = append(result, fmt.Sprintf("%g", zset[sorted[i]]))
		}
		return utils.MustEncodeRESP(result)
	}

	result := make([]string, stop-start)
	for i := start; i < stop; i++ {
		result[i-start] = sorted[i]
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) ZRangeByScore(args []string) []byte {
	if len(args) < 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zrangebyscore' command")
	}

	key := args[0]
	minScore := parseScoreBoundary(args[1])
	maxScore := parseScoreBoundary(args[2])

	withScores := false
	limit := -1
	offset := 0

	for i := 3; i < len(args); i++ {
		switch strings.ToUpper(args[i]) {
		case "WITHSCORES":
			withScores = true
		case "LIMIT":
			if i+2 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &offset)
				fmt.Sscanf(args[i+2], "%d", &limit)
				i += 2
			}
		}
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP([]string{})
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)

	type memberScore struct {
		member string
		score  float64
	}

	var items []memberScore
	for member, score := range zset {
		if score >= minScore && score <= maxScore {
			items = append(items, memberScore{member, score})
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].score == items[j].score {
			return items[i].member < items[j].member
		}
		return items[i].score < items[j].score
	})

	if offset > 0 && offset < len(items) {
		items = items[offset:]
	} else if offset >= len(items) {
		items = nil
	}

	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}

	if withScores {
		result := make([]interface{}, 0, len(items)*2)
		for _, item := range items {
			result = append(result, item.member)
			result = append(result, fmt.Sprintf("%g", item.score))
		}
		return utils.MustEncodeRESP(result)
	}

	result := make([]string, len(items))
	for i, item := range items {
		result[i] = item.member
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) ZRem(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zrem' command")
	}

	key := args[0]
	members := args[1:]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP(fmt.Sprintf("%d", 0))
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	removed := 0
	for _, member := range members {
		if _, exists := zset[member]; exists {
			delete(zset, member)
			removed++
		}
	}

	if len(zset) == 0 {
		delete(c.Store.Caches, key)
	} else {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.ZSET,
			Value:     zset,
			CreatedAt: obj.CreatedAt,
			TTL:       obj.TTL,
		}
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%d", removed))
}

func (c *CommandImpl) ZCard(args []string) []byte {
	if len(args) != 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zcard' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP(fmt.Sprintf("%d", 0))
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	return utils.MustEncodeRESP(fmt.Sprintf("%d", len(zset)))
}

func (c *CommandImpl) ZCount(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zcount' command")
	}

	key := args[0]
	minScore := parseScoreBoundary(args[1])
	maxScore := parseScoreBoundary(args[2])

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP(fmt.Sprintf("%d", 0))
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	count := 0
	for _, score := range zset {
		if score >= minScore && score <= maxScore {
			count++
		}
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%d", count))
}

func (c *CommandImpl) ZIncrBy(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zincrby' command")
	}

	key := args[0]
	var increment float64
	fmt.Sscanf(args[1], "%f", &increment)
	member := args[2]

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if ok && obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	var zset map[string]float64
	if !ok {
		zset = make(map[string]float64)
	} else {
		zset = obj.Value.(map[string]float64)
	}

	zset[member] += increment

	c.Store.Caches[key] = store.CacheObject{
		Type:      store.ZSET,
		Value:     zset,
		CreatedAt: time.Now().Unix(),
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%g", zset[member]))
}

func (c *CommandImpl) ZScoreRange(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zrangebyscore' command")
	}
	return c.ZRangeByScore(args)
}

func (c *CommandImpl) ZRevRangeByScore(args []string) []byte {
	if len(args) < 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zrevrangebyscore' command")
	}

	key := args[0]
	minScore := parseScoreBoundary(args[1])
	maxScore := parseScoreBoundary(args[2])

	withScores := false
	limit := -1
	offset := 0

	for i := 3; i < len(args); i++ {
		switch strings.ToUpper(args[i]) {
		case "WITHSCORES":
			withScores = true
		case "LIMIT":
			if i+2 < len(args) {
				fmt.Sscanf(args[i+1], "%d", &offset)
				fmt.Sscanf(args[i+2], "%d", &limit)
				i += 2
			}
		}
	}

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP([]string{})
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)

	type memberScore struct {
		member string
		score  float64
	}

	var items []memberScore
	for member, score := range zset {
		if score >= minScore && score <= maxScore {
			items = append(items, memberScore{member, score})
		}
	}

	sort.Slice(items, func(i, j int) bool {
		if items[i].score == items[j].score {
			return items[i].member > items[j].member
		}
		return items[i].score > items[j].score
	})

	if offset > 0 && offset < len(items) {
		items = items[offset:]
	} else if offset >= len(items) {
		items = nil
	}

	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}

	if withScores {
		result := make([]interface{}, 0, len(items)*2)
		for _, item := range items {
			result = append(result, item.member)
			result = append(result, fmt.Sprintf("%g", item.score))
		}
		return utils.MustEncodeRESP(result)
	}

	result := make([]string, len(items))
	for i, item := range items {
		result[i] = item.member
	}

	return utils.MustEncodeRESP(result)
}

func (c *CommandImpl) ZRemRangeByRank(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zremrangebyrank' command")
	}

	key := args[0]
	var start, stop int
	fmt.Sscanf(args[1], "%d", &start)
	fmt.Sscanf(args[2], "%d", &stop)

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP(fmt.Sprintf("%d", 0))
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	sorted := sortedMembers(zset)

	start, stop = normalizeRange(start, stop, len(sorted))
	if start >= stop {
		return utils.MustEncodeRESP(fmt.Sprintf("%d", 0))
	}

	removed := 0
	for i := start; i < stop && i < len(sorted); i++ {
		delete(zset, sorted[i])
		removed++
	}

	if len(zset) == 0 {
		delete(c.Store.Caches, key)
	} else {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.ZSET,
			Value:     zset,
			CreatedAt: obj.CreatedAt,
			TTL:       obj.TTL,
		}
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%d", removed))
}

func (c *CommandImpl) ZRemRangeByScore(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zremrangebyscore' command")
	}

	key := args[0]
	minScore := parseScoreBoundary(args[1])
	maxScore := parseScoreBoundary(args[2])

	c.Store.Lock()
	defer c.Store.Unlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP(fmt.Sprintf("%d", 0))
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	removed := 0
	for member, score := range zset {
		if score >= minScore && score <= maxScore {
			delete(zset, member)
			removed++
		}
	}

	if len(zset) == 0 {
		delete(c.Store.Caches, key)
	} else {
		c.Store.Caches[key] = store.CacheObject{
			Type:      store.ZSET,
			Value:     zset,
			CreatedAt: obj.CreatedAt,
			TTL:       obj.TTL,
		}
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%d", removed))
}

func (c *CommandImpl) ZRangeStore(args []string) []byte {
	if len(args) < 4 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zrangestore' command")
	}

	dst := args[0]
	src := args[1]
	var start, stop int
	fmt.Sscanf(args[2], "%d", &start)
	fmt.Sscanf(args[3], "%d", &stop)

	c.Store.Lock()
	defer c.Store.Unlock()

	srcObj, ok := c.Store.Caches[src]
	if !ok || srcObj.Type != store.ZSET {
		c.Store.Caches[dst] = store.CacheObject{
			Type:  store.ZSET,
			Value: make(map[string]float64),
		}
		return utils.MustEncodeRESP(fmt.Sprintf("%d", 0))
	}

	srcZset := srcObj.Value.(map[string]float64)
	sorted := sortedMembers(srcZset)

	start, stop = normalizeRange(start, stop, len(sorted))
	if start >= stop {
		c.Store.Caches[dst] = store.CacheObject{
			Type:  store.ZSET,
			Value: make(map[string]float64),
		}
		return utils.MustEncodeRESP(fmt.Sprintf("%d", 0))
	}

	dstZset := make(map[string]float64)
	for i := start; i < stop && i < len(sorted); i++ {
		dstZset[sorted[i]] = srcZset[sorted[i]]
	}

	c.Store.Caches[dst] = store.CacheObject{
		Type:      store.ZSET,
		Value:     dstZset,
		CreatedAt: time.Now().Unix(),
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%d", len(dstZset)))
}

func (c *CommandImpl) ZLexCount(args []string) []byte {
	if len(args) != 3 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zlexcount' command")
	}

	key := args[0]

	c.Store.RLock()
	defer c.Store.RUnlock()

	obj, ok := c.Store.Caches[key]
	if !ok {
		return utils.MustEncodeRESP(fmt.Sprintf("%d", 0))
	}

	if obj.Type != store.ZSET {
		return utils.ToRESPError("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	zset := obj.Value.(map[string]float64)
	sorted := sortedMembers(zset)

	min := args[1]
	max := args[2]

	count := 0
	for _, member := range sorted {
		if compareLex(min, member) && compareLexMax(member, max) {
			count++
		}
	}

	return utils.MustEncodeRESP(fmt.Sprintf("%d", count))
}

func (c *CommandImpl) ZScan(args []string) []byte {
	if len(args) < 2 {
		return utils.ToRESPError("ERR wrong number of arguments for 'zscan' command")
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
	if !ok || obj.Type != store.ZSET {
		return utils.MustEncodeRESP([]interface{}{"0", []string{}})
	}

	zset := obj.Value.(map[string]float64)
	sorted := sortedMembers(zset)

	startIdx := 0
	if cursor != "" {
		for i, m := range sorted {
			if m > cursor {
				startIdx = i
				break
			}
		}
	}

	endIdx := startIdx + count
	if endIdx > len(sorted) {
		endIdx = len(sorted)
	}

	result := make([]interface{}, 0, (endIdx-startIdx)*2)
	for i := startIdx; i < endIdx; i++ {
		member := sorted[i]
		if pattern == "*" || matchGlobSimple(pattern, member) {
			result = append(result, member)
			result = append(result, fmt.Sprintf("%g", zset[member]))
		}
	}

	nextCursor := "0"
	if endIdx < len(sorted) {
		nextCursor = sorted[endIdx]
	}

	return utils.MustEncodeRESP([]interface{}{nextCursor, result})
}

func sortedMembers(zset map[string]float64) []string {
	members := make([]string, 0, len(zset))
	for m := range zset {
		members = append(members, m)
	}
	sort.Slice(members, func(i, j int) bool {
		if zset[members[i]] == zset[members[j]] {
			return members[i] < members[j]
		}
		return zset[members[i]] < zset[members[j]]
	})
	return members
}

func sortedMembersRev(zset map[string]float64) []string {
	members := make([]string, 0, len(zset))
	for m := range zset {
		members = append(members, m)
	}
	sort.Slice(members, func(i, j int) bool {
		if zset[members[i]] == zset[members[j]] {
			return members[i] > members[j]
		}
		return zset[members[i]] > zset[members[j]]
	})
	return members
}

func normalizeRange(start, stop, len int) (int, int) {
	if start < 0 {
		start = len + start
	}
	if stop < 0 {
		stop = len + stop
	}
	if start < 0 {
		start = 0
	}
	stop++
	if stop > len {
		stop = len
	}
	return start, stop
}

func parseScoreBoundary(s string) float64 {
	var score float64
	s = strings.TrimPrefix(s, "(")
	fmt.Sscanf(s, "%f", &score)
	return score
}

func compareLex(pattern, member string) bool {
	if pattern == "-" {
		return true
	}
	if pattern == "+" {
		return false
	}
	if strings.HasPrefix(pattern, "(") {
		return member > pattern[1:]
	}
	if strings.HasPrefix(pattern, "[") {
		return member >= pattern[1:len(pattern)-1]
	}
	return member >= pattern
}

func compareLexMax(member, pattern string) bool {
	if pattern == "+" {
		return true
	}
	if pattern == "-" {
		return false
	}
	if strings.HasPrefix(pattern, "(") {
		return member < pattern[1:]
	}
	if strings.HasPrefix(pattern, "[") {
		return member <= pattern[1:len(pattern)-1]
	}
	return member <= pattern
}

