package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg == nil {
		t.Fatal("DefaultConfig returned nil")
	}
	if cfg.Bind != "0.0.0.0" {
		t.Errorf("expected bind 0.0.0.0, got %s", cfg.Bind)
	}
	if cfg.Port != 6380 {
		t.Errorf("expected port 6380, got %d", cfg.Port)
	}
	if cfg.MaxClients != 10000 {
		t.Errorf("expected maxclients 10000, got %d", cfg.MaxClients)
	}
	if cfg.Timeout != 300*time.Second {
		t.Errorf("expected timeout 300s, got %v", cfg.Timeout)
	}
	if cfg.DatabaseCount != 16 {
		t.Errorf("expected databases 16, got %d", cfg.DatabaseCount)
	}
	if cfg.Persistence.RDBFile != "dump.rdb" {
		t.Errorf("expected rdb-file dump.rdb, got %s", cfg.Persistence.RDBFile)
	}
	if cfg.Persistence.AOFFile != "appendonly.aof" {
		t.Errorf("expected aof-file appendonly.aof, got %s", cfg.Persistence.AOFFile)
	}
	if cfg.Replication.Role != "master" {
		t.Errorf("expected role master, got %s", cfg.Replication.Role)
	}
	if cfg.Eviction.Policy != "noeviction" {
		t.Errorf("expected policy noeviction, got %s", cfg.Eviction.Policy)
	}
}

func TestLoadConfigNonExistent(t *testing.T) {
	cfg, err := LoadConfig("/nonexistent/config.json")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected default config for non-existent file")
	}
}

func TestLoadConfigValid(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	data := []byte(`{"port": 7000, "bind": "127.0.0.1"}`)
	os.WriteFile(cfgPath, data, 0644)

	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 7000 {
		t.Errorf("expected port 7000, got %d", cfg.Port)
	}
	if cfg.Bind != "127.0.0.1" {
		t.Errorf("expected bind 127.0.0.1, got %s", cfg.Bind)
	}
}

func TestLoadConfigInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	os.WriteFile(cfgPath, []byte("not json"), 0644)

	_, err := LoadConfig(cfgPath)
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestSaveConfig(t *testing.T) {
	tmpDir := t.TempDir()
	cfgPath := filepath.Join(tmpDir, "config.json")

	cfg := DefaultConfig()
	cfg.Port = 9000

	err := cfg.Save(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	loaded, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if loaded.Port != 9000 {
		t.Errorf("expected port 9000, got %d", loaded.Port)
	}
}

func TestConfigSetBind(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("bind", "127.0.0.1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Bind != "127.0.0.1" {
		t.Errorf("expected 127.0.0.1, got %s", cfg.Bind)
	}
}

func TestConfigSetPort(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("port", "7000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 7000 {
		t.Errorf("expected 7000, got %d", cfg.Port)
	}
}

func TestConfigSetPortInvalid(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("port", "abc")
	if err == nil {
		t.Fatal("expected error for invalid port")
	}
}

func TestConfigSetMaxclients(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("maxclients", "5000")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.MaxClients != 5000 {
		t.Errorf("expected 5000, got %d", cfg.MaxClients)
	}
}

func TestConfigSetMaxclientsInvalid(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("maxclients", "abc")
	if err == nil {
		t.Fatal("expected error for invalid maxclients")
	}
}

func TestConfigSetTimeout(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("timeout", "600")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Timeout != 600*time.Second {
		t.Errorf("expected 600s, got %v", cfg.Timeout)
	}
}

func TestConfigSetTimeoutInvalid(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("timeout", "abc")
	if err == nil {
		t.Fatal("expected error for invalid timeout")
	}
}

func TestConfigSetDatabases(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("databases", "8")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DatabaseCount != 8 {
		t.Errorf("expected 8, got %d", cfg.DatabaseCount)
	}
}

func TestConfigSetDatabasesInvalid(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("databases", "abc")
	if err == nil {
		t.Fatal("expected error for invalid databases")
	}
}

func TestConfigSetSave(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Set("save", "yes")
	if !cfg.Persistence.RDBEnabled {
		t.Error("expected RDB enabled")
	}
	cfg.Set("save", "no")
	if cfg.Persistence.RDBEnabled {
		t.Error("expected RDB disabled")
	}
}

func TestConfigSetAppendonly(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Set("appendonly", "yes")
	if !cfg.Persistence.AOFEnabled {
		t.Error("expected AOF enabled")
	}
	cfg.Set("appendonly", "no")
	if cfg.Persistence.AOFEnabled {
		t.Error("expected AOF disabled")
	}
}

func TestConfigSetAppendfsync(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Set("appendfsync", "always")
	if cfg.Persistence.AOFFSync != "always" {
		t.Errorf("expected always, got %s", cfg.Persistence.AOFFSync)
	}
}

func TestConfigSetMaxmemory(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Set("maxmemory", "1073741824")
	if cfg.Eviction.MaxBytes != 1073741824 {
		t.Errorf("expected 1073741824, got %d", cfg.Eviction.MaxBytes)
	}
}

func TestConfigSetMaxmemoryKB(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Set("maxmemory", "10k")
	if cfg.Eviction.MaxBytes != 10*1024 {
		t.Errorf("expected %d, got %d", 10*1024, cfg.Eviction.MaxBytes)
	}
}

func TestConfigSetMaxmemoryMB(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Set("maxmemory", "10m")
	if cfg.Eviction.MaxBytes != 10*1024*1024 {
		t.Errorf("expected %d, got %d", 10*1024*1024, cfg.Eviction.MaxBytes)
	}
}

func TestConfigSetMaxmemoryGB(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Set("maxmemory", "2g")
	if cfg.Eviction.MaxBytes != 2*1024*1024*1024 {
		t.Errorf("expected %d, got %d", 2*1024*1024*1024, cfg.Eviction.MaxBytes)
	}
}

func TestConfigSetMaxmemoryKBUpper(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Set("maxmemory", "10K")
	if cfg.Eviction.MaxBytes != 10*1024 {
		t.Errorf("expected %d, got %d", 10*1024, cfg.Eviction.MaxBytes)
	}
}

func TestConfigSetMaxmemoryPolicy(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Set("maxmemory-policy", "allkeys-lru")
	if cfg.Eviction.Policy != "allkeys-lru" {
		t.Errorf("expected allkeys-lru, got %s", cfg.Eviction.Policy)
	}
}

func TestConfigSetUnknown(t *testing.T) {
	cfg := DefaultConfig()
	err := cfg.Set("unknown", "value")
	if err == nil {
		t.Fatal("expected error for unknown key")
	}
	configErr, ok := err.(*ConfigError)
	if !ok {
		t.Fatal("expected ConfigError type")
	}
	if configErr.Key != "unknown" {
		t.Errorf("expected key 'unknown', got %q", configErr.Key)
	}
}

func TestConfigGet(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Port = 7000
	cfg.Bind = "127.0.0.1"
	cfg.MaxClients = 5000
	cfg.Timeout = 600 * time.Second
	cfg.DatabaseCount = 8
	cfg.Persistence.RDBEnabled = true
	cfg.Persistence.AOFEnabled = true
	cfg.Persistence.AOFFSync = "always"
	cfg.Eviction.MaxBytes = 1024
	cfg.Eviction.Policy = "allkeys-lru"
	cfg.Replication.Role = "slave"
	cfg.Replication.MasterHost = "10.0.0.1"
	cfg.Replication.MasterPort = 6379
	cfg.Replication.ReplBacklog = 2048

	tests := map[string]string{
		"bind":              "127.0.0.1",
		"port":              "7000",
		"maxclients":        "5000",
		"timeout":           "600",
		"databases":         "8",
		"save":              "yes",
		"appendonly":        "yes",
		"appendfsync":       "always",
		"maxmemory":         "1024",
		"maxmemory-policy":  "allkeys-lru",
		"role":              "slave",
		"master-host":       "10.0.0.1",
		"master-port":       "6379",
		"repl-backlog-size": "2048",
	}

	for key, expected := range tests {
		result := cfg.Get(key)
		if result != expected {
			t.Errorf("Get(%q) = %q, expected %q", key, result, expected)
		}
	}
}

func TestConfigGetUnknown(t *testing.T) {
	cfg := DefaultConfig()
	result := cfg.Get("unknown")
	if result != "" {
		t.Errorf("expected empty string for unknown key, got %q", result)
	}
}

func TestConfigGetSaveDisabled(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Persistence.RDBEnabled = false
	result := cfg.Get("save")
	if result != "no" {
		t.Errorf("expected 'no', got %q", result)
	}
}

func TestConfigGetAppendonlyDisabled(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Persistence.AOFEnabled = false
	result := cfg.Get("appendonly")
	if result != "no" {
		t.Errorf("expected 'no', got %q", result)
	}
}

func TestConfigGetAll(t *testing.T) {
	cfg := DefaultConfig()
	all := cfg.GetAll()
	if len(all) == 0 {
		t.Fatal("expected non-empty map")
	}
	expectedKeys := []string{"bind", "port", "maxclients", "timeout", "databases", "save", "appendonly", "appendfsync", "maxmemory", "maxmemory-policy", "repl-backlog-size"}
	for _, key := range expectedKeys {
		if _, ok := all[key]; !ok {
			t.Errorf("expected key %q in GetAll result", key)
		}
	}
}

func TestConfigError(t *testing.T) {
	err := &ConfigError{Key: "test"}
	if err.Error() != "ERR unsupported config parameter: test" {
		t.Errorf("unexpected error message: %s", err.Error())
	}
}

func TestParseMemoryEmpty(t *testing.T) {
	if parseMemory("") != 0 {
		t.Error("expected 0 for empty string")
	}
	if parseMemory("0") != 0 {
		t.Error("expected 0 for '0'")
	}
}

func TestParseMemoryPlainNumber(t *testing.T) {
	if parseMemory("1024") != 1024 {
		t.Error("expected 1024 for '1024'")
	}
}

func TestParseMemoryMBUpper(t *testing.T) {
	if parseMemory("10M") != 10*1024*1024 {
		t.Error("expected 10MB for '10M'")
	}
}

func TestParseMemoryGBUpper(t *testing.T) {
	if parseMemory("1G") != 1024*1024*1024 {
		t.Error("expected 1GB for '1G'")
	}
}

func TestLoadConfigInvalidPath(t *testing.T) {
	_, err := LoadConfig("/nonexistent/dir/config.json")
	if err != nil {
		t.Fatalf("expected nil for non-existent path, got %v", err)
	}
}
