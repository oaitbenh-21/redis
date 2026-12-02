# Mini-Redis

A Redis-inspired in-memory key-value database built from scratch in Go. This project explores the internal architecture of Redis, implementing TCP networking, RESP protocol parsing, command execution, data storage, and concurrent client handling without relying on an existing Redis server implementation.

The goal is to understand how an in-memory database works internally, from receiving network requests to parsing commands and manipulating data.

## Features

### Networking
- TCP server implementation.
- Multiple client connection handling.
- Concurrent client processing using Go goroutines.
- Persistent client connections for multiple commands.

### RESP Protocol
- Custom RESP parser.
- RESP array parsing.
- Bulk string parsing.
- Protocol validation and error handling.
- Redis-compatible response encoding.

### Supported Commands

| Category | Commands |
|---|---|
| Connection | `PING` |
| Strings | `SET`, `GET`, `APPEND`, `STRLEN` |
| Key Management | `DEL`, `EXISTS`, `RENAME` |
| Expiration | `EXPIRE`, `PERSIST` |
| Numeric Operations | `INCR`, `DECR`, `INCRBY`, `DECRBY` |
| Multiple Keys | `MSET`, `MGET` |

### Storage Engine
- In-memory key-value storage.
- Key insertion and retrieval.
- Key deletion and existence checks.
- Key expiration management.

## Architecture

The project follows a modular architecture with separated responsibilities.

```text
Client (redis-cli)
       |
       | TCP
       v
  TCP Server
       |
       v
Connection Handler
       |
       v
  RESP Parser
       |
       v
Command Parser
       |
       v
Command Executor
       |
       v
  Storage Engine
       |
       v
 RESP Encoder
       |
       v
Client Response
```

## Technologies

- **Go** — Core implementation.
- **TCP/IP** — Client-server communication.
- **RESP** — Redis Serialization Protocol.
- **Goroutines** — Concurrent client handling.
- **In-memory storage** — Key-value data management.

## Getting Started

### Requirements

- Go 1.22 or newer.
- Redis CLI (for testing).

### Clone the repository

```bash
git clone https://github.com/YOUR_USERNAME/mini-redis.git
cd mini-redis
```

### Run the server

```bash
go run ./cmd/redis
```

### Connect using Redis CLI

```bash
redis-cli -p 6379
```

## Usage

Once connected, you can execute Redis commands.

**String operations**

```redis
SET username Alice
GET username
APPEND username Smith
STRLEN username
```

**Key management**

```redis
EXISTS username
RENAME username user
DEL user
```

**Expiration**

```redis
SET session token123
EXPIRE session 60
PERSIST session
```

**Numeric operations**

```redis
SET counter 10
INCR counter
DECR counter
INCRBY counter 5
DECRBY counter 2
```

**Multiple key operations**

```redis
MSET name Alice age 25 language Go
MGET name age language
```

## Project Structure

```text
mini-redis/
├── cmd/
│   └── redis/
│       └── main.go
├── internal/
│   ├── engine/
│   │   ├── command.go
│   │   └── ...
│   ├── server/
│   │   └── ...
│   └── storage/
│       └── ...
├── resp/
│   ├── parser.go
│   └── encoder.go
├── go.mod
└── README.md
```

## Project Goals

This project is designed to explore and understand:

- How TCP servers communicate with multiple clients.
- How Redis uses RESP for client-server communication.
- How command parsing and execution work.
- How in-memory key-value databases manage data.
- How concurrent connections are handled in Go.
- How expiration and key management work.

## Future Improvements

- Complete RESP2 compatibility.
- Improve handling of partial TCP reads and writes.
- Implement command pipelining.
- Add Redis data structures (Lists, Sets, Hashes, Sorted Sets).
- Implement RDB persistence.
- Implement AOF persistence.
- Add Pub/Sub functionality.
- Improve memory efficiency.
- Add automated integration and stress tests.
- Benchmark throughput and latency.

## Disclaimer

Mini-Redis is an educational project inspired by Redis. It is not a complete replacement for Redis and is not intended for production use.
