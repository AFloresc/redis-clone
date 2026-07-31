package command

import (
	"fmt"
	"strings"

	"github.com/vesal-j/gocache/internal/utils"
)

func (c *CommandImpl) Multi(args []string) []byte {
	if len(args) != 0 {
		return utils.ToRESPError("ERR wrong number of arguments for 'multi' command")
	}

	clientID := c.getClientID()
	return c.TxManager.MULTI(clientID)
}

func (c *CommandImpl) Exec(args []string) []byte {
	if len(args) != 0 {
		return utils.ToRESPError("ERR wrong number of arguments for 'exec' command")
	}

	clientID := c.getClientID()
	return c.TxManager.EXEC(clientID, c.executeQueuedCommands)
}

func (c *CommandImpl) Discard(args []string) []byte {
	if len(args) != 0 {
		return utils.ToRESPError("ERR wrong number of arguments for 'discard' command")
	}

	clientID := c.getClientID()
	return c.TxManager.DISCARD(clientID)
}

func (c *CommandImpl) Watch(args []string) []byte {
	if len(args) < 1 {
		return utils.ToRESPError("ERR wrong number of arguments for 'watch' command")
	}

	clientID := c.getClientID()
	return c.TxManager.WATCH(clientID, args, c.Store)
}

func (c *CommandImpl) Unwatch(args []string) []byte {
	if len(args) != 0 {
		return utils.ToRESPError("ERR wrong number of arguments for 'unwatch' command")
	}

	clientID := c.getClientID()
	return c.TxManager.UNWATCH(clientID)
}

type queuedCmd struct {
	Command string
	Args    []string
}

func (c *CommandImpl) executeQueuedCommands(queue []interface{}) []interface{} {
	var cmds []queuedCmd
	for _, item := range queue {
		if cmd, ok := item.(queuedCmd); ok {
			cmds = append(cmds, cmd)
		}
	}

	results := make([]interface{}, len(cmds))
	for i, cmd := range cmds {
		results[i] = c.executeCommand(cmd.Command, cmd.Args)
	}
	return results
}

func (c *CommandImpl) executeCommand(cmd string, args []string) []byte {
	switch strings.ToUpper(cmd) {
	case "SET":
		return c.Set(args)
	case "GET":
		return c.Get(args)
	case "DEL":
		return c.Del(args)
	case "EXISTS":
		return c.Exists(args)
	case "INCR":
		return c.Incr(args)
	case "DECR":
		return c.Decr(args)
	case "INCRBY":
		return c.IncrBy(args)
	case "DECRBY":
		return c.DecrBy(args)
	case "APPEND":
		return c.Append(args)
	case "MSET":
		return c.MSet(args)
	case "MGET":
		return c.MGet(args)
	case "HSET":
		return c.HSet(args)
	case "HGET":
		return c.HGet(args)
	case "HDEL":
		return c.HDel(args)
	case "HGETALL":
		return c.HGetAll(args)
	case "LPUSH":
		return c.LPush(args)
	case "RPUSH":
		return c.RPush(args)
	case "LPOP":
		return c.LPop(args)
	case "RPOP":
		return c.RPop(args)
	case "SADD":
		return c.SAdd(args)
	case "SREM":
		return c.SRem(args)
	case "SMEMBERS":
		return c.SMembers(args)
	case "ZADD":
		return c.ZAdd(args)
	case "ZREM":
		return c.ZRem(args)
	case "ZSCORE":
		return c.ZScore(args)
	case "EXPIRE":
		return c.Expire(args)
	case "TTL":
		return c.TTL(args)
	default:
		return utils.ToRESPError("ERR unknown command in transaction")
	}
}

func (c *CommandImpl) getClientID() string {
	return fmt.Sprintf("client-%d", 0)
}

