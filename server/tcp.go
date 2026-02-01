package server

import (
	"bufio"
	"context"
	"net"
	"strings"
	"time"

	"go-kv/metrics"
	"go-kv/store"
)

func Start(ctx context.Context, addr string, maxConns int, s *store.Store) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	defer ln.Close()

	// semaphore for connection limiting
	sem := make(chan struct{}, maxConns)

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			conn, err := ln.Accept()
			if err != nil {
				continue
			}

			sem <- struct{}{}
			go func() {
				defer func() { <-sem }()
				handleConn(ctx, conn, s)
			}()
		}
	}
}

func handleConn(ctx context.Context, c net.Conn, s *store.Store) {
	defer c.Close()

	// hard safety against slow clients
	_ = c.SetDeadline(time.Now().Add(30 * time.Second))

	scanner := bufio.NewScanner(c)

	for scanner.Scan() {
		start := time.Now()
		metrics.IncRequests()

		select {
		case <-ctx.Done():
			return
		default:
		}

		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}

		switch strings.ToUpper(parts[0]) {

		case "SET":
			metrics.IncWrites()

			if len(parts) < 3 {
				metrics.IncErrors()
				c.Write([]byte("ERR\n"))
				break
			}

			ttl := time.Duration(0)
			if len(parts) == 4 {
				d, err := time.ParseDuration(parts[3])
				if err != nil {
					metrics.IncErrors()
					c.Write([]byte("ERR\n"))
					break
				}
				ttl = d
			}

			if err := s.Set(parts[1], parts[2], ttl); err != nil {
				metrics.IncErrors()
				c.Write([]byte("ERR\n"))
			} else {
				c.Write([]byte("OK\n"))
			}

		case "GET":
			metrics.IncReads()

			if len(parts) != 2 {
				metrics.IncErrors()
				c.Write([]byte("ERR\n"))
				break
			}

			if v, ok := s.Get(parts[1]); ok {
				c.Write([]byte(v + "\n"))
			} else {
				c.Write([]byte("(nil)\n"))
			}

		case "DEL":
			metrics.IncWrites()

			if len(parts) != 2 {
				metrics.IncErrors()
				c.Write([]byte("ERR\n"))
				break
			}

			s.Delete(parts[1])
			c.Write([]byte("OK\n"))

		default:
			metrics.IncErrors()
			c.Write([]byte("ERR\n"))
		}

		metrics.RequestLatency.Observe(time.Since(start))
	}
}
