package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"go-kv/config"
	"go-kv/server"
	"go-kv/store"
	"go-kv/wal"
)

func main() {
	cfg := config.Default()

	// WAL
	w, err := wal.New("data.wal", cfg.WALSyncEvery)
	if err != nil {
		log.Fatalf("wal init failed: %v", err)
	}
	defer w.Close()

	// Store
	s := store.New(cfg, w)

	// Recover state
	if err := w.Replay(s.Apply); err != nil {
		log.Fatalf("wal replay failed: %v", err)
	}

	// Root context
	ctx, cancel := context.WithCancel(context.Background())

	// TTL sweeper
	stopSweeper := make(chan struct{})
	s.StartSweeper(stopSweeper)

	// Data plane
	go func() {
		log.Println("TCP server listening on :4000")
		if err := server.Start(ctx, ":4000", cfg.MaxConns, s); err != nil {
			log.Printf("tcp server stopped: %v", err)
		}
	}()

	// Control plane (pprof + metrics)
	go func() {
		log.Println("Admin server listening on :6060")
		if err := server.StartAdmin(ctx, ":6060"); err != nil {
			log.Printf("admin server stopped: %v", err)
		}
	}()

	// Signal handling
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Println("shutdown initiated")

	// Order matters
	close(stopSweeper)
	cancel()

	log.Println("clean shutdown complete")
}
