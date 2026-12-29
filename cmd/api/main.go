package main

import (
	"log"
	"net/http"

	"github.com/prajat/stock-dashboard/internal/server"
)

func main() {
	broker := server.NewBroker()

	// startTicker for generating random stock data.
	server.StartTicker(broker)

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("static")))
	mux.HandleFunc("/events", server.HandleSSE(broker))
	srv := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	log.Println("Server Started on :8080")
	log.Println("Dashboard: http://localhost:8080/")
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal("Server Failed")
	}
}
