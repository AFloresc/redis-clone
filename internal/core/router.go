package core

import (
	"fmt"
	"net"
	"strings"

	"github.com/vesal-j/gocache/internal/command"
	"github.com/vesal-j/gocache/internal/store"
)

type Router struct {
	Store      *store.Store
	Command    *command.CommandImpl
	CommandMap map[string]func([]string) []byte
	EventLoop  chan Event
}

type Event struct {
	Command string
	Args    []string
	Conn    *net.Conn
}

func NewRouter(store *store.Store, cmd *command.CommandImpl) *Router {
	router := &Router{
		Store:     store,
		Command:   cmd,
		EventLoop: make(chan Event, 1000),
	}

	router.CommandMap = map[string]func([]string) []byte{
		"ping":         cmd.Ping,
		"get":          cmd.Get,
		"set":          cmd.Set,
		"client":       cmd.Client,
		"info":         cmd.Info,
		"auth":         cmd.Auth,
		"exists":       cmd.Exists,
		"ttl":          cmd.TTL,
		"type":         cmd.Type,
		"dbsize":       cmd.DBSIZE,
		"memory":       cmd.Memory,
		"scan":         cmd.Scan,
		"config":       cmd.Config,
		"strlen":       cmd.Strlen,
		"getrange":     cmd.Getrange,
		"command":      cmd.Command,
		"del":          cmd.Del,
		"incr":         cmd.Incr,
		"decr":         cmd.Decr,
		"incrby":       cmd.IncrBy,
		"decrby":       cmd.DecrBy,
		"append":       cmd.Append,
		"setex":        cmd.SetEX,
		"setnx":        cmd.SetNX,
		"psetex":       cmd.PSetEX,
		"mset":         cmd.MSet,
		"mget":         cmd.MGet,
		"msetnx":       cmd.MSetNX,
		"getset":       cmd.GetSet,
		"expire":       cmd.Expire,
		"expireat":     cmd.ExpireAt,
		"persist":      cmd.Persist,
		"pexpire":      cmd.PExpire,
		"pexpireat":    cmd.PExpireAt,
		"keys":         cmd.Keys,
		"rename":       cmd.Rename,
		"renamenx":     cmd.RenameNX,
		"flushall":     cmd.FlushAll,
		"flushdb":      cmd.FlushDB,

		// Hash commands
		"hget":         cmd.HGet,
		"hset":         cmd.HSet,
		"hgetall":      cmd.HGetAll,
		"hlen":         cmd.HLen,
		"hscan":        cmd.HScan,
		"hdel":         cmd.HDel,
		"hmget":        cmd.HMGet,
		"hmset":        cmd.HMSet,
		"hkeys":        cmd.HKeys,
		"hexists":      cmd.HExists,
		"hincrby":      cmd.HIncrBy,
		"hincrbyfloat": cmd.HIncrByFloat,
		"hvals":        cmd.HVals,

		// List commands
		"lpush":   cmd.LPush,
		"rpush":   cmd.RPush,
		"lpop":    cmd.LPop,
		"rpop":    cmd.RPop,
		"lrange":  cmd.LRange,
		"llen":    cmd.LLen,
		"lindex":  cmd.LIndex,
		"lset":    cmd.LSet,
		"ltrim":   cmd.LTrim,
		"lrem":    cmd.LRem,
		"prpop":   cmd.PrPop,
		"blpop":   cmd.BLPop,

		// Set commands
		"sadd":        cmd.SAdd,
		"smembers":    cmd.SMembers,
		"sismember":   cmd.SIsMember,
		"srem":        cmd.SRem,
		"spop":        cmd.SPop,
		"srandmember": cmd.SRandMember,
		"scard":       cmd.SCard,
		"sdiff":       cmd.SDiff,
		"sdiffstore":  cmd.SDiffStore,
		"sinter":      cmd.SInter,
		"sinterstore": cmd.SInterStore,
		"sunion":      cmd.SUnion,
		"sunionstore": cmd.SUnionStore,
		"smove":       cmd.SMove,
		"smismember":  cmd.SMIsMember,
		"sscan":       cmd.SScan,

		// Sorted Set commands
		"zadd":            cmd.ZAdd,
		"zscore":          cmd.ZScore,
		"zrank":           cmd.ZRank,
		"zrevrank":        cmd.ZRevRank,
		"zrange":          cmd.ZRange,
		"zrevrange":       cmd.ZRevRange,
		"zrangebyscore":   cmd.ZRangeByScore,
		"zrevrangebyscore": cmd.ZRevRangeByScore,
		"zrem":            cmd.ZRem,
		"zcard":           cmd.ZCard,
		"zcount":          cmd.ZCount,
		"zincrby":         cmd.ZIncrBy,
		"zremrangebyrank":  cmd.ZRemRangeByRank,
		"zremrangebyscore": cmd.ZRemRangeByScore,
		"zrangestore":     cmd.ZRangeStore,
		"zlexcount":       cmd.ZLexCount,
		"zscan":           cmd.ZScan,

		// Transaction commands
		"multi":   cmd.Multi,
		"exec":    cmd.Exec,
		"discard": cmd.Discard,
		"watch":   cmd.Watch,
		"unwatch": cmd.Unwatch,

		// Pub/Sub commands
		"publish":       cmd.Publish,
		"subscribe":     cmd.Subscribe,
		"unsubscribe":   cmd.Unsubscribe,
		"psubscribe":    cmd.PSubscribe,
		"punsubscribe":  cmd.PUnsubscribe,
		"pubsub":        cmd.PubSubInfo,

		// GEO commands
		"geoadd":          cmd.GeoAdd,
		"geopos":          cmd.GeoPos,
		"geodist":         cmd.GeoDist,
		"geosearch":       cmd.GeoSearch,
		"georadius":       cmd.GeoRadius,
		"georadiusbymember": cmd.GeoRadiusByMember,
		"geohash":         cmd.GeoHash,

		// HyperLogLog commands
		"pfadd":   cmd.PFAdd,
		"pfcount": cmd.PFCount,
		"pfmerge": cmd.PFMerge,

		// Bitmap commands
		"setbit":  cmd.SetBit,
		"getbit":  cmd.GetBit,
		"bitcount": cmd.BitCount,
		"bitpos":  cmd.BitPos,
		"bitop":   cmd.BitOp,

		// String bit commands
		"pttl": cmd.PTTL,
	}

	return router
}

func (r *Router) Handle(command string, args []string) []byte {
	command = strings.TrimSpace(strings.ToLower(command))

	if command == "" {
		return []byte("-ERR empty command\r\n")
	}

	commandFunc, exists := r.CommandMap[command]
	if !exists {
		return []byte(fmt.Sprintf("-ERR unknown command '%s'\r\n", command))
	}

	return commandFunc(args)
}
