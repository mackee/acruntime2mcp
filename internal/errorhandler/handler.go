// Package errorhandler provides error handling utilities for the MCP proxy.
package errorhandler

import (
	"fmt"
	"io"
	"time"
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

// JSONRPCError represents an MCP JSON-RPC error.
type JSONRPCError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Handler provides error handling utilities.
type Handler interface {
	// LogError logs an error with timestamp and location to the output writer.
	LogError(location string, err error)

	// FormatMCPError creates an MCP-compliant error response.
	FormatMCPError(code MCPErrorCode, message string, data interface{}) *JSONRPCError

	// WrapPanic executes a function and catches any panic, returning it as an error.
	WrapPanic(fn func() error) (err error)
}

// handler implements Handler.
type handler struct {
	output io.Writer
}

// NewHandler creates a new error handler that writes to the given output.
func NewHandler(output io.Writer) Handler {
	return &handler{output: output}
}

// LogError logs an error with timestamp and location.
func (h *handler) LogError(location string, err error) {
	timestamp := time.Now().Format(time.RFC3339)
	fmt.Fprintf(h.output, "%s [%s] ERROR: %v\n", timestamp, location, err)
}

// FormatMCPError creates an MCP-compliant JSON-RPC error.
func (h *handler) FormatMCPError(code MCPErrorCode, message string, data interface{}) *JSONRPCError {
	return &JSONRPCError{
		Code:    int(code),
		Message: message,
		Data:    data,
	}
}

// WrapPanic executes a function and catches any panic.
func (h *handler) WrapPanic(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic recovered: %v", r)
		}
	}()
	return fn()
}
