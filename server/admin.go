package server

import (
	"context"
	"fmt"
	"net/http"

	"go-kv/metrics"

	_ "net/http/pprof"
)

func StartAdmin(ctx context.Context, addr string) error {
	http.HandleFunc("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w,
			"requests_total %d\nreads_total %d\nwrites_total %d\nerrors_total %d\navg_latency_ns %d\n",
			metrics.Requests,
			metrics.Reads,
			metrics.Writes,
			metrics.Errors,
			metrics.RequestLatency.Avg().Nanoseconds(),
		)
	})

	srv := &http.Server{
		Addr:    addr,
		Handler: http.DefaultServeMux,
	}

	go func() {
		<-ctx.Done()
		_ = srv.Close()
	}()

	return srv.ListenAndServe()
}
