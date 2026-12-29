package server

import (
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

// Event stores four Server Sent Events(SSE) fields.
type Event struct {
	ID    string
	Event string
	Data  string // payload
	Retry int
}

// format serialise the Event into SSE format.
func (e Event) format() string {
	var s string
	if e.ID != "" {
		s += fmt.Sprintf("id: %s\n", e.ID)
	}
	if e.Event != "" {
		s += fmt.Sprintf("event: %s\n", e.Event)
	}
	if e.Retry > 0 {
		s += fmt.Sprintf("retry: %d\n", e.Retry)
	}
	s += fmt.Sprintf("data: %s\n\n", e.Data)
	return s
}

// Broker manages client connection and subscriptions.
type Broker struct {
	mu      sync.RWMutex
	clients map[chan Event]bool
}

// NewBroker returns a broker with initialised clients.
func NewBroker() *Broker {
	return &Broker{clients: make(map[chan Event]bool)}
}

// Subscribe creates a new client.
func (b *Broker) Subscribe() chan Event {
	ch := make(chan Event, 10)
	b.mu.Lock()
	b.clients[ch] = true
	b.mu.Unlock()
	return ch
}

// Unsubscribe removes the client from the clients map.
func (b *Broker) Unsubscribe(ch chan Event) {
	b.mu.Lock()
	delete(b.clients, ch)
	close(ch)
	b.mu.Unlock()
}

// Publish send events to connected clients.
func (b *Broker) Publish(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for ch := range b.clients {
		select {
		case ch <- event:
		default:
		}
	}
}

func HandleSSE(broker *Broker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.Header().Set("Access-Control-Allow-Origin", "*")

		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming not supported", http.StatusInternalServerError)
			return
		}

		ch := broker.Subscribe()
		defer broker.Unsubscribe(ch)

		for {
			select {
			case event := <-ch:
				fmt.Fprint(w, event.format())
				flusher.Flush()
			case <-r.Context().Done():
				return
			}
		}
	}
}

var symbols = []string{"AAPL", "GOOG", "MSFT", "AMZN", "TSLA"}

func StartTicker(broker *Broker) {
	counter, ticker := 0, time.NewTicker(1*time.Second)
	go func() {
		for range ticker.C {
			counter++
			symbol := symbols[rand.Intn(len(symbols))]
			price := 100 + rand.Float64()*200
			broker.Publish(Event{
				ID:    fmt.Sprintf("%d", counter),
				Event: "stock-update",
				Data: fmt.Sprintf(`{"symbol": "%s", "price": %.2f, "time": "%s"}`,
					symbol,
					price,
					time.Now().Format(time.RFC3339),
				),
			})
		}
	}()
}
