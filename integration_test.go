// integration_test.go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Integration test helper functions

func makeRequest(t *testing.T, server *Server, method, path string, body interface{}) *httptest.ResponseRecorder {
	var req *http.Request

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("Failed to marshal body: %v", err)
		}
		req = httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
	} else {
		req = httptest.NewRequest(method, path, nil)
	}

	w := httptest.NewRecorder()
	server.ServeHTTP(w, req)
	return w
}

func decodeResponse(t *testing.T, w *httptest.ResponseRecorder) Response {
	var resp Response
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	return resp
}

// Integration Tests

func TestIntegration_CompleteWorkflow(t *testing.T) {
	server := NewServer()

	// Test 1: Store a value
	t.Run("Store value", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodPost, "/store", StoreRequest{
			Key:   "user:123",
			Value: "John Doe",
		})

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		resp := decodeResponse(t, w)
		if !resp.Success {
			t.Error("Expected success to be true")
		}
	})

	// Test 2: Retrieve the value
	t.Run("Retrieve value", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodGet, "/retrieve?key=user:123", nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		resp := decodeResponse(t, w)
		if !resp.Success {
			t.Error("Expected success to be true")
		}

		data := resp.Data.(map[string]interface{})
		if data["value"] != "John Doe" {
			t.Errorf("Expected 'John Doe', got %v", data["value"])
		}
	})

	// Test 3: List all keys
	t.Run("List keys", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodGet, "/list", nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		resp := decodeResponse(t, w)
		if !resp.Success {
			t.Error("Expected success to be true")
		}

		data := resp.Data.(map[string]interface{})
		keys := data["keys"].([]interface{})
		if len(keys) != 1 {
			t.Errorf("Expected 1 key, got %d", len(keys))
		}
	})

	// Test 4: Delete the value
	t.Run("Delete value", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodDelete, "/delete?key=user:123", nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		resp := decodeResponse(t, w)
		if !resp.Success {
			t.Error("Expected success to be true")
		}
	})

	// Test 5: Verify deletion
	t.Run("Verify deletion", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodGet, "/retrieve?key=user:123", nil)

		if w.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", w.Code)
		}
	})
}

func TestIntegration_MultipleUsers(t *testing.T) {
	server := NewServer()

	users := []struct {
		key   string
		value string
	}{
		{"user:1", "Alice"},
		{"user:2", "Bob"},
		{"user:3", "Charlie"},
	}

	// Store multiple users
	t.Run("Store multiple users", func(t *testing.T) {
		for _, user := range users {
			w := makeRequest(t, server, http.MethodPost, "/store", StoreRequest{
				Key:   user.key,
				Value: user.value,
			})

			if w.Code != http.StatusOK {
				t.Errorf("Failed to store %s: status %d", user.key, w.Code)
			}
		}
	})

	// Verify all users exist
	t.Run("Verify all users", func(t *testing.T) {
		for _, user := range users {
			w := makeRequest(t, server, http.MethodGet, fmt.Sprintf("/retrieve?key=%s", user.key), nil)

			if w.Code != http.StatusOK {
				t.Errorf("Failed to retrieve %s: status %d", user.key, w.Code)
			}

			resp := decodeResponse(t, w)
			data := resp.Data.(map[string]interface{})
			if data["value"] != user.value {
				t.Errorf("Expected %s, got %v", user.value, data["value"])
			}
		}
	})

	// List should contain all users
	t.Run("List all users", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodGet, "/list", nil)

		resp := decodeResponse(t, w)
		data := resp.Data.(map[string]interface{})
		keys := data["keys"].([]interface{})

		if len(keys) != len(users) {
			t.Errorf("Expected %d keys, got %d", len(users), len(keys))
		}
	})
}

func TestIntegration_UpdateValue(t *testing.T) {
	server := NewServer()

	key := "config:theme"

	// Store initial value
	t.Run("Store initial value", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodPost, "/store", StoreRequest{
			Key:   key,
			Value: "dark",
		})

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})

	// Update value
	t.Run("Update value", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodPost, "/store", StoreRequest{
			Key:   key,
			Value: "light",
		})

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}
	})

	// Verify updated value
	t.Run("Verify updated value", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodGet, fmt.Sprintf("/retrieve?key=%s", key), nil)

		resp := decodeResponse(t, w)
		data := resp.Data.(map[string]interface{})

		if data["value"] != "light" {
			t.Errorf("Expected 'light', got %v", data["value"])
		}
	})
}

func TestIntegration_ConcurrentOperations(t *testing.T) {
	server := NewServer()

	numGoroutines := 50
	done := make(chan bool, numGoroutines)

	// Concurrent stores
	t.Run("Concurrent stores", func(t *testing.T) {
		for i := 0; i < numGoroutines; i++ {
			go func(n int) {
				key := fmt.Sprintf("key:%d", n)
				value := fmt.Sprintf("value:%d", n)

				w := makeRequest(t, server, http.MethodPost, "/store", StoreRequest{
					Key:   key,
					Value: value,
				})

				if w.Code != http.StatusOK {
					t.Errorf("Expected status 200, got %d", w.Code)
				}

				done <- true
			}(i)
		}

		// Wait for all goroutines
		for i := 0; i < numGoroutines; i++ {
			<-done
		}
	})

	// Verify all keys exist
	t.Run("Verify all keys", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodGet, "/list", nil)

		resp := decodeResponse(t, w)
		data := resp.Data.(map[string]interface{})
		keys := data["keys"].([]interface{})

		if len(keys) != numGoroutines {
			t.Errorf("Expected %d keys, got %d", numGoroutines, len(keys))
		}
	})
}

func TestIntegration_ErrorScenarios(t *testing.T) {
	server := NewServer()

	t.Run("Retrieve non-existent key", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodGet, "/retrieve?key=nonexistent", nil)

		if w.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", w.Code)
		}
	})

	t.Run("Delete non-existent key", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodDelete, "/delete?key=nonexistent", nil)

		if w.Code != http.StatusNotFound {
			t.Errorf("Expected status 404, got %d", w.Code)
		}
	})

	t.Run("Store with empty key", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodPost, "/store", StoreRequest{
			Key:   "",
			Value: "value",
		})

		if w.Code != http.StatusBadRequest {
			t.Errorf("Expected status 400, got %d", w.Code)
		}
	})

	t.Run("Invalid method on store", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodGet, "/store", nil)

		if w.Code != http.StatusMethodNotAllowed {
			t.Errorf("Expected status 405, got %d", w.Code)
		}
	})
}

func TestIntegration_HealthCheck(t *testing.T) {
	server := NewServer()

	t.Run("Health endpoint responds", func(t *testing.T) {
		w := makeRequest(t, server, http.MethodGet, "/health", nil)

		if w.Code != http.StatusOK {
			t.Errorf("Expected status 200, got %d", w.Code)
		}

		resp := decodeResponse(t, w)
		if !resp.Success {
			t.Error("Expected success to be true")
		}
	})
}

// Benchmark tests

func BenchmarkIntegration_StoreAndRetrieve(b *testing.B) {
	server := NewServer()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		key := fmt.Sprintf("key:%d", i)
		value := fmt.Sprintf("value:%d", i)

		// Store
		makeRequest(nil, server, http.MethodPost, "/store", StoreRequest{
			Key:   key,
			Value: value,
		})

		// Retrieve
		makeRequest(nil, server, http.MethodGet, fmt.Sprintf("/retrieve?key=%s", key), nil)
	}
}

func BenchmarkIntegration_ConcurrentWrites(b *testing.B) {
	server := NewServer()

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			key := fmt.Sprintf("key:%d:%d", time.Now().UnixNano(), i)
			value := fmt.Sprintf("value:%d", i)

			makeRequest(nil, server, http.MethodPost, "/store", StoreRequest{
				Key:   key,
				Value: value,
			})
			i++
		}
	})
}
