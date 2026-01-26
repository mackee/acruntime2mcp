package main

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcore"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/arn"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/handshake"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/proxy"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/server"
)

func TestEndpointQualifiedInitializeAndToolsList(t *testing.T) {
	endpointARN := os.Getenv("AGENTCORE_ENDPOINT_ARN")
	if endpointARN == "" {
		t.Skip("AGENTCORE_ENDPOINT_ARN is not set")
	}

	runtimeARN, err := arn.ExtractRuntimeARN(endpointARN)
	if err != nil {
		t.Fatalf("failed to extract runtime ARN: %v", err)
	}
	endpointName, err := arn.ExtractEndpointName(endpointARN)
	if err != nil {
		t.Fatalf("failed to extract endpoint name: %v", err)
	}

	ctx := context.Background()
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		t.Fatalf("failed to load AWS config: %v", err)
	}
	client := bedrockagentcore.NewFromConfig(cfg)

	proxyConfig := proxy.AgentCoreProxyConfig{
		AgentRuntimeARN:   runtimeARN,
		EndpointQualifier: endpointName,
	}
	agentProxy := proxy.NewAgentCoreProxy(client, proxyConfig)
	defer agentProxy.Close()

	handshakeService := handshake.NewStartupHandshakeService(agentProxy, handshake.ClientInfo{
		Name:    "acruntime2mcp",
		Version: "0.1.0",
	})

	if _, err := handshakeService.Run(ctx); err != nil {
		t.Fatalf("handshake failed: %v", err)
	}

	serverConfig := server.ProxyServerConfig{
		Name:    "acruntime2mcp",
		Version: "0.1.0",
	}
	srv := server.NewProxyServer(agentProxy, serverConfig)

	request := mustJSON(t, map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "tools/list",
	})
	response, err := srv.HandleRequest(ctx, request)
	if err != nil {
		t.Fatalf("tools/list failed: %v", err)
	}

	var resp map[string]interface{}
	if err := json.Unmarshal(response, &resp); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if resp["result"] == nil {
		t.Fatalf("missing result in response")
	}
}
