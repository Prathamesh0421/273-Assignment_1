# CMPE 273 – Week 1 Lab 1: Distributed System

A tiny, locally distributed system with two Go services that communicate over HTTP, containerized with Docker.

## Architecture

```
┌─────────────────┐         HTTP          ┌─────────────────┐
│   Service B     │ ───────────────────▶ │   Service A     │
│   (Client)      │                       │   (Echo API)    │
│   Port 8081     │ ◀─────────────────── │   Port 8080     │
└─────────────────┘                       └─────────────────┘
        │                                         │
        ▼                                         ▼
   /health                                   /health
   /call-echo?msg=...                        /echo?msg=...
```

## Services

### Service A (Echo API) - Port 8080
- `GET /health` → Returns `{"status":"ok"}`
- `GET /echo?msg=<message>` → Returns `{"echo":"<message>"}`

### Service B (Client) - Port 8081
- `GET /health` → Returns `{"status":"ok"}`
- `GET /call-echo?msg=<message>` → Calls Service A's `/echo` endpoint and returns a combined response
  - **Timeout**: 2 seconds when calling Service A
  - **Error Handling**: Returns HTTP 503 when Service A is unavailable

## How to Run

### Option 1: Using Docker (Recommended)

```bash
# Start both services
docker-compose up --build

# Stop services
docker-compose down
```

### Option 2: Running Locally (Without Docker)

Open two terminal windows:

**Terminal 1 - Start Service A:**
```bash
go run service_a/main.go
```

**Terminal 2 - Start Service B:**
```bash
go run service_b/main.go
```
<img width="1057" height="231" alt="Screenshot 2026-02-03 at 11 15 23 PM" src="https://github.com/user-attachments/assets/f2e33bc0-386b-4328-902d-3337a775df27" />


## Testing

### Success Scenario

With both services running:

```bash
# Test Service A health
curl http://127.0.0.1:8080/health
# Expected: {"status":"ok"}

# Test Service A echo
curl "http://127.0.0.1:8080/echo?msg=hello"
# Expected: {"echo":"hello"}

# Test Service B health
curl http://127.0.0.1:8081/health
# Expected: {"status":"ok"}

# Test Service B call-echo (calls Service A)
curl "http://127.0.0.1:8081/call-echo?msg=hello"
# Expected: {"service":"ServiceB","message":"hello","upstream":"hello","latency":"..."}
```

### Failure Scenario

1. Stop Service A (Ctrl+C or `docker-compose stop service_a`)
2. Call Service B:

```bash
curl "http://127.0.0.1:8081/call-echo?msg=hello"
# Expected: HTTP 503
# Response: {"error":"Service A is unavailable: ...","service":"ServiceB"}
```

Service B logs will show:
```
[ServiceB] ERROR: Service A is unavailable: ...
[ServiceB] GET /call-echo - Status: 503 - Latency: ...
```

## Sample Output

### Success Output
```
$ curl "http://127.0.0.1:8081/call-echo?msg=hello"
{"service":"ServiceB","message":"hello","upstream":"hello","latency":"1.234ms"}
```
<img width="755" height="181" alt="Screenshot 2026-02-03 at 11 20 02 PM" src="https://github.com/user-attachments/assets/7870f87c-91c8-4288-a372-cfe19878eaec" />


### Failure Output (Service A Down)
```
$ curl "http://127.0.0.1:8081/call-echo?msg=hello"
{"error":"Service A is unavailable: Get \"http://localhost:8080/echo?msg=hello\": dial tcp 127.0.0.1:8080: connect: connection refused","service":"ServiceB"}
```

<img width="1419" height="240" alt="Screenshot 2026-02-03 at 11 25 20 PM" src="https://github.com/user-attachments/assets/ad478172-2b53-4b2c-8a54-5748065577d6" />


## What Makes This Distributed?

This system is considered **distributed** because it consists of two independent processes (Service A and Service B) that communicate over a network using HTTP. Each service runs in its own address space, has its own lifecycle, and can fail independently of the other. Service B depends on Service A but gracefully handles Service A's unavailability by returning a 503 error and logging the failure. This demonstrates key distributed systems concepts: **network communication**, **independent failure modes**, **timeout handling**, and **fault tolerance**. In a real-world scenario, these services could run on different machines or containers, making the distributed nature explicit.

## Logging

Both services log every request with:
- Service name
- HTTP method and endpoint
- Response status code
- Request latency

Example logs:
```
[ServiceA] 2024/01/15 10:30:00 Starting server on :8080
[ServiceA] GET /echo - Status: 200 - Latency: 50µs

[ServiceB] 2024/01/15 10:30:00 Starting server on :8081
[ServiceB] GET /call-echo - Status: 200 - Latency: 2.5ms
```

## Project Structure

```
.
├── docker-compose.yml     # Docker orchestration
├── go.mod                 # Go module definition
├── README.md              # This file
├── service_a/
│   ├── Dockerfile         # Docker build for Service A
│   └── main.go            # Service A source code
└── service_b/
    ├── Dockerfile         # Docker build for Service B
    └── main.go            # Service B source code
```
