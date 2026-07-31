package config

import (
	"encoding/json"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Bind          string        `json:"bind" redis:"bind"`
	Port          int           `json:"port" redis:"port"`
	MaxClients    int           `json:"maxclients" redis:"maxclients"`
	Timeout       time.Duration `json:"timeout" redis:"timeout"`
	DatabaseCount int           `json:"databases" redis:"databases"`

	Persistence PersistenceConfig `json:"persistence"`
	Replication ReplicationConfig `json:"replication"`
	ACL         ACLConfig         `json:"acl"`
	Eviction    EvictionConfig    `json:"eviction"`
	Cluster     ClusterConfig     `json:"cluster"`
}

type PersistenceConfig struct {
	Enabled    bool          `json:"enabled"`
	RDBEnabled bool          `json:"rdb-enabled"`
	AOFEnabled bool          `json:"aof-enabled"`
	RDBFile    string        `json:"rdb-file"`
	AOFFile    string        `json:"aof-file"`
	RDBSave    []RDBRule     `json:"rdb-save"`
	AOFFSync   string        `json:"aof-fsync"`
	AOFMaxrewrite int       `json:"aof-maxrewrite"`
}

type RDBRule struct {
	Changes int
	Seconds int
}

type AOF struct {
	FSync      string `json:"fsync"`
	RewritePct int    `json:"rewrite-percentage"`
	RewriteMin int    `json:"rewrite-min-size"`
}

type ReplicationConfig struct {
	Enabled      bool   `json:"enabled"`
	Role         string `json:"role"`
	MasterHost   string `json:"master-host"`
	MasterPort   int    `json:"master-port"`
	MasterAuth   string `json:"master-auth"`
	ReplBacklog  int    `json:"repl-backlog-size"`
	ReplTimeout  int    `json:"repl-timeout"`
}

type ACLConfig struct {
	Enabled   bool          `json:"enabled"`
	Users     []UserConfig  `json:"users"`
	MaxMEMORY string        `json:"maxmemory"`
}

type UserConfig struct {
	Username    string   `json:"username"`
	Password    string   `json:"password"`
	Commands    string   `json:"commands"`
	Channels    string   `json:"channels"`
	Keys        string   `json:"keys"`
	On          bool     `json:"on"`
}

type EvictionConfig struct {
	Enabled  bool   `json:"enabled"`
	Policy   string `json:"policy"`
	MaxBytes int64  `json:"maxbytes"`
}

type ClusterConfig struct {
	Enabled        bool     `json:"enabled"`
	Nodes          []string `json:"nodes"`
	Replicas       int      `json:"replicas"`
	NodeTimeout    int      `json:"node-timeout"`
}

func DefaultConfig() *Config {
	return &Config{
		Bind:          "0.0.0.0",
		Port:          6380,
		MaxClients:    10000,
		Timeout:       300 * time.Second,
		DatabaseCount: 16,

		Persistence: PersistenceConfig{
			Enabled:    false,
			RDBEnabled: true,
			AOFEnabled: false,
			RDBFile:    "dump.rdb",
			AOFFile:    "appendonly.aof",
			RDBSave: []RDBRule{
				{Changes: 1000, Seconds: 300},
				{Changes: 100, Seconds: 60},
				{Changes: 10000, Seconds: 1},
			},
			AOFFSync: "everysec",
		},

		Replication: ReplicationConfig{
			Enabled:     false,
			Role:        "master",
			ReplBacklog: 1048576,
			ReplTimeout: 60,
		},

		ACL: ACLConfig{
			Enabled: false,
			Users: []UserConfig{
				{Username: "default", Password: "", On: true, Commands: "*", Channels: "*", Keys: "*"},
			},
		},

		Eviction: EvictionConfig{
			Enabled:  false,
			Policy:   "noeviction",
			MaxBytes: 0,
		},

		Cluster: ClusterConfig{
			Enabled:     false,
			Replicas:    0,
			NodeTimeout: 15000,
		},
	}
}

func LoadConfig(path string) (*Config, error) {
	config := DefaultConfig()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return config, nil
		}
		return nil, err
	}

	if err := json.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}

func (c *Config) Save(path string) error {
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

func (c *Config) Set(key, value string) error {
	switch key {
	case "bind":
		c.Bind = value
	case "port":
		port, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		c.Port = port
	case "maxclients":
		max, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		c.MaxClients = max
	case "timeout":
		timeout, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		c.Timeout = time.Duration(timeout) * time.Second
	case "databases":
		db, err := strconv.Atoi(value)
		if err != nil {
			return err
		}
		c.DatabaseCount = db
	case "save":
		c.Persistence.RDBEnabled = value == "yes"
	case "appendonly":
		c.Persistence.AOFEnabled = value == "yes"
	case "appendfsync":
		c.Persistence.AOFFSync = value
	case "maxmemory":
		c.Eviction.MaxBytes = parseMemory(value)
	case "maxmemory-policy":
		c.Eviction.Policy = value
	default:
		return &ConfigError{Key: key}
	}
	return nil
}

func (c *Config) Get(key string) string {
	switch key {
	case "bind":
		return c.Bind
	case "port":
		return strconv.Itoa(c.Port)
	case "maxclients":
		return strconv.Itoa(c.MaxClients)
	case "timeout":
		return strconv.Itoa(int(c.Timeout.Seconds()))
	case "databases":
		return strconv.Itoa(c.DatabaseCount)
	case "save":
		if c.Persistence.RDBEnabled {
			return "yes"
		}
		return "no"
	case "appendonly":
		if c.Persistence.AOFEnabled {
			return "yes"
		}
		return "no"
	case "appendfsync":
		return c.Persistence.AOFFSync
	case "maxmemory":
		return strconv.FormatInt(c.Eviction.MaxBytes, 10)
	case "maxmemory-policy":
		return c.Eviction.Policy
	case "role":
		return c.Replication.Role
	case "master-host":
		return c.Replication.MasterHost
	case "master-port":
		return strconv.Itoa(c.Replication.MasterPort)
	case "repl-backlog-size":
		return strconv.Itoa(c.Replication.ReplBacklog)
	default:
		return ""
	}
}

func (c *Config) GetAll() map[string]string {
	return map[string]string{
		"bind":                c.Bind,
		"port":                strconv.Itoa(c.Port),
		"maxclients":          strconv.Itoa(c.MaxClients),
		"timeout":             strconv.Itoa(int(c.Timeout.Seconds())),
		"databases":           strconv.Itoa(c.DatabaseCount),
		"save":                map[bool]string{true: "yes", false: "no"}[c.Persistence.RDBEnabled],
		"appendonly":          map[bool]string{true: "yes", false: "no"}[c.Persistence.AOFEnabled],
		"appendfsync":         c.Persistence.AOFFSync,
		"maxmemory":           strconv.FormatInt(c.Eviction.MaxBytes, 10),
		"maxmemory-policy":    c.Eviction.Policy,
		"repl-backlog-size":   strconv.Itoa(c.Replication.ReplBacklog),
	}
}

type ConfigError struct {
	Key string
}

func (e *ConfigError) Error() string {
	return "ERR unsupported config parameter: " + e.Key
}

func parseMemory(s string) int64 {
	if s == "" || s == "0" {
		return 0
	}
	var multiplier int64 = 1
	last := s[len(s)-1]
	switch last {
	case 'k', 'K':
		multiplier = 1024
		s = s[:len(s)-1]
	case 'm', 'M':
		multiplier = 1024 * 1024
		s = s[:len(s)-1]
	case 'g', 'G':
		multiplier = 1024 * 1024 * 1024
		s = s[:len(s)-1]
	}
	val, _ := strconv.ParseInt(s, 10, 64)
	return val * multiplier
}
