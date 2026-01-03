# Assignment 2 — Basic Concurrent Web Server (Go)

**Student:** Nuray Nuraly
**Course:** Advanced Programming
**Assignment:** 2
**Group:** SE-2416

---

## Objective

Create a concurrent web server using Go that:

* Handles multiple HTTP requests
* Safely manages shared state using `sync.Mutex`
* Uses goroutines and `select` for background processing
* Implements basic REST API endpoints

---

## Technologies Used

* Go (version 1.22)
* `net/http`
* Goroutines
* `sync.Mutex`
* Channels
* `time.Ticker`

---

## Project Structure

```text
assignment2/
├── go.mod
├── main.go
└── server.go
```

* `main.go` — server startup and routing
* `server.go` — server logic, handlers, concurrency, background worker

---

## How to Run the Project

1. Make sure Go is installed:

```bash
go version
```

2. Run the server:

```bash
go run .
```

3. Server will start on:

```text
http://localhost:8080
```

---

## API Endpoints

### POST `/data`

Stores JSON key-value data in memory.

Example:

```bash
curl -X POST http://localhost:8080/data \
-H "Content-Type: application/json" \
-d '{"name":"Nuray"}'
```

---

### GET `/data`

Returns all stored data as JSON.

```bash
curl http://localhost:8080/data
```

---

### DELETE `/data/{key}`

Deletes a value by key.

```bash
curl -X DELETE http://localhost:8080/data/name
```

---

### GET `/stats`

Returns server statistics.

Example response:

```json
{
  "requests": 4,
  "db_size": 0
}
```

---

## Concurrency & Thread Safety

* Each HTTP request is handled in a separate goroutine by `net/http`
* Shared resources (`map`, request counter) are protected with `sync.Mutex`
* Prevents race conditions during concurrent access

---

## Background Worker

* Runs as a separate goroutine
* Logs server status every 5 seconds:

  * Total requests
  * Current database size
* Uses `select-case` with `time.Ticker` and a stop channel

---

## Graceful Behavior

* Background worker is controlled via channel
* Demonstrates goroutine coordination using `select`

---

## Assignment Requirements Coverage

* ✔ net/http web server
* ✔ Concurrent request handling
* ✔ Mutex-protected shared state
* ✔ REST API endpoints
* ✔ Background worker (goroutine)
* ✔ `select-case` usage
* ✔ In-memory data storage

---

## Testing

The server was tested using `curl` commands to verify all endpoints.

---

## Notes

This project was implemented individually and follows Clean Code principles while keeping the structure simple and understandable for educational purposes.
