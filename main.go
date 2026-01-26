// Package main provides the CLI entry point for acruntime2mcp.
package main

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/arn"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/awsclient"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/errorhandler"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/proxy"
	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/server"
)

const (
	appName    = "acruntime2mcp"
	appVersion = "0.1.0"
)

func main() {
	code := run(os.Args[1:], os.Stdout, os.Stderr)
	os.Exit(code)
}

// run is the main entry point that can be tested.
func run(args []string, stdout, stderr io.Writer) int {
	errHandler := errorhandler.NewHandler(stderr)

	// Handle help flag
	for _, arg := range args {
		if arg == "-h" || arg == "--help" {
			printUsage(stdout)
			return 0
		}
	}

	// Check arguments
	if len(args) < 1 {
		printUsage(stderr)
		return 1
	}

	arnStr := args[0]

	// Parse ARN
	arnParser := arn.NewParser()
	arnInfo, err := arnParser.Parse(arnStr)
	if err != nil {
		fmt.Fprintf(stderr, "Error: invalid ARN format: %v\n", err)
		return 1
	}

	// Create context with signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		cancel()
	}()

	// Create AWS client
	factory := awsclient.NewFactory()
	client, err := factory.NewBedrockAgentCoreClient(ctx, arnInfo.Region)
	if err != nil {
		errHandler.LogError("main", err)
		fmt.Fprintf(stderr, "Error: failed to create AWS client: %v\n", err)
		return 1
	}

	// Create proxy
	proxyConfig := proxy.AgentCoreProxyConfig{
		AgentRuntimeARN: arnInfo.FullARN,
	}
	agentProxy := proxy.NewAgentCoreProxy(client, proxyConfig)
	defer agentProxy.Close()

	// Create server
	serverConfig := server.ProxyServerConfig{
		Name:    appName,
		Version: appVersion,
	}
	proxyServer := server.NewProxyServer(agentProxy, serverConfig)

	// Run stdio loop
	if err := runStdioLoop(ctx, proxyServer, os.Stdin, stdout, stderr); err != nil {
		if ctx.Err() != nil {
			// Context cancelled (graceful shutdown)
			return 0
		}
		errHandler.LogError("main", err)
		return 1
	}

	return 0
}

// scanResult holds the result of a scanner read operation.
type scanResult struct {
	line []byte
	err  error
	eof  bool
}

// runStdioLoop reads requests from stdin and writes responses to stdout.
func runStdioLoop(ctx context.Context, srv server.ProxyServer, stdin io.Reader, stdout, stderr io.Writer) error {
	scanner := bufio.NewScanner(stdin)
	lineCh := make(chan scanResult)

	// Read from stdin in a separate goroutine
	go func() {
		for scanner.Scan() {
			line := make([]byte, len(scanner.Bytes()))
			copy(line, scanner.Bytes())
			lineCh <- scanResult{line: line}
		}
		if err := scanner.Err(); err != nil {
			lineCh <- scanResult{err: err}
		} else {
			lineCh <- scanResult{eof: true}
		}
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case result := <-lineCh:
			if result.err != nil {
				return fmt.Errorf("stdin read error: %w", result.err)
			}
			if result.eof {
				return nil
			}

			if len(result.line) == 0 {
				continue
			}

			response, err := srv.HandleRequest(ctx, result.line)
			if err != nil {
				fmt.Fprintf(stderr, "Error handling request: %v\n", err)
				continue
			}

			// Write response followed by newline
			fmt.Fprintf(stdout, "%s\n", response)
		}
	}
}

// printUsage prints the usage message.
func printUsage(w io.Writer) {
	fmt.Fprintf(w, "Usage: %s <ARN>\n", appName)
	fmt.Fprintf(w, "\n")
	fmt.Fprintf(w, "%s is a stdio-based MCP proxy server that forwards requests\n", appName)
	fmt.Fprintf(w, "to Amazon Bedrock AgentCore Runtime.\n")
	fmt.Fprintf(w, "\n")
	fmt.Fprintf(w, "Arguments:\n")
	fmt.Fprintf(w, "  ARN    AgentCore Runtime ARN\n")
	fmt.Fprintf(w, "         Format: arn:aws:bedrock-agentcore:REGION:ACCOUNT_ID:runtime/RESOURCE_ID\n")
	fmt.Fprintf(w, "\n")
	fmt.Fprintf(w, "Examples:\n")
	fmt.Fprintf(w, "  %s arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/my-agent\n", appName)
	fmt.Fprintf(w, "\n")
	fmt.Fprintf(w, "Options:\n")
	fmt.Fprintf(w, "  -h, --help    Show this help message\n")
}
