package store

import (
	"errors"
	"hash/fnv"
	"time"

	"go-kv/config"
	"go-kv/wal"
)

type Store struct {
	shards []*shard
	wal    *wal.WAL
	cfg    config.Config
}

func New(cfg config.Config, w *wal.WAL) *Store {
	shards := make([]*shard, cfg.ShardCount)
	for i := range shards {
		shards[i] = newShard()
	}
	return &Store{shards: shards, wal: w, cfg: cfg}
}

func (s *Store) shardFor(k string) *shard {
	h := fnv.New32a()
	h.Write([]byte(k))
	return s.shards[int(h.Sum32())%len(s.shards)]
}

func now() int64 { return time.Now().UnixNano() }

func (s *Store) Set(k, v string, ttl time.Duration) error {
	if len(k) > s.cfg.MaxKeySize || len(v) > s.cfg.MaxValSize {
		return errors.New("size limit exceeded")
	}

	exp := int64(0)
	if ttl > 0 {
		exp = now() + ttl.Nanoseconds()
	}

	if err := s.wal.Append("SET", k, v, exp); err != nil {
		return err
	}

	sh := s.shardFor(k)
	sh.mu.Lock()
	sh.data[k] = entry{value: v, expires: exp}
	sh.mu.Unlock()
	return nil
}

func (s *Store) Get(k string) (string, bool) {
	sh := s.shardFor(k)
	sh.mu.RLock()
	e, ok := sh.data[k]
	sh.mu.RUnlock()

	if !ok {
		return "", false
	}
	if e.expires > 0 && now() > e.expires {
		s.Delete(k)
		return "", false
	}
	return e.value, true
}

func (s *Store) Delete(k string) {
	s.wal.Append("DEL", k, "", 0)
	sh := s.shardFor(k)
	sh.mu.Lock()
	delete(sh.data, k)
	sh.mu.Unlock()
}

func (s *Store) Apply(c, k, v string, e int64) {
	sh := s.shardFor(k)
	sh.mu.Lock()
	defer sh.mu.Unlock()

	if c == "SET" {
		sh.data[k] = entry{value: v, expires: e}
	} else {
		delete(sh.data, k)
	}
}
