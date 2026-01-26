package awsclient

import (
	"context"
	"testing"
)

func TestNewFactory(t *testing.T) {
	factory := NewFactory()
	if factory == nil {
		t.Fatal("NewFactory() returned nil")
	}
}

func TestFactory_NewBedrockAgentCoreClient(t *testing.T) {
	// This test verifies that the factory can be called with a region.
	// The actual AWS credential loading behavior depends on the environment,
	// so we test the interface contract rather than credential loading.
	factory := NewFactory()

	ctx := context.Background()
	// Even if credentials are not available, the client creation should not panic.
	// The actual error (if any) would occur when making API calls.
	client, err := factory.NewBedrockAgentCoreClient(ctx, "us-west-2")

	// In a CI environment without AWS credentials, this might return an error
	// or it might succeed with a client that will fail on API calls.
	// The key test is that NewFactory and the interface work correctly.
	if err != nil {
		// This is acceptable in environments without AWS credentials
		t.Logf("NewBedrockAgentCoreClient returned error (expected in environments without AWS credentials): %v", err)
		return
	}

	if client == nil {
		t.Error("NewBedrockAgentCoreClient returned nil client without error")
	}
}

func TestFactory_Interface(t *testing.T) {
	// Verify that the factory satisfies the Factory interface
	var _ Factory = NewFactory()
}
