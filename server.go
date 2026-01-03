package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

type Server struct {
	mu       sync.Mutex
	data     map[string]string
	requests int
	stopCh   chan struct{}
}

func NewServer() *Server {
	return &Server{
		data:   make(map[string]string),
		stopCh: make(chan struct{}),
	}
}

func (s *Server) postDataHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests++
	s.mu.Unlock()

	var body map[string]string
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	for k, v := range body {
		s.data[k] = v
	}
	s.mu.Unlock()

	w.WriteHeader(http.StatusCreated)
}

func (s *Server) getDataHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests++

	copyData := make(map[string]string)
	for k, v := range s.data {
		copyData[k] = v
	}
	s.mu.Unlock()

	json.NewEncoder(w).Encode(copyData)
}

func (s *Server) deleteDataHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.requests++
	delete(s.data, r.PathValue("key"))
	s.mu.Unlock()

	w.WriteHeader(http.StatusOK)
}

func (s *Server) statsHandler(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	stats := map[string]int{
		"requests": s.requests,
		"db_size":  len(s.data),
	}
	s.mu.Unlock()

	json.NewEncoder(w).Encode(stats)
}

func (s *Server) backgroundWorker() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.mu.Lock()
			fmt.Printf(
				"Server status | Requests: %d | DB size: %d\n",
				s.requests,
				len(s.data),
			)
			s.mu.Unlock()

		case <-s.stopCh:
			fmt.Println("Background worker stopped")
			return
		}
	}
}
