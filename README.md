# Stock Dashboard

A lightweight, real-time stock ticker dashboard built in **Go** to demonstrate **Server-Sent Events (SSE)** in action. It uses a zero-dependency standard library backend to stream simulated stock price updates to connected clients over a persistent HTTP connection.

## Features

- **Real-Time Streaming:** Pushes live stock updates every second using the Server-Sent Events (`text/event-stream`) protocol.
- **Thread-Safe Broker:** Manages concurrent client subscriptions and broadcasts events safely using Go channels and `sync.RWMutex`.
- **Non-Blocking Broadcasts:** Prevents slow or unresponsive clients from blocking the event stream using buffered channels and non-blocking `select` statements.
- **Graceful Disconnection:** Automatically unsubscribes clients and cleans up resources when a request context is canceled (`r.Context().Done()`).
- **Zero External Dependencies:** Built entirely with the Go standard library.

## Project Structure

Based on the current module layout, the repository is organized as follows:

```text
stock-dashboard/
├── cmd/
│   └── api/
│       └── main.go         # Application entry point & HTTP server setup
├── internal/
│   └── server/
│       └── server.go       # SSE Broker, HTTP handler, Event formatting, & Ticker
├── static/                 # Frontend dashboard assets (HTML/CSS/JS)
├── go.mod                  # Go module definition
├── Makefile                # Build & run shortcuts
└── README.md
```

## Prerequisites

- **Go**: `1.27.5` or compatible (check your version with `go version`)
- **Make** _(optional)_: For using the included `Makefile` shortcuts

## Getting Started

### 1. Clone the repository

```bash
git clone https://github.com/prajat/stock-dashboard.git
cd stock-dashboard
```

### 2. Run the application

Using **Make**:

```bash
make run
```

Or directly with the **Go CLI**:

```bash
go run ./cmd/api
```

### 3. Open the dashboard

Once running, navigate to:

- **Dashboard UI:** [http://localhost:8080/](http://localhost:8080/)
- **SSE Stream Endpoint:** [http://localhost:8080/events](http://localhost:8080/events)

## How It Works

### SSE Event Stream (`/events`)

The server exposes an HTTP endpoint at `/events` that sets the required SSE headers:

- `Content-Type: text/event-stream`
- `Cache-Control: no-cache`
- `Connection: keep-alive`
- `Access-Control-Allow-Origin: *`

### Event Format

Every second, `StartTicker` generates a random price between `100.00` and `300.00` for one of five tracked symbols (`AAPL`, `GOOG`, `MSFT`, `AMZN`, `TSLA`). The event is serialized into the standard SSE wire format:

```text
id: 1
event: stock-update
data: {"symbol": "AAPL", "price": 174.32, "time": "2026-12-29T18:52:00Z"}
```

### Testing with `curl`

You can inspect the raw event stream directly from your terminal without opening a browser:

```bash
curl -N http://localhost:8080/events
```

### Consuming in the Browser

In your frontend JavaScript (`static/`), subscribe to the stream using the native `EventSource` API:

```javascript
const eventSource = new EventSource("/events");

eventSource.addEventListener("stock-update", (event) => {
  const data = JSON.parse(event.data);
  console.log(`${data.symbol}: $${data.price} at ${data.time}`);
});

eventSource.onerror = (err) => {
  console.error("SSE connection error:", err);
};
```
