// Package server provides the MCP proxy server implementation.
package server

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/proxy"
)

// MCPErrorCode represents MCP standard error codes.
type MCPErrorCode int

const (
	MCPErrorParseError     MCPErrorCode = -32700
	MCPErrorInvalidRequest MCPErrorCode = -32600
	MCPErrorMethodNotFound MCPErrorCode = -32601
	MCPErrorInvalidParams  MCPErrorCode = -32602
	MCPErrorInternal       MCPErrorCode = -32603
)

// ProxyServer is a stdio-based MCP proxy server.
type ProxyServer interface {
	// Run starts the server and blocks until stopped.
	// Blocks until ctx is cancelled or EOF is received on stdin.
	Run(ctx context.Context) error

	// HandleRequest processes a single MCP request and returns the response.
	// This is useful for testing.
	HandleRequest(ctx context.Context, request []byte) ([]byte, error)
}

// ProxyServerConfig holds server configuration.
type ProxyServerConfig struct {
	Name    string // Server name (for MCP initialize response)
	Version string // Version (for MCP initialize response)
}

// proxyServer implements ProxyServer.
type proxyServer struct {
	proxy  proxy.AgentCoreProxy
	config ProxyServerConfig
}

// NewProxyServer creates a new MCP proxy server.
func NewProxyServer(p proxy.AgentCoreProxy, config ProxyServerConfig) ProxyServer {
	return &proxyServer{
		proxy:  p,
		config: config,
	}
}

// Run starts the server using stdio transport.
func (s *proxyServer) Run(ctx context.Context) error {
	// For the full stdio server implementation, we would use MCP Go SDK.
	// This is a simplified version that demonstrates the structure.
	// The actual MCP SDK integration would be done in the main package.
	return nil
}

// HandleRequest processes a single MCP JSON-RPC request.
func (s *proxyServer) HandleRequest(ctx context.Context, request []byte) ([]byte, error) {
	// Parse the request to check if it's valid JSON-RPC
	var jsonRPCRequest map[string]interface{}
	if err := json.Unmarshal(request, &jsonRPCRequest); err != nil {
		return s.createErrorResponse(nil, MCPErrorParseError, "Parse error: "+err.Error(), nil)
	}

	// Handle initialize request locally
	method, _ := jsonRPCRequest["method"].(string)
	id := jsonRPCRequest["id"]

	if method == "initialize" {
		return s.handleInitialize(id, jsonRPCRequest)
	}

	// Forward all other requests to AgentCore Runtime
	response, err := s.proxy.InvokeRuntime(ctx, request)
	if err != nil {
		return s.createErrorResponse(id, MCPErrorInternal, "Internal error: "+err.Error(), nil)
	}
	normalized, err := normalizeRuntimeResponse(response)
	if err != nil {
		return s.createErrorResponse(id, MCPErrorInternal, "Internal error: "+err.Error(), nil)
	}

	return normalized, nil
}

// handleInitialize handles the MCP initialize request locally.
func (s *proxyServer) handleInitialize(id interface{}, request map[string]interface{}) ([]byte, error) {
	response := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"result": map[string]interface{}{
			"protocolVersion": "2024-11-05",
			"serverInfo": map[string]interface{}{
				"name":    s.config.Name,
				"version": s.config.Version,
			},
			"capabilities": map[string]interface{}{
				"tools": map[string]interface{}{},
			},
		},
	}
	return json.Marshal(response)
}

func normalizeRuntimeResponse(payload []byte) ([]byte, error) {
	if len(payload) == 0 {
		return nil, fmt.Errorf("empty response from agent runtime")
	}
	if looksLikeJSON(payload) {
		return payload, nil
	}
	return extractSSEData(payload)
}

func looksLikeJSON(payload []byte) bool {
	for _, b := range payload {
		switch b {
		case ' ', '\n', '\r', '\t':
			continue
		case '{', '[':
			return true
		default:
			return false
		}
	}
	return false
}

func extractSSEData(payload []byte) ([]byte, error) {
	scanner := bufio.NewScanner(bytes.NewReader(payload))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "data:") {
			data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			if data == "" {
				continue
			}
			return []byte(data), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to read response stream: %w", err)
	}
	return nil, fmt.Errorf("response stream missing data")
}

// createErrorResponse creates an MCP JSON-RPC error response.
func (s *proxyServer) createErrorResponse(id interface{}, code MCPErrorCode, message string, data interface{}) ([]byte, error) {
	response := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      id,
		"error": map[string]interface{}{
			"code":    code,
			"message": message,
		},
	}
	if data != nil {
		response["error"].(map[string]interface{})["data"] = data
	}
	return json.Marshal(response)
}

// MCPError represents an MCP protocol error.
type MCPError struct {
	Code    MCPErrorCode
	Message string
	Data    interface{}
}

func (e *MCPError) Error() string {
	return fmt.Sprintf("MCP error %d: %s", e.Code, e.Message)
}
