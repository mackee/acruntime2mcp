package handshake

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/proxy"
)

// StartupHandshakeService sends initialize and validates response.
type StartupHandshakeService interface {
	Run(ctx context.Context) (HandshakeResult, error)
}

type startupHandshakeService struct {
	proxy      proxy.AgentCoreProxy
	clientInfo ClientInfo
}

// NewStartupHandshakeService creates a handshake service.
func NewStartupHandshakeService(p proxy.AgentCoreProxy, clientInfo ClientInfo) StartupHandshakeService {
	return &startupHandshakeService{
		proxy:      p,
		clientInfo: clientInfo,
	}
}

// Run performs the startup handshake with AgentCore Runtime.
func (s *startupHandshakeService) Run(ctx context.Context) (HandshakeResult, error) {
	request := InitializeRequest{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "initialize",
		Params: InitializeParams{
			ProtocolVersion: ProtocolVersion,
			ClientInfo:      s.clientInfo,
			Capabilities:    map[string]json.RawMessage{},
		},
	}

	payload, err := json.Marshal(request)
	if err != nil {
		return HandshakeResult{}, fmt.Errorf("failed to marshal initialize request: %w", err)
	}

	response, err := s.proxy.InvokeRuntime(ctx, payload)
	if err != nil {
		return HandshakeResult{}, err
	}

	result, err := ParseInitializeResponse(response)
	if err != nil {
		return HandshakeResult{}, err
	}

	return result, nil
}

// ParseInitializeResponse validates and parses initialize response payload.
func ParseInitializeResponse(payload []byte) (HandshakeResult, error) {
	if len(payload) == 0 {
		return HandshakeResult{}, errors.New("initialize response is empty")
	}

	if !looksLikeJSON(payload) {
		var err error
		payload, err = extractSSEData(payload)
		if err != nil {
			return HandshakeResult{}, err
		}
	}

	var response jsonRPCResponse
	if err := json.Unmarshal(payload, &response); err != nil {
		return HandshakeResult{}, fmt.Errorf("failed to parse initialize response: %w", err)
	}

	if response.Error != nil {
		return HandshakeResult{}, fmt.Errorf("initialize failed: %s", response.Error.Message)
	}

	if response.Result == nil {
		return HandshakeResult{}, errors.New("initialize response missing result")
	}

	if response.Result.ProtocolVersion == "" {
		return HandshakeResult{}, errors.New("initialize response missing protocolVersion")
	}
	if response.Result.ServerInfo.Name == "" || response.Result.ServerInfo.Version == "" {
		return HandshakeResult{}, errors.New("initialize response missing serverInfo")
	}
	if response.Result.Capabilities == nil {
		return HandshakeResult{}, errors.New("initialize response missing capabilities")
	}

	return HandshakeResult{
		ProtocolVersion: response.Result.ProtocolVersion,
		ServerInfo:      response.Result.ServerInfo,
		Capabilities:    response.Result.Capabilities,
	}, nil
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
		return nil, fmt.Errorf("failed to read initialize response stream: %w", err)
	}
	return nil, errors.New("initialize response missing data")
}
