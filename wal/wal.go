package wal

import (
	"bufio"
	"fmt"
	"os"
	"sync"
)

type WAL struct {
	mu        sync.Mutex
	f         *os.File
	writer    *bufio.Writer
	syncEvery int
	count     int
}

func New(path string, syncEvery int) (*WAL, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
	if err != nil {
		return nil, err
	}
	return &WAL{
		f:         f,
		writer:    bufio.NewWriter(f),
		syncEvery: syncEvery,
	}, nil
}

func (w *WAL) Append(cmd, key, val string, exp int64) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	_, err := fmt.Fprintf(w.writer, "%s %s %s %d\n", cmd, key, val, exp)
	if err != nil {
		return err
	}

	w.count++
	if w.syncEvery > 0 && w.count%w.syncEvery == 0 {
		if err := w.writer.Flush(); err != nil {
			return err
		}
		return w.f.Sync()
	}
	return nil
}

func (w *WAL) Replay(apply func(string, string, string, int64)) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if _, err := w.f.Seek(0, 0); err != nil {
		return err
	}

	sc := bufio.NewScanner(w.f)
	for sc.Scan() {
		var c, k, v string
		var e int64
		fmt.Printf("Scanning line: %s\n", sc.Text())
		fmt.Sscanf(sc.Text(), "%s %s %s %d", &c, &k, &v, &e)
		apply(c, k, v, e)
	}
	return sc.Err()
}

func (w *WAL) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writer.Flush()
	return w.f.Close()
}
