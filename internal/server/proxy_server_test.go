package server

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

// mockAgentCoreProxy implements proxy.AgentCoreProxy for testing.
type mockAgentCoreProxy struct {
	invokeFunc func(ctx context.Context, payload []byte) ([]byte, error)
	closeFunc  func() error
}

func (m *mockAgentCoreProxy) InvokeRuntime(ctx context.Context, payload []byte) ([]byte, error) {
	if m.invokeFunc != nil {
		return m.invokeFunc(ctx, payload)
	}
	return nil, errors.New("not implemented")
}

func (m *mockAgentCoreProxy) Close() error {
	if m.closeFunc != nil {
		return m.closeFunc()
	}
	return nil
}

func TestNewProxyServer(t *testing.T) {
	mock := &mockAgentCoreProxy{}
	config := ProxyServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
	}

	server := NewProxyServer(mock, config)
	if server == nil {
		t.Fatal("NewProxyServer returned nil")
	}
}

func TestProxyServer_HandleToolsList(t *testing.T) {
	expectedTools := []map[string]interface{}{
		{
			"name":        "test-tool",
			"description": "A test tool",
		},
	}

	mock := &mockAgentCoreProxy{
		invokeFunc: func(ctx context.Context, payload []byte) ([]byte, error) {
			// Verify the request
			var req map[string]interface{}
			if err := json.Unmarshal(payload, &req); err != nil {
				t.Errorf("Failed to parse request: %v", err)
			}
			if req["method"] != "tools/list" {
				t.Errorf("Expected method tools/list, got %v", req["method"])
			}

			response := map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      req["id"],
				"result": map[string]interface{}{
					"tools": expectedTools,
				},
			}
			return json.Marshal(response)
		},
	}

	config := ProxyServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
	}
	server := NewProxyServer(mock, config)

	// Create a tools/list request
	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/list",
	}
	requestBytes, _ := json.Marshal(request)

	// Use HandleRequest directly for unit testing
	responseBytes, err := server.HandleRequest(context.Background(), requestBytes)
	if err != nil {
		t.Fatalf("HandleRequest failed: %v", err)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(responseBytes, &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	result, ok := response["result"].(map[string]interface{})
	if !ok {
		t.Fatal("Response does not contain result")
	}

	tools, ok := result["tools"].([]interface{})
	if !ok {
		t.Fatal("Result does not contain tools")
	}

	if len(tools) != 1 {
		t.Errorf("Expected 1 tool, got %d", len(tools))
	}
}

func TestProxyServer_HandleToolsList_EventStream(t *testing.T) {
	mock := &mockAgentCoreProxy{
		invokeFunc: func(ctx context.Context, payload []byte) ([]byte, error) {
			return []byte("event: message\n" +
				"data: {\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"tools\":[]}}\n\n"), nil
		},
	}

	config := ProxyServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
	}
	server := NewProxyServer(mock, config)

	request := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	response, err := server.HandleRequest(context.Background(), request)
	if err != nil {
		t.Fatalf("HandleRequest failed: %v", err)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(response, &resp); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}
	if resp["result"] == nil {
		t.Fatalf("Expected result in response")
	}
}

func TestProxyServer_HandleToolsCall(t *testing.T) {
	mock := &mockAgentCoreProxy{
		invokeFunc: func(ctx context.Context, payload []byte) ([]byte, error) {
			var req map[string]interface{}
			if err := json.Unmarshal(payload, &req); err != nil {
				t.Errorf("Failed to parse request: %v", err)
			}

			response := map[string]interface{}{
				"jsonrpc": "2.0",
				"id":      req["id"],
				"result": map[string]interface{}{
					"content": []map[string]interface{}{
						{
							"type": "text",
							"text": "Tool executed successfully",
						},
					},
				},
			}
			return json.Marshal(response)
		},
	}

	config := ProxyServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
	}
	server := NewProxyServer(mock, config)

	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]interface{}{
			"name":      "test-tool",
			"arguments": map[string]interface{}{},
		},
	}
	requestBytes, _ := json.Marshal(request)

	responseBytes, err := server.HandleRequest(context.Background(), requestBytes)
	if err != nil {
		t.Fatalf("HandleRequest failed: %v", err)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(responseBytes, &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response["error"] != nil {
		t.Errorf("Unexpected error in response: %v", response["error"])
	}
}

func TestProxyServer_HandleProxyError(t *testing.T) {
	mock := &mockAgentCoreProxy{
		invokeFunc: func(ctx context.Context, payload []byte) ([]byte, error) {
			return nil, errors.New("proxy connection failed")
		},
	}

	config := ProxyServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
	}
	server := NewProxyServer(mock, config)

	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/list",
	}
	requestBytes, _ := json.Marshal(request)

	responseBytes, err := server.HandleRequest(context.Background(), requestBytes)
	// The server should return an MCP error response, not a Go error
	if err != nil {
		t.Fatalf("HandleRequest should not return Go error, got: %v", err)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(responseBytes, &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response["error"] == nil {
		t.Error("Expected error in response")
	}
}
