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
<img width="1055" height="240" alt="Screenshot 2026-02-04 at 12 21 06 PM" src="https://github.com/user-attachments/assets/0dfc8ce3-a5b3-4a23-9ce3-da74c6ccf856" />

<img width="1055" height="240" alt="Screenshot 2026-02-04 at 12 23 00 PM" src="https://github.com/user-attachments/assets/acf88f54-5703-488a-9f01-5e60ebe23377" />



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


### What happens on timeout?

When Service B calls Service A, it sets a **2-second timeout** using Go's `context.WithTimeout` and `http.Client.Timeout`. If Service A takes longer than 2 seconds to respond (due to network latency, slow processing, or being overloaded):

1. The HTTP request is **automatically cancelled** after 2 seconds
2. The `client.Do(req)` call returns an error with message like: `context deadline exceeded`
3. Service B catches this error and returns an **HTTP 503 (Service Unavailable)** response to the client
4. The error is logged with the service name and latency information

Example timeout scenario:
```json
{
  "error": "Service A is unavailable: context deadline exceeded",
  "service": "ServiceB"
}
```

This prevents Service B from hanging indefinitely while waiting for a slow or unresponsive upstream service.

### What happens if Service A is down?

When Service A is completely down (not running or unreachable):

1. Service B attempts to connect to `http://localhost:8080/echo` (or `http://service_a:8080/echo` in Docker)
2. The connection is **immediately refused** since no server is listening on that port
3. The `client.Do(req)` call returns an error: `dial tcp 127.0.0.1:8080: connect: connection refused`
4. Service B returns an **HTTP 503 (Service Unavailable)** response with a clear error message
5. The failure is logged with `[ServiceB] ERROR: Service A is unavailable: ...`

Example response when Service A is down:
```json
{
  "error": "Service A is unavailable: Get \"http://localhost:8080/echo?msg=hello\": dial tcp 127.0.0.1:8080: connect: connection refused",
  "service": "ServiceB"
}
```

This demonstrates **fault tolerance** - Service B gracefully degrades instead of crashing when its dependency is unavailable.

### What do your logs show, and how would you debug?

**Log Format:**
Both services use structured logging that includes:
- **Service name** (`[ServiceA]` or `[ServiceB]`)
- **HTTP method and endpoint** (`GET /echo`, `GET /call-echo`)
- **Response status code** (`Status: 200`, `Status: 503`)
- **Request latency** (`Latency: 5.2ms`)

**Example Success Logs:**
```
[ServiceA] GET /echo - Status: 200 - Latency: 50µs
[ServiceB] GET /call-echo - Status: 200 - Latency: 5.2ms
```

**Example Failure Logs:**
```
[ServiceB] ERROR: Service A is unavailable: dial tcp 127.0.0.1:8080: connect: connection refused
[ServiceB] GET /call-echo - Status: 503 - Latency: 1.2ms
```

**How to Debug:**

1. **Check if services are running:**
   ```bash
   # For Docker
   docker-compose ps
   
   # For local
   lsof -i :8080  # Check Service A
   lsof -i :8081  # Check Service B
   ```

2. **View real-time logs:**
   ```bash
   # Docker logs
   docker-compose logs -f
   
   # Or for specific service
   docker-compose logs -f service_a
   docker-compose logs -f service_b
   ```

3. **Test endpoints individually:**
   ```bash
   # Test Service A directly
   curl http://127.0.0.1:8080/health
   curl "http://127.0.0.1:8080/echo?msg=test"
   
   # Test Service B
   curl http://127.0.0.1:8081/health
   curl "http://127.0.0.1:8081/call-echo?msg=test"
   ```

4. **Check network connectivity (Docker):**
   ```bash
   docker network ls
   docker network inspect 273-assignment_1_distributed-network
   ```

5. **Look for patterns in logs:**
   - `Status: 503` indicates upstream failures
   - `ERROR:` prefix indicates logged errors
   - High latency values may indicate network or performance issues
   - `connection refused` means the target service is not running
