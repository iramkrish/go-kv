package config

import "time"

type Config struct {
	MaxConns      int
	ShardCount    int
	SweepInterval time.Duration
	WALSyncEvery  int
	MaxKeySize    int
	MaxValSize    int
}

func Default() Config {
	return Config{
		MaxConns:      1024,
		ShardCount:    32,
		SweepInterval: 1 * time.Second,
		WALSyncEvery:  1, // fsync every write
		MaxKeySize:    256,
		MaxValSize:    1024 * 1024,
	}
}
