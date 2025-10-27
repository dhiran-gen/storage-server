// server_test.go
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Unit Tests for Storage

func TestStorage_SetAndGet(t *testing.T) {
	storage := NewStorage()

	storage.Set("key1", "value1")

	val, exists := storage.Get("key1")
	if !exists {
		t.Error("Expected key to exist")
	}
	if val != "value1" {
		t.Errorf("Expected value1, got %s", val)
	}
}

func TestStorage_GetNonExistent(t *testing.T) {
	storage := NewStorage()

	_, exists := storage.Get("nonexistent")
	if exists {
		t.Error("Expected key to not exist")
	}
}

func TestStorage_Delete(t *testing.T) {
	storage := NewStorage()
	storage.Set("key1", "value1")

	deleted := storage.Delete("key1")
	if !deleted {
		t.Error("Expected delete to return true")
	}

	_, exists := storage.Get("key1")
	if exists {
		t.Error("Expected key to be deleted")
	}
}

func TestStorage_DeleteNonExistent(t *testing.T) {
	storage := NewStorage()

	deleted := storage.Delete("nonexistent")
	if deleted {
		t.Error("Expected delete to return false for non-existent key")
	}
}

func TestStorage_List(t *testing.T) {
	storage := NewStorage()
	storage.Set("key1", "value1")
	storage.Set("key2", "value2")
	storage.Set("key3", "value3")

	keys := storage.List()
	if len(keys) != 3 {
		t.Errorf("Expected 3 keys, got %d", len(keys))
	}
}

func TestStorage_Clear(t *testing.T) {
	storage := NewStorage()
	storage.Set("key1", "value1")
	storage.Set("key2", "value2")

	storage.Clear()

	keys := storage.List()
	if len(keys) != 0 {
		t.Errorf("Expected 0 keys after clear, got %d", len(keys))
	}
}

func TestStorage_Concurrent(t *testing.T) {
	storage := NewStorage()
	done := make(chan bool)

	// Concurrent writes
	for i := 0; i < 100; i++ {
		go func(n int) {
			storage.Set(string(rune(n)), string(rune(n)))
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 100; i++ {
		<-done
	}

	keys := storage.List()
	if len(keys) != 100 {
		t.Errorf("Expected 100 keys, got %d", len(keys))
	}
}

// Unit Tests for HTTP Handlers

func TestHandleStore_Success(t *testing.T) {
	server := NewServer()

	reqBody := StoreRequest{
		Key:   "testkey",
		Value: "testvalue",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/store", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp Response
	json.NewDecoder(w.Body).Decode(&resp)

	if !resp.Success {
		t.Error("Expected success to be true")
	}
}

func TestHandleStore_EmptyKey(t *testing.T) {
	server := NewServer()

	reqBody := StoreRequest{
		Key:   "",
		Value: "testvalue",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/store", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleStore_InvalidJSON(t *testing.T) {
	server := NewServer()

	req := httptest.NewRequest(http.MethodPost, "/store", bytes.NewBufferString("invalid json"))
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleStore_WrongMethod(t *testing.T) {
	server := NewServer()

	req := httptest.NewRequest(http.MethodGet, "/store", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status 405, got %d", w.Code)
	}
}

func TestHandleRetrieve_Success(t *testing.T) {
	server := NewServer()
	server.storage.Set("testkey", "testvalue")

	req := httptest.NewRequest(http.MethodGet, "/retrieve?key=testkey", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp Response
	json.NewDecoder(w.Body).Decode(&resp)

	if !resp.Success {
		t.Error("Expected success to be true")
	}
}

func TestHandleRetrieve_NotFound(t *testing.T) {
	server := NewServer()

	req := httptest.NewRequest(http.MethodGet, "/retrieve?key=nonexistent", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestHandleRetrieve_MissingKey(t *testing.T) {
	server := NewServer()

	req := httptest.NewRequest(http.MethodGet, "/retrieve", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestHandleDelete_Success(t *testing.T) {
	server := NewServer()
	server.storage.Set("testkey", "testvalue")

	req := httptest.NewRequest(http.MethodDelete, "/delete?key=testkey", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	_, exists := server.storage.Get("testkey")
	if exists {
		t.Error("Expected key to be deleted")
	}
}

func TestHandleDelete_NotFound(t *testing.T) {
	server := NewServer()

	req := httptest.NewRequest(http.MethodDelete, "/delete?key=nonexistent", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Errorf("Expected status 404, got %d", w.Code)
	}
}

func TestHandleList_Success(t *testing.T) {
	server := NewServer()
	server.storage.Set("key1", "value1")
	server.storage.Set("key2", "value2")

	req := httptest.NewRequest(http.MethodGet, "/list", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp Response
	json.NewDecoder(w.Body).Decode(&resp)

	if !resp.Success {
		t.Error("Expected success to be true")
	}
}

func TestHandleHealth(t *testing.T) {
	server := NewServer()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()

	server.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var resp Response
	json.NewDecoder(w.Body).Decode(&resp)

	if !resp.Success {
		t.Error("Expected success to be true")
	}
}
