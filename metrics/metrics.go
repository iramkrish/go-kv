package metrics

import (
	"sync/atomic"
	"time"
)

var (
	Requests uint64
	Reads    uint64
	Writes   uint64
	Errors   uint64
)

func IncRequests() { atomic.AddUint64(&Requests, 1) }
func IncReads()    { atomic.AddUint64(&Reads, 1) }
func IncWrites()   { atomic.AddUint64(&Writes, 1) }
func IncErrors()   { atomic.AddUint64(&Errors, 1) }

type Latency struct {
	total uint64
	count uint64
}

func (l *Latency) Observe(d time.Duration) {
	atomic.AddUint64(&l.total, uint64(d.Nanoseconds()))
	atomic.AddUint64(&l.count, 1)
}

func (l *Latency) Avg() time.Duration {
	c := atomic.LoadUint64(&l.count)
	if c == 0 {
		return 0
	}
	t := atomic.LoadUint64(&l.total)
	return time.Duration(t / c)
}

var RequestLatency Latency
