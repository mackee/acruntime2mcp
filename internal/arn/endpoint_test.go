package arn

import "testing"

func TestExtractEndpointName(t *testing.T) {
	tests := []struct {
		name    string
		arn     string
		want    string
		wantErr bool
	}{
		{
			name: "runtime-endpoint path",
			arn:  "arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:runtime/foo/runtime-endpoint/dev",
			want: "dev",
		},
		{
			name:    "agent endpoint arn without name",
			arn:     "arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:agentEndpoint/123e4567-e89b-12d3-a456-426614174000",
			wantErr: true,
		},
		{
			name:    "empty arn",
			arn:     "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExtractEndpointName(tt.arn)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got name %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("name = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExtractRuntimeARN(t *testing.T) {
	tests := []struct {
		name    string
		arn     string
		want    string
		wantErr bool
	}{
		{
			name: "runtime-endpoint path",
			arn:  "arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:runtime/foo/runtime-endpoint/dev",
			want: "arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:runtime/foo",
		},
		{
			name:    "agent endpoint arn without runtime",
			arn:     "arn:aws:bedrock-agentcore:ap-northeast-1:123456789012:agentEndpoint/123e4567-e89b-12d3-a456-426614174000",
			wantErr: true,
		},
		{
			name:    "empty arn",
			arn:     "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExtractRuntimeARN(tt.arn)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got runtime ARN %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("runtime ARN = %q, want %q", got, tt.want)
			}
		})
	}
}
