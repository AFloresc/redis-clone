package command

import (
	"github.com/vesal-j/gocache/internal/acl"
	"github.com/vesal-j/gocache/internal/pubsub"
	"github.com/vesal-j/gocache/internal/store"
	"github.com/vesal-j/gocache/internal/transaction"
	"net"
)

type Command interface {
	// String commands
	Auth(args []string) []byte
	Client(args []string) []byte
	Config(args []string) []byte
	DBSIZE(args []string) []byte
	Exists(args []string) []byte
	Get(args []string) []byte
	Info(args []string) []byte
	Memory(args []string) []byte
	Ping(args []string) []byte
	Scan(args []string) []byte
	Set(args []string) []byte
	TTL(args []string) []byte
	Type(args []string) []byte
	Strlen(args []string) []byte
	Getrange(args []string) []byte
	Command(args []string) []byte
	Del(args []string) []byte
	Incr(args []string) []byte
	IncrBy(args []string) []byte
	Decr(args []string) []byte
	DecrBy(args []string) []byte
	Append(args []string) []byte
	SetEX(args []string) []byte
	SetNX(args []string) []byte
	PSetEX(args []string) []byte
	MSet(args []string) []byte
	MGet(args []string) []byte
	MSetNX(args []string) []byte
	GetSet(args []string) []byte
	Expire(args []string) []byte
	ExpireAt(args []string) []byte
	Persist(args []string) []byte
	PExpire(args []string) []byte
	PExpireAt(args []string) []byte
	Keys(args []string) []byte
	Rename(args []string) []byte
	RenameNX(args []string) []byte
	FlushAll(args []string) []byte
	FlushDB(args []string) []byte

	// Hash commands
	HGet(args []string) []byte
	HSet(args []string) []byte
	HGetAll(args []string) []byte
	HLen(args []string) []byte
	HScan(args []string) []byte
	HDel(args []string) []byte
	HMGet(args []string) []byte
	HMSet(args []string) []byte
	HKeys(args []string) []byte
	HExists(args []string) []byte
	HIncrBy(args []string) []byte
	HIncrByFloat(args []string) []byte
	HVals(args []string) []byte

	// List commands
	LPush(args []string) []byte
	RPush(args []string) []byte
	LPop(args []string) []byte
	RPop(args []string) []byte
	LRange(args []string) []byte
	LLen(args []string) []byte
	LIndex(args []string) []byte
	LSet(args []string) []byte
	LTrim(args []string) []byte
	LRem(args []string) []byte
	PrPop(args []string) []byte
	BLPop(args []string) []byte

	// Set commands
	SAdd(args []string) []byte
	SMembers(args []string) []byte
	SIsMember(args []string) []byte
	SRem(args []string) []byte
	SPop(args []string) []byte
	SRandMember(args []string) []byte
	SCard(args []string) []byte
	SDiff(args []string) []byte
	SDiffStore(args []string) []byte
	SInter(args []string) []byte
	SInterStore(args []string) []byte
	SUnion(args []string) []byte
	SUnionStore(args []string) []byte
	SMove(args []string) []byte
	SMIsMember(args []string) []byte
	SScan(args []string) []byte

	// Sorted Set commands
	ZAdd(args []string) []byte
	ZScore(args []string) []byte
	ZRank(args []string) []byte
	ZRevRank(args []string) []byte
	ZRange(args []string) []byte
	ZRevRange(args []string) []byte
	ZRangeByScore(args []string) []byte
	ZRevRangeByScore(args []string) []byte
	ZRem(args []string) []byte
	ZCard(args []string) []byte
	ZCount(args []string) []byte
	ZIncrBy(args []string) []byte
	ZRemRangeByRank(args []string) []byte
	ZRemRangeByScore(args []string) []byte
	ZRangeStore(args []string) []byte
	ZLexCount(args []string) []byte
	ZScan(args []string) []byte

	// Transaction commands
	Multi(args []string) []byte
	Exec(args []string) []byte
	Discard(args []string) []byte
	Watch(args []string) []byte
	Unwatch(args []string) []byte

	// Pub/Sub commands
	Publish(args []string) []byte
	Subscribe(args []string) []byte
	Unsubscribe(args []string) []byte
	PubSubChannels(args []string) []byte
	PubSubNumSub(args []string) []byte
	PubSubNumpat(args []string) []byte
	PSubscribe(args []string) []byte
	PUnsubscribe(args []string) []byte
	SSUBSCRIBE(args []string) []byte
	SUNSUBSCRIBE(args []string) []byte
}

type CommandImpl struct {
	Store        *store.Store
	TxManager    *transaction.TxManager
	PubSub       *pubsub.PubSub
	ACL          *acl.ACL
	CurrentConn  net.Conn
	CurrentSub   *pubsub.Subscriber
	Subscribers  map[*pubsub.Subscriber]chan []string
}

func NewCommand(store *store.Store) *CommandImpl {
	return &CommandImpl{
		Store:       store,
		TxManager:   transaction.NewTxManager(),
		PubSub:      pubsub.NewPubSub(),
		ACL:         acl.NewACL(),
		Subscribers: make(map[*pubsub.Subscriber]chan []string),
	}
}

