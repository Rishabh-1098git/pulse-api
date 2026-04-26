# Pulse API — API Health Monitor

A lightweight backend tool built in **Go** that continuously monitors the uptime and response time of any HTTP API endpoint.

---

## What it does

- Register any API URL you want to monitor
- Automatically checks each endpoint every **30 seconds** in the background (goroutine + ticker)
- Records whether the API is `up` or `down`, and how long it took to respond
- Exposes a clean REST API to fetch targets and their check history
- Comes with a simple **HTML dashboard** to visualize status in the browser

---

## Tech Stack

| Layer | Tech |
|-------|------|
| Language | Go (standard library `net/http`) |
| Database | PostgreSQL |
| Containerization | Docker + Docker Compose |
| Frontend | Vanilla HTML + JS dashboard |

---

## Architecture

```
Client / Dashboard
       │
       ▼
  HTTP Server (:8080)
       │
  ┌────┴────────────────────────┐
  │  Handlers (REST API)        │
  │  POST /targets              │
  │  GET  /targets              │
  │  GET  /targets/{id}/history │
  └────┬────────────────────────┘
       │
  ┌────▼────────────────┐    ┌──────────────────────────────┐
  │  Store (PostgreSQL) │    │  Checker (Goroutine)         │
  │  - targets table    │◄───│  Ticker: every 30 sec        │
  │  - check_results    │    │  HTTP GET each target URL    │
  └─────────────────────┘    │  Saves status + latency (ms) │
                             └──────────────────────────────┘
```

---

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/targets` | Register a new URL to monitor |
| `GET` | `/targets` | List all registered targets |
| `GET` | `/targets/{id}/history` | Get last 20 check results for a target |

### Example — Add a target

```bash
curl -X POST http://localhost:8080/targets \
  -H "Content-Type: application/json" \
  -d '{"name": "GitHub", "url": "https://github.com"}'
```

### Example — Get history

```bash
curl http://localhost:8080/targets/1/history
```

---

## Run Locally

**Prerequisites:** Docker, Go 1.21+

```bash
# 1. Start PostgreSQL
docker-compose up -d

# 2. Run the server
go run main.go

# 3. Open dashboard
open dashboard.html
```

---

## Project Structure

```
pulse-api/
├── main.go              # Entry point — server + routes
├── checker/
│   └── checker.go       # Background goroutine — polls APIs every 30s
├── handler/
│   └── target.go        # HTTP handlers for REST API
├── model/
│   ├── target.go        # Target struct
│   └── check_result.go  # CheckResult struct
├── store/
│   ├── db.go            # PostgreSQL connection + table creation
│   └── store.go         # DB queries (CRUD)
├── config/
│   └── config.go        # DB URL config
├── middleware/
│   └── cors.go          # CORS middleware
├── docker-compose.yml   # PostgreSQL container
└── dashboard.html       # Simple frontend UI
```

---

## Today's Learnings — 27 April 2026

Building this project from scratch in Go taught me a lot about how real backend systems are structured:

### Goroutines & Tickers
Using `go checker.Start(db)` runs the health check loop in the background without blocking the HTTP server. `time.NewTicker(30 * time.Second)` fires every 30 seconds cleanly — this is how real monitoring tools like UptimeRobot work under the hood.

### Clean Package Structure
Go enforces a discipline of separating concerns into packages — `handler`, `store`, `checker`, `model`, `config`. This makes each layer independently testable and easy to reason about.

### Raw `net/http` (no framework)
Instead of using a framework like Gin or Echo, this project uses Go's standard library `net/http`. It shows how routing, method switching, and JSON encoding work at the foundational level — building blocks that every framework sits on top of.

### PostgreSQL with `database/sql`
Used raw `database/sql` with the `lib/pq` driver — writing actual SQL queries (`INSERT`, `SELECT`, `RETURNING`) instead of relying on an ORM. This gives a clear mental model of what queries are actually hitting the DB.

### CORS Middleware
Wrapping the mux with a custom CORS middleware allows the HTML dashboard (served as a local file) to call the Go server without browser security errors.

---

## What's Next

- [ ] Add DELETE endpoint for targets
- [ ] Email / Slack alerts when an API goes down
- [ ] Dockerize the Go app itself (multi-stage build)
- [ ] Add authentication (API key header)
- [ ] Deploy to cloud (Railway / Render / AWS EC2)

---

*Built with Go as part of a backend learning series.*
