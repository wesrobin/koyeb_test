package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	flag.Parse()
	log.SetFlags(log.LstdFlags | log.Lshortfile) // Logs of format yyyy/mm/dd hh:mm:ss *.go:23 'log'

	log.Println("Starting Live Logging Service")

	// Set up routes
	http.HandleFunc("/ws-echo", echo)
	http.HandleFunc("/health", healthcheck)

	// Handle graceful shutdown
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
		<-sigChan

		log.Println("Shutting down gracefully...")
		os.Exit(0)
	}()

	log.Printf("Server starting on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func healthcheck(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte("all good homie"))
	if err != nil {
		log.Println("write:", err)
	}
}
