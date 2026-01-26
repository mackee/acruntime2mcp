package handshake

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

type mockProxy struct {
	payloads [][]byte
	response []byte
	err      error
}

func (m *mockProxy) InvokeRuntime(_ context.Context, payload []byte) ([]byte, error) {
	m.payloads = append(m.payloads, payload)
	if m.err != nil {
		return nil, m.err
	}
	return m.response, nil
}

func (m *mockProxy) Close() error {
	return nil
}

func TestParseInitializeResponse_Success(t *testing.T) {
	payload := mustJSON(t, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"result": map[string]interface{}{
			"protocolVersion": ProtocolVersion,
			"serverInfo": map[string]interface{}{
				"name":    "agentcore",
				"version": "1.0.0",
			},
			"capabilities": map[string]interface{}{},
		},
	})

	result, err := ParseInitializeResponse(payload)
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}

	if result.ProtocolVersion != ProtocolVersion {
		t.Errorf("protocol version = %q, want %q", result.ProtocolVersion, ProtocolVersion)
	}
	if result.ServerInfo.Name != "agentcore" {
		t.Errorf("server name = %q, want agentcore", result.ServerInfo.Name)
	}
	if result.Capabilities == nil {
		t.Fatal("capabilities should not be nil")
	}
}

func TestParseInitializeResponse_MissingProtocolVersion(t *testing.T) {
	payload := mustJSON(t, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"result": map[string]interface{}{
			"serverInfo": map[string]interface{}{
				"name":    "agentcore",
				"version": "1.0.0",
			},
			"capabilities": map[string]interface{}{},
		},
	})

	_, err := ParseInitializeResponse(payload)
	if err == nil {
		t.Fatal("expected error for missing protocolVersion")
	}
}

func TestParseInitializeResponse_MissingCapabilities(t *testing.T) {
	payload := mustJSON(t, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"result": map[string]interface{}{
			"protocolVersion": ProtocolVersion,
			"serverInfo": map[string]interface{}{
				"name":    "agentcore",
				"version": "1.0.0",
			},
		},
	})

	_, err := ParseInitializeResponse(payload)
	if err == nil {
		t.Fatal("expected error for missing capabilities")
	}
}

func TestParseInitializeResponse_MissingServerInfo(t *testing.T) {
	payload := mustJSON(t, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"result": map[string]interface{}{
			"protocolVersion": ProtocolVersion,
			"capabilities":    map[string]interface{}{},
		},
	})

	_, err := ParseInitializeResponse(payload)
	if err == nil {
		t.Fatal("expected error for missing serverInfo")
	}
}

func TestParseInitializeResponse_EmptyPayload(t *testing.T) {
	_, err := ParseInitializeResponse(nil)
	if err == nil {
		t.Fatal("expected error for empty payload")
	}
}

func TestParseInitializeResponse_ErrorResponse(t *testing.T) {
	payload := mustJSON(t, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"error": map[string]interface{}{
			"code":    -32603,
			"message": "Internal error",
		},
	})

	_, err := ParseInitializeResponse(payload)
	if err == nil {
		t.Fatal("expected error response to fail")
	}
}

func TestParseInitializeResponse_EventStream(t *testing.T) {
	payload := []byte(`event: message
data: {"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05","serverInfo":{"name":"agentcore","version":"1.0.0"},"capabilities":{}}}

`)

	result, err := ParseInitializeResponse(payload)
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}
	if result.ServerInfo.Name != "agentcore" {
		t.Fatalf("server name = %q, want agentcore", result.ServerInfo.Name)
	}
}

func TestStartupHandshake_Run_SendsInitialize(t *testing.T) {
	response := mustJSON(t, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      1,
		"result": map[string]interface{}{
			"protocolVersion": ProtocolVersion,
			"serverInfo": map[string]interface{}{
				"name":    "agentcore",
				"version": "1.0.0",
			},
			"capabilities": map[string]interface{}{},
		},
	})
	proxy := &mockProxy{response: response}
	svc := NewStartupHandshakeService(proxy, ClientInfo{Name: "acruntime2mcp", Version: "0.1.0"})

	_, err := svc.Run(context.Background())
	if err != nil {
		t.Fatalf("expected success, got error: %v", err)
	}

	if len(proxy.payloads) != 1 {
		t.Fatalf("expected 1 payload, got %d", len(proxy.payloads))
	}

	var req map[string]interface{}
	if err := json.Unmarshal(proxy.payloads[0], &req); err != nil {
		t.Fatalf("invalid request JSON: %v", err)
	}

	if req["method"] != "initialize" {
		t.Errorf("method = %v, want initialize", req["method"])
	}
	params := req["params"].(map[string]interface{})
	if params["protocolVersion"] != ProtocolVersion {
		t.Errorf("protocolVersion = %v, want %s", params["protocolVersion"], ProtocolVersion)
	}
}

func TestStartupHandshake_Run_PropagatesInvokeError(t *testing.T) {
	proxy := &mockProxy{err: errors.New("boom")}
	svc := NewStartupHandshakeService(proxy, ClientInfo{Name: "acruntime2mcp", Version: "0.1.0"})

	_, err := svc.Run(context.Background())
	if err == nil {
		t.Fatal("expected error from invoke")
	}
}

func mustJSON(t *testing.T, data interface{}) []byte {
	t.Helper()
	b, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("failed to marshal JSON: %v", err)
	}
	return b
}
