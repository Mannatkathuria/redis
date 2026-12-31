# Redis-inspired Go server

A learning-oriented in-memory key/value server. It speaks a subset of RESP2
and uses Linux epoll for non-blocking TCP connections.

## Requirements

- Linux (the TCP event loop uses Linux `syscall`/epoll APIs)
- Go 1.23 or newer
- Optional: `redis-cli` for interactive testing

## Build and run

```bash
go test ./...
go test -race ./...
go build -o redis-server .
./redis-server
```

Defaults: `127.0.0.1:7379`, approximate 64 MiB data limit, LRU eviction.

```bash
./redis-server -host 127.0.0.1 -port 7379 -maxmemory 67108864
```

The default bind is localhost. There is no authentication or TLS. Do not bind
to a public/untrusted network (`-host 0.0.0.0`) or store sensitive data.

## Test with redis-cli

```bash
redis-cli -h 127.0.0.1 -p 7379
```

```text
PING
SET name Mannat
GET name
SET city Ludhiana EX 30
TTL city
PTTL city
EXPIRE name 60
PERSIST name
EXISTS name city
INCR visits
DECR visits
INCRBY visits 5
MSET a one b two
MGET a b missing
DEL a b
DBSIZE
INFO
FLUSHDB
```

Without redis-cli:

```bash
printf '*1\r\n$4\r\nPING\r\n' | nc 127.0.0.1 7379
```

## Implemented

- RESP2 simple strings, errors, integers, bulk strings, arrays, null bulk
  strings and null arrays in the decoder.
- Incremental parsing for partial reads and multiple commands per TCP buffer.
- Commands: `PING`, `SET` (plain or `EX`), `GET`, `DEL`, `EXISTS`, `TTL`,
  `PTTL`, `EXPIRE`, `PERSIST`, `INCR`, `DECR`, `INCRBY`, `MGET`, `MSET`,
  `DBSIZE`, `INFO`, and `FLUSHDB`.
- In-memory string store, lazy expiration, periodic active expiration.
- Approximate memory accounting and LRU eviction.

## Limitations

This is not a drop-in Redis replacement. There is no RDB/AOF persistence, so
all data is lost on process exit. There is no authentication, TLS, replication,
transactions, Pub/Sub, cluster support, or hashes/lists/sets/sorted sets. The
command set and options are only a subset of Redis. Memory accounting is an
estimate, not exact Go heap usage. LRU is the only eviction policy. `MSET`
currently applies its pairs individually and is not atomic. The server is
intended for local learning and personal development, not as the only copy of
important data or as a production service.
