// Package arn provides ARN parsing functionality for Amazon Bedrock AgentCore Runtime.
package arn

import (
	"errors"
	"regexp"
)

// Info holds the parsed components of an AgentCore Runtime ARN.
type Info struct {
	Region     string
	AccountID  string
	ResourceID string
	FullARN    string
}

// Parser parses AgentCore Runtime ARNs.
type Parser interface {
	// Parse parses an ARN string and returns its components.
	// Returns an error if the ARN is invalid.
	Parse(arn string) (Info, error)
}

// arnParser implements Parser for Bedrock AgentCore Runtime ARNs.
type arnParser struct {
	pattern *regexp.Regexp
}

// NewParser creates a new ARN parser.
func NewParser() Parser {
	// ARN format: arn:aws:bedrock-agentcore:region:account-id:runtime/resource-id
	// region: e.g., us-west-2, ap-northeast-1, eu-central-1
	// account-id: 12-digit number
	// resource-id: alphanumeric with hyphens and underscores
	pattern := regexp.MustCompile(
		`^arn:aws:bedrock-agentcore:([a-z]{2}-[a-z]+-\d+):(\d{12}):runtime/([a-zA-Z0-9][a-zA-Z0-9\-_]*)$`,
	)
	return &arnParser{pattern: pattern}
}

// Parse parses an ARN string and extracts region, account ID, and resource ID.
func (p *arnParser) Parse(arn string) (Info, error) {
	if arn == "" {
		return Info{}, errors.New("ARN cannot be empty")
	}

	matches := p.pattern.FindStringSubmatch(arn)
	if matches == nil {
		return Info{}, errors.New("invalid ARN format: expected arn:aws:bedrock-agentcore:REGION:ACCOUNT_ID:runtime/RESOURCE_ID")
	}

	return Info{
		Region:     matches[1],
		AccountID:  matches[2],
		ResourceID: matches[3],
		FullARN:    arn,
	}, nil
}
