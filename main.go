package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
)

func main() {
	server := NewServer()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /data", server.postDataHandler)
	mux.HandleFunc("GET /data", server.getDataHandler)
	mux.HandleFunc("DELETE /data/{key}", server.deleteDataHandler)
	mux.HandleFunc("GET /stats", server.statsHandler)

	httpServer := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go server.backgroundWorker()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt)
		<-sigCh

		fmt.Println("\nShutting down server...")

		close(server.stopCh)

		httpServer.Close()
	}()

	fmt.Println("Server running on :8080")
	if err := httpServer.ListenAndServe(); err != nil {
		fmt.Println("Server stopped")
	}
}
