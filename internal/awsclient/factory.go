// Package awsclient provides AWS SDK client factory with default credential chain support.
package awsclient

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockagentcore"
)

// Factory creates AWS SDK clients with proper authentication.
type Factory interface {
	// NewBedrockAgentCoreClient creates a new Bedrock AgentCore client
	// for the specified region using the default credential chain.
	// Returns an error if credentials cannot be loaded.
	NewBedrockAgentCoreClient(ctx context.Context, region string) (*bedrockagentcore.Client, error)
}

// factory implements Factory using aws-sdk-go-v2.
type factory struct{}

// NewFactory creates a new AWS client factory.
func NewFactory() Factory {
	return &factory{}
}

// NewBedrockAgentCoreClient creates a Bedrock AgentCore client
// using the AWS default credential chain (environment variables,
// ~/.aws/credentials, IAM role, etc.).
func (f *factory) NewBedrockAgentCoreClient(ctx context.Context, region string) (*bedrockagentcore.Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(region),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := bedrockagentcore.NewFromConfig(cfg)
	return client, nil
}
