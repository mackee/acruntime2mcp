// Package proxy provides the AgentCore Runtime proxy functionality.
package proxy

import (
	"context"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcore"
	"github.com/google/uuid"
)

// BedrockAgentCoreClient is the interface for AWS Bedrock AgentCore API calls.
// This interface allows for mocking in tests.
type BedrockAgentCoreClient interface {
	InvokeAgentRuntime(
		ctx context.Context,
		params *bedrockagentcore.InvokeAgentRuntimeInput,
		optFns ...func(*bedrockagentcore.Options),
	) (*bedrockagentcore.InvokeAgentRuntimeOutput, error)
}

// AgentCoreProxy forwards MCP requests to AgentCore Runtime.
type AgentCoreProxy interface {
	// InvokeRuntime forwards an MCP request to AgentCore Runtime and returns the response.
	// payload is an MCP JSON-RPC message (binary).
	InvokeRuntime(ctx context.Context, payload []byte) ([]byte, error)

	// Close releases proxy resources.
	Close() error
}

// AgentCoreProxyConfig holds configuration for the proxy.
type AgentCoreProxyConfig struct {
	AgentRuntimeARN string
	MCPSessionID    string // If empty, auto-generated
	MCPProtocolVersion string // If empty, default protocol version is used
	EndpointQualifier string // If set, invoke against this endpoint name
}

// agentCoreProxy implements AgentCoreProxy.
type agentCoreProxy struct {
	client       BedrockAgentCoreClient
	config       AgentCoreProxyConfig
	mcpSessionID string
}

// NewAgentCoreProxy creates a new AgentCore Runtime proxy.
func NewAgentCoreProxy(client BedrockAgentCoreClient, config AgentCoreProxyConfig) AgentCoreProxy {
	sessionID := config.MCPSessionID
	if sessionID == "" {
		sessionID = uuid.New().String()
	}

	return &agentCoreProxy{
		client:       client,
		config:       config,
		mcpSessionID: sessionID,
	}
}

// InvokeRuntime forwards an MCP JSON-RPC request to AgentCore Runtime.
func (p *agentCoreProxy) InvokeRuntime(ctx context.Context, payload []byte) ([]byte, error) {
	protocolVersion := p.config.MCPProtocolVersion
	if protocolVersion == "" {
		protocolVersion = "2024-11-05"
	}

	input := &bedrockagentcore.InvokeAgentRuntimeInput{
		AgentRuntimeArn: aws.String(p.config.AgentRuntimeARN),
		McpSessionId:    aws.String(p.mcpSessionID),
		Payload:         payload,
		ContentType:     aws.String("application/json"),
		Accept:          aws.String("application/json, text/event-stream"),
		McpProtocolVersion: aws.String(protocolVersion),
	}
	if p.config.EndpointQualifier != "" {
		input.Qualifier = aws.String(p.config.EndpointQualifier)
	}

	output, err := p.client.InvokeAgentRuntime(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to invoke agent runtime: %w", err)
	}

	if output.Response == nil {
		return nil, fmt.Errorf("empty response body from agent runtime")
	}
	defer output.Response.Close()

	responseBytes, err := io.ReadAll(output.Response)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return responseBytes, nil
}

// Close releases proxy resources.
func (p *agentCoreProxy) Close() error {
	// Currently no resources to release
	return nil
}
