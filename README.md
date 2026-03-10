# Rate Limiter in Golang (Redis-based)

## Overview

This project implements multiple **rate limiting algorithms in Golang** using **Redis as the distributed storage layer**.
It demonstrates how real backend systems enforce request limits to protect APIs from abuse, traffic spikes, and denial-of-service attacks.

The rate limiter is implemented as **middleware in a Go HTTP server**, where incoming requests are validated before reaching the actual handler.

This project is built for **backend learning and interview preparation**, covering several commonly used rate limiting algorithms.

---

# Architecture

```
Client (Postman / Browser)
        |
        v
HTTP Server (Golang)
        |
        v
Rate Limiter Middleware
        |
        v
Rate Limiting Algorithm
        |
        v
Redis (State storage)
```

Redis is used so the rate limiter works correctly in **distributed systems with multiple servers**.

---

# Algorithms Implemented

### 1. Fixed Window Counter

Counts the number of requests in a fixed time window.

Example rule:

```
5 requests per 60 seconds
```

Redis Structure:

```
Key: rl:ip:{ip}
Value: counter
TTL: window duration
```

Pros:

* Simple implementation
* Very fast

Cons:

* Burst traffic issue near window boundaries.

---

### 2. Sliding Window Log

Stores timestamps of every request and removes expired ones dynamically.

Redis Structure:

```
Sorted Set
Key: rl:ip:{ip}

score = timestamp
member = timestamp
```

Redis Commands Used:

```
ZADD
ZREMRANGEBYSCORE
ZCARD
```

Pros:

* Accurate rate limiting
* No burst problem

Cons:

* Higher memory usage because every request timestamp is stored.

---

### 3. Token Bucket

Controls request bursts using tokens that refill over time.

Concept:

```
Bucket capacity = max tokens
Refill rate = tokens added per second
Each request consumes one token
```

Redis Structure:

```
Hash
Key: rl:token:{ip}

tokens
last_refill
```

Pros:

* Allows short bursts
* Efficient and widely used in production systems.

Cons:

* Needs careful handling to avoid race conditions.

---

### 4. Leaky Bucket

Requests are queued and processed at a constant rate.

Concept:

```
Incoming requests → bucket
Bucket leaks requests at fixed rate
```

Redis Structure:

```
List
Key: rl:leaky:{ip}
```

Pros:

* Smooth traffic output

Cons:

* Queue management complexity
* Rarely used compared to Token Bucket.

---

# Redis Data Structures Used

| Algorithm      | Redis Structure |
| -------------- | --------------- |
| Fixed Window   | String counter  |
| Sliding Window | Sorted Set      |
| Token Bucket   | Hash            |
| Leaky Bucket   | List            |

---

# Project Structure

```
rate-limiter-golang
│
├── cmd
│   └── server
│       └── main.go
│
├── internal
│   ├── algorithms
│   │   ├── fixed_window.go
│   │   ├── sliding_window_log.go
│   │   ├── token_bucket.go
│   │   └── leaky_bucket.go
│   │
│   ├── middleware
│   │   └── ratelimiter.go
│   │
│   └── storage
│       └── redis.go
│
├── docker-compose.yml
└── README.md
```

---

# Running the Project

### Start Redis

```
docker compose up -d
```

Redis runs on:

```
localhost:6379
```

RedisInsight UI:

```
http://localhost:8001
```

---

### Run the Server

```
go run cmd/server/main.go
```

Server runs on:

```
localhost:8080
```

---

# Testing Rate Limiting

Send requests using Postman or curl:

```
GET http://localhost:8080/api
```

If the request limit is exceeded, the server returns:

```
HTTP 429 Too Many Requests
```

---

# Example Redis Keys

Example keys visible in Redis:

```
rl:ip:127.0.0.1
rl:token:127.0.0.1
rl:leaky:127.0.0.1
```

---

# Future Improvements

Possible improvements for production environments:

* Redis Lua scripts for atomic rate limiting
* Pluggable rate limiter interface
* Distributed rate limiting across multiple servers
* Dynamic configuration via database
* Rate limits per API endpoint
* Rate limits per user or API key

---

# Learning Outcomes

This project demonstrates:

* Multiple rate limiting algorithms
* Redis integration in Golang
* Distributed state management
* Middleware design
* API protection techniques

---

# References

* Redis documentation
* API Gateway rate limiting techniques
* Distributed systems design patterns
