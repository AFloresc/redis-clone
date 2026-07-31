# GoCache - Full Redis Clone in Go

A full-featured in-memory data store implementation compatible with Redis, written in Go. Built on top of [Vesal-J/gocache](https://github.com/Vesal-J/gocache) with significant enhancements to achieve near-complete Redis compatibility.

## Changes from Original

The original `gocache` project provided a basic in-memory cache with limited Redis command support. This version has been substantially rewritten and extended:

| Area | Original | Current |
|------|----------|---------|
| **Thread Safety** | No mutex on store; race conditions possible | Full `sync.RWMutex` on all store operations |
| **Data Types** | String, Hash, List | String, Hash, List, Set, Sorted Set (ZSet) |
| **Commands** | ~60 commands | 150+ commands |
| **Transactions** | None | MULTI/EXEC/DISCARD/WATCH |
| **Pub/Sub** | None | Full publish/subscribe with pattern matching |
| **Persistence** | None | RDB snapshotting + AOF logging |
| **Eviction** | None | LRU, LFU, Random, Volatile-TTL policies |
| **Replication** | None | Master/slave replication support |
| **Auth/ACL** | Stub (no-op) | Password auth + user-based ACL system |
| **Config** | Hardcoded | JSON-based config with runtime CONFIG GET/SET |
| **GEO** | None | GEOADD, GEODIST, GEOPOS, GEOHASH, GEOSEARCH |
| **HyperLogLog** | None | PFADD, PFCOUNT, PFMERGE |
| **Bitmaps** | None | SETBIT, GETBIT, BITCOUNT, BITPOS, BITOP |
| **Blocking Ops** | Sleep-based (broken) | Channel-based architecture ready |
| **TTL Cleanup** | 1-second ticker, inconsistent checks | 100ms ticker with proper expiry across all commands |
| **Test Suite** | None | 39 unit tests across core packages |
| **Error Handling** | Inconsistent RESP errors | Standardized RESP error responses |
| **Glob Matching** | `filepath.Match` only | Custom glob with `*`, `?`, `[]`, `[^]` support |

## Features

### Core Data Types
- **Strings**: GET, SET, APPEND, INCR, DECR, STRLEN, GETRANGE, GETSET, MGET, MSET, MSETNX, SETEX, SETNX, PSETEX, INCRBY, DECRBY, SET with EX/PX/NX/XX/KEEPTTL
- **Hashes**: HGET, HSET, HDEL, HEXISTS, HGETALL, HKEYS, HVALS, HLEN, HMGET, HMSET, HINCRBY, HINCRBYFLOAT, HSCAN
- **Lists**: LPUSH, RPUSH, LPOP, RPOP, LRANGE, LLEN, LINDEX, LSET, LTRIM, LREM, BLPOP
- **Sets**: SADD, SMEMBERS, SISMEMBER, SREM, SCARD, SPOP, SRANDMEMBER, SDIFF, SDIFFSTORE, SINTER, SINTERSTORE, SUNION, SUNIONSTORE, SMOVE, SMISMEMBER, SSCAN
- **Sorted Sets**: ZADD, ZSCORE, ZRANK, ZREVRANK,ZRANGE, ZREVRANGE, ZRANGEBYSCORE, ZREVRANGEBYSCORE, ZREM, ZCARD, ZCOUNT, ZINCRBY, ZREMRANGEBYRANK, ZREMRANGEBYSCORE, ZRANGESTORE, ZLEXCOUNT, ZSCAN

### Key Management
- DEL, EXISTS, EXPIRE, EXPIREAT, PEXPIRE, PEXPIREAT, PERSIST, TTL, PTTL, KEYS, RENAME, RENAMENX, TYPE, SCAN

### Transactions
- MULTI, EXEC, DISCARD, WATCH, UNWATCH

### Pub/Sub
- PUBLISH, SUBSCRIBE, UNSUBSCRIBE, PSUBSCRIBE, PUNSUBSCRIBE
- PUBSUB CHANNELS, PUBSUB NUMSUB, PUBSUB NUMPAT

### Server
- PING, INFO, DBSIZE, FLUSHALL, FLUSHDB, AUTH, CLIENT LIST/SETNAME/GETNAME/ID, CONFIG GET/SET/RESETSTAT, MEMORY USAGE/DOCTOR/STATS, COMMAND, SELECT

### Persistence
- **RDB**: Binary snapshot with CRC32 checksums, configurable save rules
- **AOF**: Append-only file with configurable fsync (always/everysec/no), rewrite support

### Eviction Policies
- `noeviction` (default), `allkeys-lru`, `allkeys-lfu`, `allkeys-random`
- `volatile-lru`, `volatile-lfu`, `volatile-random`, `volatile-ttl`

### GEO Commands
- GEOADD, GEOPOS, GEODIST, GEOHASH, GEOSEARCH, GEORADIUS, GEORADIUSBYMEMBER

### HyperLogLog
- PFADD, PFCOUNT, PFMERGE (16384 registers, murmurhash3)

### Bitmaps
- SETBIT, GETBIT, BITCOUNT, BITPOS, BITOP (AND/OR/XOR/NOT)

## Tech Stack

| Component | Technology |
|-----------|------------|
| **Language** | Go 1.23+ |
| **Protocol** | RESP (Redis Serialization Protocol) |
| **Networking** | TCP with goroutine-per-connection |
| **Concurrency** | `sync.RWMutex` for thread-safe store access |
| **Persistence** | Custom RDB binary format + AOF text format |
| **Testing** | Go standard `testing` package |
| **Compatibility** | redis-cli, redis-py, ioredis, Jedis, StackExchange.Redis |

## Installation

### Prerequisites
- Go 1.23.1 or higher
- `redis-cli` (for testing connectivity)

### Build from Source

```bash
git clone https://github.com/your-org/gocache.git
cd gocache
go build -o gocache .
```

### Run Tests

```bash
go test ./...
```

### Docker

```bash
# build and run in foreground
docker compose up --build

# run in background
docker compose up --build -d

# stop
docker compose down
```

Or build the image manually:

```bash
docker build -t gocache .
docker run -d -p 6380:6380 --name gocache gocache
```

Connect with `redis-cli -p 6380`.

## Usage

### Starting the Server

```bash
./gocache
```

The server starts on port **6380** by default.

### Connecting

```bash
redis-cli -p 6380
```

### Examples

#### String Operations
```bash
SET mykey myvalue
GET mykey
SET counter 0
INCR counter
INCRBY counter 10
MSET k1 v1 k2 v2 k3 v3
MGET k1 k2 k3
```

#### TTL and Expiry
```bash
SET session "abc123" EX 300
TTL session
PERSIST session
TTL session
```

#### Hash Operations
```bash
HSET user:1 name "John" age "30" email "john@example.com"
HGET user:1 name
HGETALL user:1
HINCRBY user:1 age 1
```

#### List Operations
```bash
RPUSH queue task1 task2 task3
LRANGE queue 0 -1
LPOP queue
RPOP queue
BLPOP queue 5
```

#### Set Operations
```bash
SADD tags "go" "redis" "backend"
SMEMBERS tags
SISMEMBER tags "go"
SCARD tags
SINTER set1 set2
SUNION set1 set2
SDIFF set1 set2
```

#### Sorted Set Operations
```bash
ZADD leaderboard 100 "player1" 200 "player2" 150 "player3"
ZRANGE leaderboard 0 -1 WITHSCORES
ZRANK leaderboard "player2"
ZSCORE leaderboard "player1"
ZINCRBY leaderboard 50 "player1"
```

#### Transactions
```bash
MULTI
SET account:1 balance 1000
SET account:2 balance 500
EXEC
```

#### Pub/Sub
```bash
# Terminal 1
SUBSCRIBE notifications

# Terminal 2
PUBLISH notifications "New order received"
```

#### GEO
```bash
GEOADD locations 13.361389 38.115556 "Palermo" 15.087269 37.502669 "Catania"
GEODIST locations "Palermo" "Catania" km
GEOPOS locations "Palermo"
GEOHASH locations "Palermo"
```

#### HyperLogLog
```bash
PFADD page:1 user1 user2 user3
PFADD page:2 user2 user3 user4
PFCOUNT page:1 page:2
PFMERGE all-pages page:1 page:2
```

#### Bitmaps
```bash
SETBIT user:1:login 364 1
GETBIT user:1:login 364
BITCOUNT user:1:login
BITOP AND result key1 key2
```

### Using with Redis Client Libraries

**Python (redis-py)**
```python
import redis
r = redis.Redis(host='localhost', port=6380)
r.set('key', 'value', ex=60)
print(r.get('key'))
```

**Node.js (ioredis)**
```javascript
const Redis = require('ioredis');
const r = new Redis({ port: 6380 });
await r.set('key', 'value', 'EX', 60);
console.log(await r.get('key'));
```

**Java (Jedis)**
```java
Jedis jedis = new Jedis("localhost", 6380);
jedis.set("key", "value");
System.out.println(jedis.get("key"));
```

**C# (StackExchange.Redis)**
```csharp
var conn = ConnectionMultiplexer.Connect("localhost:6380");
var db = conn.GetDatabase();
db.StringSet("key", "value");
Console.WriteLine(db.StringGet("key"));
```

## Architecture

```
gocache/
├── main.go                           Entry point
├── internal/
│   ├── acl/acl.go                    Access Control Lists & user management
│   ├── command/
│   │   ├── command.go                Command interface & CommandImpl struct
│   │   ├── string.go                 String commands + PING/AUTH/CONFIG/INFO/etc.
│   │   ├── hash.go                   Hash data type commands
│   │   ├── list.go                   List data type commands
│   │   ├── sets.go                   Set data type commands
│   │   ├── zset.go                   Sorted Set data type commands
│   │   ├── geo.go                    GEO spatial commands
│   │   ├── hyperloglog.go            HyperLogLog probabilistic commands
│   │   ├── bitmap.go                 Bitmap bit-manipulation commands
│   │   ├── transaction.go            MULTI/EXEC/DISCARD/WATCH
│   │   ├── pubsub.go                 PUBLISH/SUBSCRIBE/UNSUBSCRIBE
│   │   └── pubsub_info.go            PUBSUB subcommand handler
│   ├── config/config.go              JSON config with CONFIG GET/SET
│   ├── core/
│   │   ├── app.go                    TCP server, connection handling, RESP parsing
│   │   └── router.go                 Command routing map (150+ commands)
│   ├── eviction/eviction.go          LRU/LFU/Random/TTL eviction policies
│   ├── persistence/
│   │   ├── rdb.go                    RDB binary snapshot save/load
│   │   └── aof.go                    AOF append-only file logging & rewrite
│   ├── pubsub/pubsub.go              Pub/Sub channel management
│   ├── repl/repl.go                  Master/slave replication manager
│   ├── store/
│   │   ├── store.go                  Thread-safe CacheObject store with mutex
│   │   └── ttl.go                    Background TTL expiry cleaner
│   ├── transaction/transaction.go    Queued command execution engine
│   └── utils/resp.go                 RESP encoding/decoding utilities
```

### Key Design Decisions

1. **Mutex-protected Store**: All reads use `RLock`, all writes use `Lock` for safe concurrent access.
2. **Event-loop Architecture**: Commands are dispatched through a buffered channel to a single event processor.
3. **Modular Command Interface**: Each command family lives in its own file, implementing the `Command` interface.
4. **RESP Compatibility**: Full RESP2 protocol support for seamless redis-cli integration.
5. **Pluggable Persistence**: RDB and AOF can be enabled independently via config.
6. **Pluggable Eviction**: Eviction manager runs lazily on write when memory limit is exceeded.

## Configuration

The server can be configured via a JSON file or runtime `CONFIG SET` commands.

### Default Config
```json
{
  "bind": "0.0.0.0",
  "port": 6380,
  "maxclients": 10000,
  "databases": 16,
  "persistence": {
    "enabled": false,
    "rdb-enabled": true,
    "aof-enabled": false,
    "rdb-file": "dump.rdb",
    "aof-file": "appendonly.aof",
    "aof-fsync": "everysec"
  },
  "eviction": {
    "enabled": false,
    "policy": "noeviction",
    "maxbytes": 0
  },
  "replication": {
    "enabled": false,
    "role": "master"
  },
  "acl": {
    "enabled": false
  }
}
```

### Runtime Configuration
```bash
CONFIG SET maxmemory 1073741824
CONFIG SET maxmemory-policy allkeys-lru
CONFIG GET maxmemory
```

## Running Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Run specific package tests
go test ./internal/store/ -v
go test ./internal/command/ -v
go test ./internal/pubsub/ -v
go test ./internal/transaction/ -v
```

## Requirements

- Go 1.23.1 or higher
- redis-cli (for testing) or any Redis client library

## License

This project is open source and available under the [MIT License](LICENSE).

This project is a fork and extension of [Vesal-J/gocache](https://github.com/Vesal-J/gocache)
by [Vesal-J](https://github.com/Vesal-J). The original project provided a basic
in-memory cache server with RESP protocol support. This version has been substantially
extended with additional Redis commands, data types, persistence, replication, pub/sub,
transactions, eviction policies, ACLs, and more. See the [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.
