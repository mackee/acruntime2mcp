package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcore"
)

// mockBedrockClient implements BedrockAgentCoreClient for testing.
type mockBedrockClient struct {
	invokeFunc func(ctx context.Context, params *bedrockagentcore.InvokeAgentRuntimeInput, optFns ...func(*bedrockagentcore.Options)) (*bedrockagentcore.InvokeAgentRuntimeOutput, error)
}

func (m *mockBedrockClient) InvokeAgentRuntime(ctx context.Context, params *bedrockagentcore.InvokeAgentRuntimeInput, optFns ...func(*bedrockagentcore.Options)) (*bedrockagentcore.InvokeAgentRuntimeOutput, error) {
	if m.invokeFunc != nil {
		return m.invokeFunc(ctx, params, optFns...)
	}
	return nil, errors.New("not implemented")
}

func TestNewAgentCoreProxy(t *testing.T) {
	mock := &mockBedrockClient{}
	config := AgentCoreProxyConfig{
		AgentRuntimeARN: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test",
	}

	proxy := NewAgentCoreProxy(mock, config)
	if proxy == nil {
		t.Fatal("NewAgentCoreProxy returned nil")
	}
}

func TestAgentCoreProxy_InvokeRuntime_Success(t *testing.T) {
	expectedResponse := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"result": map[string]interface{}{
			"tools": []interface{}{},
		},
	}
	responseBytes, _ := json.Marshal(expectedResponse)

	mock := &mockBedrockClient{
		invokeFunc: func(ctx context.Context, params *bedrockagentcore.InvokeAgentRuntimeInput, optFns ...func(*bedrockagentcore.Options)) (*bedrockagentcore.InvokeAgentRuntimeOutput, error) {
			// Verify the request was properly formatted
			if params.AgentRuntimeArn == nil || *params.AgentRuntimeArn != "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test" {
				t.Error("AgentRuntimeArn not set correctly")
			}
			if params.McpSessionId == nil || *params.McpSessionId == "" {
				t.Error("McpSessionId should be set")
			}
			if params.ContentType == nil || *params.ContentType != "application/json" {
				t.Error("ContentType should be application/json")
			}
			if params.Accept == nil || *params.Accept != "application/json, text/event-stream" {
				t.Error("Accept should include text/event-stream")
			}
			if params.McpProtocolVersion == nil || *params.McpProtocolVersion != "2024-11-05" {
				t.Error("McpProtocolVersion should be set to default")
			}

			return &bedrockagentcore.InvokeAgentRuntimeOutput{
				Response: &mockReadCloser{data: responseBytes},
			}, nil
		},
	}

	config := AgentCoreProxyConfig{
		AgentRuntimeARN: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test",
	}
	proxy := NewAgentCoreProxy(mock, config)

	request := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/list",
	}
	requestBytes, _ := json.Marshal(request)

	result, err := proxy.InvokeRuntime(context.Background(), requestBytes)
	if err != nil {
		t.Fatalf("InvokeRuntime failed: %v", err)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(result, &response); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if response["jsonrpc"] != "2.0" {
		t.Errorf("Expected jsonrpc 2.0, got %v", response["jsonrpc"])
	}
}

func TestAgentCoreProxy_InvokeRuntime_ConnectionError(t *testing.T) {
	mock := &mockBedrockClient{
		invokeFunc: func(ctx context.Context, params *bedrockagentcore.InvokeAgentRuntimeInput, optFns ...func(*bedrockagentcore.Options)) (*bedrockagentcore.InvokeAgentRuntimeOutput, error) {
			return nil, errors.New("connection refused")
		},
	}

	config := AgentCoreProxyConfig{
		AgentRuntimeARN: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test",
	}
	proxy := NewAgentCoreProxy(mock, config)

	request := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	_, err := proxy.InvokeRuntime(context.Background(), request)
	if err == nil {
		t.Error("Expected error for connection failure, got nil")
	}
}

func TestAgentCoreProxy_SessionIDPersistence(t *testing.T) {
	var capturedSessionIDs []string

	mock := &mockBedrockClient{
		invokeFunc: func(ctx context.Context, params *bedrockagentcore.InvokeAgentRuntimeInput, optFns ...func(*bedrockagentcore.Options)) (*bedrockagentcore.InvokeAgentRuntimeOutput, error) {
			if params.McpSessionId != nil {
				capturedSessionIDs = append(capturedSessionIDs, *params.McpSessionId)
			}
			return &bedrockagentcore.InvokeAgentRuntimeOutput{
				Response: &mockReadCloser{data: []byte(`{"jsonrpc":"2.0","id":1,"result":{}}`)},
			}, nil
		},
	}

	config := AgentCoreProxyConfig{
		AgentRuntimeARN: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test",
	}
	proxy := NewAgentCoreProxy(mock, config)

	// Make multiple requests
	request := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	for i := 0; i < 3; i++ {
		_, err := proxy.InvokeRuntime(context.Background(), request)
		if err != nil {
			t.Fatalf("Request %d failed: %v", i, err)
		}
	}

	// Verify all requests used the same session ID
	if len(capturedSessionIDs) != 3 {
		t.Fatalf("Expected 3 session IDs, got %d", len(capturedSessionIDs))
	}

	firstSessionID := capturedSessionIDs[0]
	for i, sessionID := range capturedSessionIDs {
		if sessionID != firstSessionID {
			t.Errorf("Request %d used different session ID: %q vs %q", i, sessionID, firstSessionID)
		}
	}
}

func TestAgentCoreProxy_CustomSessionID(t *testing.T) {
	var capturedSessionID string

	mock := &mockBedrockClient{
		invokeFunc: func(ctx context.Context, params *bedrockagentcore.InvokeAgentRuntimeInput, optFns ...func(*bedrockagentcore.Options)) (*bedrockagentcore.InvokeAgentRuntimeOutput, error) {
			if params.McpSessionId != nil {
				capturedSessionID = *params.McpSessionId
			}
			return &bedrockagentcore.InvokeAgentRuntimeOutput{
				Response: &mockReadCloser{data: []byte(`{"jsonrpc":"2.0","id":1,"result":{}}`)},
			}, nil
		},
	}

	customSessionID := "custom-session-123"
	config := AgentCoreProxyConfig{
		AgentRuntimeARN: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test",
		MCPSessionID:    customSessionID,
	}
	proxy := NewAgentCoreProxy(mock, config)

	request := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	_, err := proxy.InvokeRuntime(context.Background(), request)
	if err != nil {
		t.Fatalf("InvokeRuntime failed: %v", err)
	}

	if capturedSessionID != customSessionID {
		t.Errorf("Expected session ID %q, got %q", customSessionID, capturedSessionID)
	}
}

func TestAgentCoreProxy_EndpointQualifier(t *testing.T) {
	var capturedQualifier *string

	mock := &mockBedrockClient{
		invokeFunc: func(ctx context.Context, params *bedrockagentcore.InvokeAgentRuntimeInput, optFns ...func(*bedrockagentcore.Options)) (*bedrockagentcore.InvokeAgentRuntimeOutput, error) {
			capturedQualifier = params.Qualifier
			return &bedrockagentcore.InvokeAgentRuntimeOutput{
				Response: &mockReadCloser{data: []byte(`{"jsonrpc":"2.0","id":1,"result":{}}`)},
			}, nil
		},
	}

	config := AgentCoreProxyConfig{
		AgentRuntimeARN:   "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test",
		EndpointQualifier: "dev",
	}
	proxy := NewAgentCoreProxy(mock, config)

	request := []byte(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`)
	_, err := proxy.InvokeRuntime(context.Background(), request)
	if err != nil {
		t.Fatalf("InvokeRuntime failed: %v", err)
	}

	if capturedQualifier == nil || *capturedQualifier != "dev" {
		t.Fatalf("Qualifier = %v, want dev", capturedQualifier)
	}
}

func TestAgentCoreProxy_Close(t *testing.T) {
	mock := &mockBedrockClient{}
	config := AgentCoreProxyConfig{
		AgentRuntimeARN: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test",
	}
	proxy := NewAgentCoreProxy(mock, config)

	err := proxy.Close()
	if err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

// mockReadCloser implements io.ReadCloser for testing.
type mockReadCloser struct {
	data   []byte
	offset int
}

func (m *mockReadCloser) Read(p []byte) (n int, err error) {
	if m.offset >= len(m.data) {
		return 0, io.EOF
	}
	n = copy(p, m.data[m.offset:])
	m.offset += n
	return n, nil
}

func (m *mockReadCloser) Close() error {
	return nil
}
