package main

import (
	"context"
	"encoding/json"
	"io"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcore"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/proxy"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/server"
)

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

// mockBedrockClient implements the Bedrock AgentCore client interface for testing.
type mockBedrockClient struct {
	responses map[string][]byte
}

func (m *mockBedrockClient) InvokeAgentRuntime(ctx context.Context, params *bedrockagentcore.InvokeAgentRuntimeInput, optFns ...func(*bedrockagentcore.Options)) (*bedrockagentcore.InvokeAgentRuntimeOutput, error) {
	var req map[string]interface{}
	json.Unmarshal(params.Payload, &req)

	method, _ := req["method"].(string)
	id := req["id"]

	responseData, ok := m.responses[method]
	if !ok {
		// Default response
		responseData, _ = json.Marshal(map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      id,
			"result":  map[string]interface{}{},
		})
	} else {
		// Update the ID in the stored response
		var resp map[string]interface{}
		json.Unmarshal(responseData, &resp)
		resp["id"] = id
		responseData, _ = json.Marshal(resp)
	}

	return &bedrockagentcore.InvokeAgentRuntimeOutput{
		Response: &mockReadCloser{data: responseData},
	}, nil
}

func TestIntegration_ProxyServerWithMockClient(t *testing.T) {
	// Create mock Bedrock client with predefined responses
	mockClient := &mockBedrockClient{
		responses: map[string][]byte{
			"tools/list": mustJSON(t, map[string]interface{}{
				"jsonrpc": "2.0",
				"result": map[string]interface{}{
					"tools": []map[string]interface{}{
						{
							"name":        "test-tool",
							"description": "A test tool",
							"inputSchema": map[string]interface{}{
								"type": "object",
							},
						},
					},
				},
			}),
			"tools/call": mustJSON(t, map[string]interface{}{
				"jsonrpc": "2.0",
				"result": map[string]interface{}{
					"content": []map[string]interface{}{
						{
							"type": "text",
							"text": "Tool executed",
						},
					},
				},
			}),
		},
	}

	// Create proxy with mock client
	proxyConfig := proxy.AgentCoreProxyConfig{
		AgentRuntimeARN: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test",
	}
	agentProxy := proxy.NewAgentCoreProxy(mockClient, proxyConfig)
	defer agentProxy.Close()

	// Create server
	serverConfig := server.ProxyServerConfig{
		Name:    "test-server",
		Version: "1.0.0",
	}
	srv := server.NewProxyServer(agentProxy, serverConfig)

	ctx := context.Background()

	// Test tools/list
	t.Run("tools/list", func(t *testing.T) {
		request := mustJSON(t, map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "tools/list",
		})

		response, err := srv.HandleRequest(ctx, request)
		if err != nil {
			t.Fatalf("HandleRequest failed: %v", err)
		}

		var resp map[string]interface{}
		if err := json.Unmarshal(response, &resp); err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}

		result, ok := resp["result"].(map[string]interface{})
		if !ok {
			t.Fatal("Response missing result")
		}

		tools, ok := result["tools"].([]interface{})
		if !ok {
			t.Fatal("Result missing tools")
		}

		if len(tools) != 1 {
			t.Errorf("Expected 1 tool, got %d", len(tools))
		}
	})

	// Test tools/call
	t.Run("tools/call", func(t *testing.T) {
		request := mustJSON(t, map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      2,
			"method":  "tools/call",
			"params": map[string]interface{}{
				"name":      "test-tool",
				"arguments": map[string]interface{}{},
			},
		})

		response, err := srv.HandleRequest(ctx, request)
		if err != nil {
			t.Fatalf("HandleRequest failed: %v", err)
		}

		var resp map[string]interface{}
		if err := json.Unmarshal(response, &resp); err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}

		if resp["error"] != nil {
			t.Errorf("Unexpected error: %v", resp["error"])
		}
	})

	// Test initialize (handled locally by server)
	t.Run("initialize", func(t *testing.T) {
		request := mustJSON(t, map[string]interface{}{
			"jsonrpc": "2.0",
			"id":      3,
			"method":  "initialize",
			"params": map[string]interface{}{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]interface{}{},
				"clientInfo": map[string]interface{}{
					"name":    "test-client",
					"version": "1.0.0",
				},
			},
		})

		response, err := srv.HandleRequest(ctx, request)
		if err != nil {
			t.Fatalf("HandleRequest failed: %v", err)
		}

		var resp map[string]interface{}
		if err := json.Unmarshal(response, &resp); err != nil {
			t.Fatalf("Failed to unmarshal response: %v", err)
		}

		result, ok := resp["result"].(map[string]interface{})
		if !ok {
			t.Fatal("Response missing result")
		}

		serverInfo, ok := result["serverInfo"].(map[string]interface{})
		if !ok {
			t.Fatal("Result missing serverInfo")
		}

		if serverInfo["name"] != "test-server" {
			t.Errorf("Expected server name 'test-server', got %v", serverInfo["name"])
		}
	})
}

func TestIntegration_EndToEndFlow(t *testing.T) {
	// This test simulates the full flow without actual AWS connection

	mockClient := &mockBedrockClient{
		responses: map[string][]byte{
			"tools/list": mustJSON(t, map[string]interface{}{
				"jsonrpc": "2.0",
				"result": map[string]interface{}{
					"tools": []map[string]interface{}{
						{
							"name":        "calculator",
							"description": "Performs calculations",
							"inputSchema": map[string]interface{}{
								"type": "object",
								"properties": map[string]interface{}{
									"expression": map[string]interface{}{
										"type": "string",
									},
								},
							},
						},
					},
				},
			}),
		},
	}

	proxyConfig := proxy.AgentCoreProxyConfig{
		AgentRuntimeARN: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test",
		MCPSessionID:    "test-session-123",
	}
	agentProxy := proxy.NewAgentCoreProxy(mockClient, proxyConfig)
	defer agentProxy.Close()

	serverConfig := server.ProxyServerConfig{
		Name:    "acruntime2mcp",
		Version: "0.1.0",
	}
	srv := server.NewProxyServer(agentProxy, serverConfig)

	ctx := context.Background()

	// Step 1: Initialize
	initReq := mustJSON(t, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"capabilities":    map[string]interface{}{},
			"clientInfo": map[string]interface{}{
				"name":    "claude-desktop",
				"version": "1.0.0",
			},
		},
	})

	_, err := srv.HandleRequest(ctx, initReq)
	if err != nil {
		t.Fatalf("Initialize failed: %v", err)
	}

	// Step 2: List tools
	listReq := mustJSON(t, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
	})

	listResp, err := srv.HandleRequest(ctx, listReq)
	if err != nil {
		t.Fatalf("tools/list failed: %v", err)
	}

	var resp map[string]interface{}
	json.Unmarshal(listResp, &resp)

	result := resp["result"].(map[string]interface{})
	tools := result["tools"].([]interface{})

	if len(tools) == 0 {
		t.Error("Expected at least one tool")
	}

	// Verify tool structure
	tool := tools[0].(map[string]interface{})
	if tool["name"] != "calculator" {
		t.Errorf("Expected tool name 'calculator', got %v", tool["name"])
	}
}

// mustJSON marshals data to JSON bytes, failing the test on error.
func mustJSON(t *testing.T, data interface{}) []byte {
	t.Helper()
	b, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("Failed to marshal JSON: %v", err)
	}
	return b
}
