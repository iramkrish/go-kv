package store

import "sync"

type entry struct {
	value   string
	expires int64
}

type shard struct {
	mu   sync.RWMutex
	data map[string]entry
}

func newShard() *shard {
	return &shard{data: make(map[string]entry)}
}
