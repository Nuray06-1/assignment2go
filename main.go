package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	server := NewServer()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", server.postDataHandler)
	mux.HandleFunc("GET /data", server.getDataHandler)
	mux.HandleFunc("DELETE /data/{key}", server.deleteDataHandler)
	mux.HandleFunc("GET /stats", server.statsHandler)

	go server.backgroundWorker()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		<-sigCh
		fmt.Println("\nShutdown signal received")
		close(server.stopCh)
		os.Exit(0)
	}()

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", mux)
}
