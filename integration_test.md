# Complete Guide to Integration Testing in Go

## Table of Contents
1. [Introduction](#introduction)
2. [Unit Tests vs Integration Tests](#unit-tests-vs-integration-tests)
3. [Setting Up Integration Tests](#setting-up-integration-tests)
4. [Best Practices](#best-practices)
5. [Running Tests](#running-tests)
6. [Common Patterns](#common-patterns)

## Introduction

Integration testing verifies that different parts of your application work together correctly. Unlike unit tests that test individual components in isolation, integration tests validate the interaction between multiple components, including HTTP handlers, databases, external services, and business logic.

## Unit Tests vs Integration Tests

### Unit Tests
- Test individual functions or methods in isolation
- Mock external dependencies
- Fast execution
- Focus on logic correctness
- Example: Testing a single function

### Integration Tests
- Test multiple components working together
- Use real or test instances of dependencies
- Slower execution
- Focus on component interaction
- Example: Testing HTTP endpoints with real handlers

## Setting Up Integration Tests

### Project Structure
```
my-storage-server/
├── server.go              # Main application code
├── server_test.go         # Unit tests
├── integration_test.go    # Integration tests
├── go.mod
└── README.md
```

### Basic Integration Test Structure

```go
package main

import (
    "net/http/httptest"
    "testing"
)

func TestIntegration_FeatureName(t *testing.T) {
    // 1. Setup - Create server and dependencies
    server := NewServer()
    
    // 2. Execute - Perform actions
    t.Run("SubTest1", func(t *testing.T) {
        // Test specific scenario
    })
    
    t.Run("SubTest2", func(t *testing.T) {
        // Test another scenario
    })
    
    // 3. Cleanup (if needed)
    // Usually handled by defer or t.Cleanup()
}
```

## Best Practices

### 1. Use Test Fixtures and Helpers

Create helper functions to reduce code duplication:

```go
func makeRequest(t *testing.T, server *Server, method, path string, body interface{}) *httptest.ResponseRecorder {
    var req *http.Request
    
    if body != nil {
        jsonBody, _ := json.Marshal(body)
        req = httptest.NewRequest(method, path, bytes.NewBuffer(jsonBody))
    } else {
        req = httptest.NewRequest(method, path, nil)
    }
    
    w := httptest.NewRecorder()
    server.ServeHTTP(w, req)
    return w
}
```

### 2. Use Subtests for Related Scenarios

Organize related test cases using `t.Run()`:

```go
func TestIntegration_UserWorkflow(t *testing.T) {
    server := NewServer()
    
    t.Run("Create user", func(t *testing.T) {
        // Test creation
    })
    
    t.Run("Update user", func(t *testing.T) {
        // Test update
    })
    
    t.Run("Delete user", func(t *testing.T) {
        // Test deletion
    })
}
```

### 3. Test Complete Workflows

Integration tests should validate entire user workflows:

```go
func TestIntegration_CompleteWorkflow(t *testing.T) {
    server := NewServer()
    
    // Step 1: Store data
    w := makeRequest(t, server, "POST", "/store", data)
    assertStatus(t, w, http.StatusOK)
    
    // Step 2: Retrieve data
    w = makeRequest(t, server, "GET", "/retrieve?key=test", nil)
    assertStatus(t, w, http.StatusOK)
    
    // Step 3: Verify data
    resp := decodeResponse(t, w)
    assert(t, resp.Data == expectedData)
}
```

### 4. Test Error Scenarios

Always test error cases:

```go
func TestIntegration_ErrorHandling(t *testing.T) {
    server := NewServer()
    
    t.Run("Invalid input", func(t *testing.T) {
        w := makeRequest(t, server, "POST", "/store", invalidData)
        assertStatus(t, w, http.StatusBadRequest)
    })
    
    t.Run("Not found", func(t *testing.T) {
        w := makeRequest(t, server, "GET", "/retrieve?key=nonexistent", nil)
        assertStatus(t, w, http.StatusNotFound)
    })
}
```

### 5. Test Concurrency

Test concurrent operations to ensure thread safety:

```go
func TestIntegration_Concurrency(t *testing.T) {
    server := NewServer()
    numGoroutines := 100
    done := make(chan bool, numGoroutines)
    
    for i := 0; i < numGoroutines; i++ {
        go func(n int) {
            // Perform concurrent operation
            makeRequest(t, server, "POST", "/store", data)
            done <- true
        }(i)
    }
    
    // Wait for all goroutines
    for i := 0; i < numGoroutines; i++ {
        <-done
    }
    
    // Verify results
}
```

### 6. Use httptest for HTTP Testing

Go's `httptest` package is perfect for testing HTTP handlers:

```go
// Create a test server
server := NewServer()

// Create a test request
req := httptest.NewRequest(http.MethodGet, "/endpoint", nil)

// Create a response recorder
w := httptest.NewRecorder()

// Serve the request
server.ServeHTTP(w, req)

// Check the response
if w.Code != http.StatusOK {
    t.Errorf("Expected status 200, got %d", w.Code)
}
```

### 7. Clean State Between Tests

Ensure each test starts with a clean state:

```go
func TestIntegration_WithCleanup(t *testing.T) {
    server := NewServer()
    
    // Use t.Cleanup for automatic cleanup
    t.Cleanup(func() {
        server.storage.Clear()
    })
    
    // Or use defer
    defer server.storage.Clear()
    
    // Run tests...
}
```

### 8. Use Table-Driven Tests

For testing multiple scenarios with similar structure:

```go
func TestIntegration_TableDriven(t *testing.T) {
    server := NewServer()
    
    tests := []struct {
        name           string
        key            string
        value          string
        expectedStatus int
    }{
        {"Valid data", "key1", "value1", http.StatusOK},
        {"Empty key", "", "value", http.StatusBadRequest},
        {"Empty value", "key", "", http.StatusOK},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            w := makeRequest(t, server, "POST", "/store", StoreRequest{
                Key:   tt.key,
                Value: tt.value,
            })
            
            if w.Code != tt.expectedStatus {
                t.Errorf("Expected %d, got %d", tt.expectedStatus, w.Code)
            }
        })
    }
}
```

## Running Tests

### Run All Tests
```bash
go test -v
```

### Run Only Integration Tests
```bash
go test -v -run Integration
```

### Run Specific Test
```bash
go test -v -run TestIntegration_CompleteWorkflow
```

### Run with Coverage
```bash
go test -v -cover
go test -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Run with Race Detector
```bash
go test -race
```

### Run Benchmarks
```bash
go test -bench=.
go test -bench=Integration
```

### Parallel Test Execution
```bash
go test -v -parallel 4
```

## Common Patterns

### Pattern 1: Setup and Teardown

```go
func TestIntegration_WithSetup(t *testing.T) {
    // Setup
    server := NewServer()
    seedData(server)
    
    // Teardown
    defer server.storage.Clear()
    
    // Tests...
}
```

### Pattern 2: Test Doubles (Test Server)

```go
func TestIntegration_WithTestServer(t *testing.T) {
    server := NewServer()
    ts := httptest.NewServer(server)
    defer ts.Close()
    
    // Now you can make real HTTP requests
    resp, err := http.Get(ts.URL + "/health")
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()
}
```

### Pattern 3: Assertions Helper

```go
func assertEqual(t *testing.T, got, want interface{}) {
    t.Helper()
    if got != want {
        t.Errorf("got %v, want %v", got, want)
    }
}

func assertStatus(t *testing.T, w *httptest.ResponseRecorder, want int) {
    t.Helper()
    if w.Code != want {
        t.Errorf("status: got %d, want %d", w.Code, want)
    }
}
```

### Pattern 4: Golden Files

For complex response validation:

```go
func TestIntegration_GoldenFile(t *testing.T) {
    server := NewServer()
    w := makeRequest(t, server, "GET", "/list", nil)
    
    got := w.Body.Bytes()
    golden := filepath.Join("testdata", "list_response.golden")
    
    if *update {
        ioutil.WriteFile(golden, got, 0644)
    }
    
    want, _ := ioutil.ReadFile(golden)
    if !bytes.Equal(got, want) {
        t.Errorf("response mismatch")
    }
}
```

### Pattern 5: Testing with Timeouts

```go
func TestIntegration_WithTimeout(t *testing.T) {
    server := NewServer()
    
    done := make(chan bool)
    go func() {
        // Long running operation
        makeRequest(t, server, "POST", "/store", data)
        done <- true
    }()
    
    select {
    case <-done:
        // Success
    case <-time.After(5 * time.Second):
        t.Fatal("Test timeout")
    }
}
```

## Integration Test Checklist

- [ ] Test complete user workflows
- [ ] Test all HTTP endpoints
- [ ] Test error scenarios
- [ ] Test concurrent operations
- [ ] Test data persistence
- [ ] Test authentication/authorization (if applicable)
- [ ] Test rate limiting (if applicable)
- [ ] Test with realistic data volumes
- [ ] Verify response formats
- [ ] Check status codes
- [ ] Validate error messages
- [ ] Test edge cases
- [ ] Run with race detector
- [ ] Measure test coverage

## Example: Storage Server Integration Tests

Here's how the storage server integration tests are organized:

1. **Complete Workflow Test**: Tests store → retrieve → list → delete flow
2. **Multiple Users Test**: Tests handling multiple concurrent users
3. **Update Test**: Tests value updates
4. **Concurrency Test**: Tests thread safety
5. **Error Scenarios Test**: Tests all error conditions
6. **Health Check Test**: Tests monitoring endpoint

Each test uses helper functions to reduce duplication and follows the Arrange-Act-Assert pattern.

## Conclusion

Integration tests are crucial for ensuring your application works correctly as a whole. Follow these best practices:

- Keep tests independent and isolated
- Use helper functions to reduce duplication
- Test both success and failure scenarios
- Test concurrent operations for thread safety
- Use descriptive test names
- Run tests frequently during development
- Maintain fast test execution times
- Document complex test scenarios

Remember: Integration tests complement unit tests - use both for comprehensive test coverage!