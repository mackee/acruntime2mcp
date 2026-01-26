package errorhandler

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestNewHandler(t *testing.T) {
	var buf bytes.Buffer
	handler := NewHandler(&buf)
	if handler == nil {
		t.Fatal("NewHandler returned nil")
	}
}

func TestHandler_LogError(t *testing.T) {
	var buf bytes.Buffer
	handler := NewHandler(&buf)

	err := errors.New("test error")
	handler.LogError("TestComponent", err)

	output := buf.String()

	// Check for timestamp (RFC3339 format contains 'T' between date and time)
	if !strings.Contains(output, "T") {
		t.Error("Log output should contain timestamp")
	}

	// Check for location
	if !strings.Contains(output, "TestComponent") {
		t.Error("Log output should contain location")
	}

	// Check for error message
	if !strings.Contains(output, "test error") {
		t.Error("Log output should contain error message")
	}
}

func TestHandler_FormatMCPError_ParseError(t *testing.T) {
	var buf bytes.Buffer
	handler := NewHandler(&buf)

	mcpErr := handler.FormatMCPError(MCPErrorParseError, "Invalid JSON", nil)

	if mcpErr.Code != int(MCPErrorParseError) {
		t.Errorf("Expected code %d, got %d", MCPErrorParseError, mcpErr.Code)
	}

	if mcpErr.Message != "Invalid JSON" {
		t.Errorf("Expected message 'Invalid JSON', got %q", mcpErr.Message)
	}
}

func TestHandler_FormatMCPError_WithData(t *testing.T) {
	var buf bytes.Buffer
	handler := NewHandler(&buf)

	data := map[string]string{"detail": "extra info"}
	mcpErr := handler.FormatMCPError(MCPErrorInternal, "Internal error", data)

	if mcpErr.Data == nil {
		t.Error("Expected data to be set")
	}

	dataMap, ok := mcpErr.Data.(map[string]string)
	if !ok {
		t.Fatalf("Expected data to be map[string]string")
	}

	if dataMap["detail"] != "extra info" {
		t.Errorf("Expected detail 'extra info', got %q", dataMap["detail"])
	}
}

func TestHandler_WrapPanic_NoPanic(t *testing.T) {
	var buf bytes.Buffer
	handler := NewHandler(&buf)

	err := handler.WrapPanic(func() error {
		return nil
	})

	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
}

func TestHandler_WrapPanic_WithPanic(t *testing.T) {
	var buf bytes.Buffer
	handler := NewHandler(&buf)

	err := handler.WrapPanic(func() error {
		panic("test panic")
	})

	if err == nil {
		t.Error("Expected error from panic")
	}

	if !strings.Contains(err.Error(), "test panic") {
		t.Errorf("Error should contain panic message, got %q", err.Error())
	}
}

func TestHandler_WrapPanic_WithError(t *testing.T) {
	var buf bytes.Buffer
	handler := NewHandler(&buf)

	expectedErr := errors.New("expected error")
	err := handler.WrapPanic(func() error {
		return expectedErr
	})

	if err != expectedErr {
		t.Errorf("Expected error %v, got %v", expectedErr, err)
	}
}

func TestMCPErrorCodes(t *testing.T) {
	tests := []struct {
		code MCPErrorCode
		want int
	}{
		{MCPErrorParseError, -32700},
		{MCPErrorInvalidRequest, -32600},
		{MCPErrorMethodNotFound, -32601},
		{MCPErrorInvalidParams, -32602},
		{MCPErrorInternal, -32603},
	}

	for _, tt := range tests {
		if int(tt.code) != tt.want {
			t.Errorf("MCPErrorCode %v = %d, want %d", tt.code, tt.code, tt.want)
		}
	}
}
