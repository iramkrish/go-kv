# Go KV Store — Production-Oriented Learning Project

## Overview

This repository contains a **Redis-like in-memory key-value store written in Go**, built as a deliberate learning and application exercise.

The goal of this project is **not feature completeness**, but to **learn and apply production-grade system concepts** in a small, inspectable codebase.

Key learning areas include:

- Go concurrency and memory behavior  
- Write-Ahead Logging (WAL) and crash recovery  
- TTL eviction without excessive GC pressure  
- Backpressure and resource safety  
- Operational observability using metrics and `pprof`  

Each concept was studied first and then **immediately applied**, validated through profiling, metrics, and failure scenarios.

---

## What This Project Is **Not**

- Not a Redis clone  
- Not production-ready at scale  
- Not optimized for feature breadth  

This is a **constrained system by design**, focused on **correctness, tradeoffs, and operational thinking** rather than completeness.

---

## High-Level Architecture

The system is intentionally split into **two planes**.

### Data Plane

- TCP-based key-value server (`SET`, `GET`, `DEL`)
- Sharded in-memory storage using mutexes
- Bounded concurrent connections
- Request deadlines to protect against slow clients

### Control Plane

- Separate HTTP admin server
- Runtime profiling via `pprof`
- Lightweight operational metrics

This separation ensures **observability never interferes with request handling**.

---

## Core Design Decisions

### Sharded In-Memory Store

- Keys are hashed across multiple shards
- Each shard owns its own `RWMutex`
- Reduces lock contention under concurrent access

**Why not channels?**  
Channels are excellent for coordination, but mutexes provide **clearer ownership and lower overhead** on hot data paths.

---

### Write-Ahead Logging (WAL)

- All mutations are appended to the WAL **before** memory is updated
- WAL writes are serialized to preserve ordering
- Configurable `fsync` policy for durability tradeoffs

This makes **crash recovery deterministic** and failure modes explicit.

---

### TTL Eviction

- TTL is enforced lazily on reads
- A single background sweeper periodically removes expired keys
- No per-key timers

This avoids **timer explosions** and unnecessary **GC pressure**.

---

### Backpressure & Safety

- Connection limits enforced via a semaphore
- Write deadlines prevent slow clients from blocking goroutines
- Size limits on keys and values

The system prefers **intentional load shedding** over unpredictable degradation.

---

### Graceful Shutdown

- Stop accepting new connections
- Allow in-flight requests to complete
- Stop background goroutines deterministically
- Flush WAL before exit

Shutdown is treated as a **correctness problem**, not just signal handling.

---

## Observability

### Metrics

Exposed on the admin port:

- Total requests
- Reads / writes
- Errors
- Average request latency

Metrics are implemented using **lock-free atomics**.

---

### Profiling (`pprof`)

Enabled for:

- CPU profiling
- Heap analysis
- Goroutine inspection

This allows investigation of **GC behavior, contention, and memory growth** under load.

---

## How to Run

### Prerequisites

- Go 1.21+

### Start the Server

```bash
go run .
```

### Ports

- `:4000` — TCP KV server
- `:6060` — Admin server
  - `/metrics`
  - `/debug/pprof/`

---

## Example Usage

```bash
nc localhost 4000

SET foo bar
GET foo
DEL foo
```

### TTL Example

```text
SET token abc123 5s
```

---

## Persistence & Recovery

- All writes are recorded in `data.wal`
- On startup, the WAL is replayed to reconstruct state
- Safe to terminate the process and restart

---

## Tradeoffs & Limitations

- Single-node only
- No replication or clustering
- No authentication or authorization
- Metrics are intentionally minimal

These are **conscious tradeoffs** to keep the system small and focused on learning and reasoning.

---

## Why This Project Exists

This project reflects a **deliberate learning approach**:

> Pick a small but realistic system → learn deeply → apply immediately → validate with tooling.

Rather than following tutorials, this repository serves as a **thinking artifact** that captures how **production-grade concerns emerge even in simple systems**.
