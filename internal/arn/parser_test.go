package arn

import (
	"testing"
)

func TestParseARN_ValidARN(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantRegion string
		wantAcct   string
		wantResID  string
	}{
		{
			name:       "standard bedrock-agentcore runtime ARN",
			input:      "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/abcdef123456",
			wantRegion: "us-west-2",
			wantAcct:   "123456789012",
			wantResID:  "abcdef123456",
		},
		{
			name:       "ap-northeast-1 region ARN",
			input:      "arn:aws:bedrock-agentcore:ap-northeast-1:987654321098:runtime/xyz789",
			wantRegion: "ap-northeast-1",
			wantAcct:   "987654321098",
			wantResID:  "xyz789",
		},
		{
			name:       "eu-central-1 region ARN",
			input:      "arn:aws:bedrock-agentcore:eu-central-1:111222333444:runtime/test-resource-id",
			wantRegion: "eu-central-1",
			wantAcct:   "111222333444",
			wantResID:  "test-resource-id",
		},
		{
			name:       "resource ID with hyphens and numbers",
			input:      "arn:aws:bedrock-agentcore:us-east-1:000000000000:runtime/my-agent-runtime-123",
			wantRegion: "us-east-1",
			wantAcct:   "000000000000",
			wantResID:  "my-agent-runtime-123",
		},
		{
			name:       "resource ID with underscores",
			input:      "arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:runtime/my_mcp_server-AbCd1234Ef",
			wantRegion: "ap-northeast-1",
			wantAcct:   "123456789012",
			wantResID:  "my_mcp_server-AbCd1234Ef",
		},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := parser.Parse(tt.input)
			if err != nil {
				t.Fatalf("Parse() unexpected error: %v", err)
			}
			if info.Region != tt.wantRegion {
				t.Errorf("Region = %q, want %q", info.Region, tt.wantRegion)
			}
			if info.AccountID != tt.wantAcct {
				t.Errorf("AccountID = %q, want %q", info.AccountID, tt.wantAcct)
			}
			if info.ResourceID != tt.wantResID {
				t.Errorf("ResourceID = %q, want %q", info.ResourceID, tt.wantResID)
			}
			if info.FullARN != tt.input {
				t.Errorf("FullARN = %q, want %q", info.FullARN, tt.input)
			}
		})
	}
}

func TestParseARN_InvalidARN(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{
			name:  "empty string",
			input: "",
		},
		{
			name:  "not an ARN",
			input: "not-an-arn",
		},
		{
			name:  "wrong prefix",
			input: "arn:azure:bedrock-agentcore:us-west-2:123456789012:runtime/abc",
		},
		{
			name:  "wrong service (bedrock instead of bedrock-agentcore)",
			input: "arn:aws:bedrock:us-west-2:123456789012:runtime/abc",
		},
		{
			name:  "wrong service (s3)",
			input: "arn:aws:s3:us-west-2:123456789012:runtime/abc",
		},
		{
			name:  "wrong resource type",
			input: "arn:aws:bedrock-agentcore:us-west-2:123456789012:bucket/abc",
		},
		{
			name:  "missing resource ID",
			input: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/",
		},
		{
			name:  "missing resource type separator",
			input: "arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime",
		},
		{
			name:  "invalid account ID format (non-numeric)",
			input: "arn:aws:bedrock-agentcore:us-west-2:abc123:runtime/xyz",
		},
		{
			name:  "partial ARN",
			input: "arn:aws:bedrock-agentcore",
		},
	}

	parser := NewParser()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parser.Parse(tt.input)
			if err == nil {
				t.Errorf("Parse() expected error for input %q, got nil", tt.input)
			}
		})
	}
}
