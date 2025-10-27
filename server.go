// server.go
package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"sync"
)

// Storage represents an in-memory key-value store
type Storage struct {
	mu   sync.RWMutex
	data map[string]string
}

// NewStorage creates a new Storage instance
func NewStorage() *Storage {
	return &Storage{
		data: make(map[string]string),
	}
}

// Get retrieves a value by key
func (s *Storage) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, exists := s.data[key]
	return val, exists
}

// Set stores a key-value pair
func (s *Storage) Set(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

// Delete removes a key-value pair
func (s *Storage) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.data[key]
	if exists {
		delete(s.data, key)
	}
	return exists
}

// List returns all keys
func (s *Storage) List() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for k := range s.data {
		keys = append(keys, k)
	}
	return keys
}

// Clear removes all data
func (s *Storage) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]string)
}

// Server represents the HTTP server
type Server struct {
	storage *Storage
	mux     *http.ServeMux
}

// NewServer creates a new Server instance
func NewServer() *Server {
	s := &Server{
		storage: NewStorage(),
		mux:     http.NewServeMux(),
	}
	s.routes()
	return s
}

// routes sets up the HTTP routes
func (s *Server) routes() {
	s.mux.HandleFunc("/store", s.handleStore)
	s.mux.HandleFunc("/retrieve", s.handleRetrieve)
	s.mux.HandleFunc("/delete", s.handleDelete)
	s.mux.HandleFunc("/list", s.handleList)
	s.mux.HandleFunc("/health", s.handleHealth)
}

// ServeHTTP implements http.Handler
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

type StoreRequest struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
}

func (s *Server) handleStore(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		s.respondJSON(w, http.StatusMethodNotAllowed, Response{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.respondJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Failed to read request body",
		})
		return
	}

	var req StoreRequest
	if err := json.Unmarshal(body, &req); err != nil {
		s.respondJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Invalid JSON",
		})
		return
	}

	if req.Key == "" {
		s.respondJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Key cannot be empty",
		})
		return
	}

	s.storage.Set(req.Key, req.Value)
	s.respondJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Value stored successfully",
	})
}

func (s *Server) handleRetrieve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.respondJSON(w, http.StatusMethodNotAllowed, Response{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		s.respondJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Key parameter is required",
		})
		return
	}

	value, exists := s.storage.Get(key)
	if !exists {
		s.respondJSON(w, http.StatusNotFound, Response{
			Success: false,
			Message: "Key not found",
		})
		return
	}

	s.respondJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    map[string]string{"key": key, "value": value},
	})
}

func (s *Server) handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		s.respondJSON(w, http.StatusMethodNotAllowed, Response{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		s.respondJSON(w, http.StatusBadRequest, Response{
			Success: false,
			Message: "Key parameter is required",
		})
		return
	}

	deleted := s.storage.Delete(key)
	if !deleted {
		s.respondJSON(w, http.StatusNotFound, Response{
			Success: false,
			Message: "Key not found",
		})
		return
	}

	s.respondJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Key deleted successfully",
	})
}

func (s *Server) handleList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		s.respondJSON(w, http.StatusMethodNotAllowed, Response{
			Success: false,
			Message: "Method not allowed",
		})
		return
	}

	keys := s.storage.List()
	s.respondJSON(w, http.StatusOK, Response{
		Success: true,
		Data:    map[string][]string{"keys": keys},
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.respondJSON(w, http.StatusOK, Response{
		Success: true,
		Message: "Server is healthy",
	})
}

func (s *Server) respondJSON(w http.ResponseWriter, status int, data Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func main() {
	server := NewServer()
	port := ":8080"

	log.Printf("Starting storage server on port %s", port)
	if err := http.ListenAndServe(port, server); err != nil {
		log.Fatal(err)
	}
}
