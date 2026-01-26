package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun_NoArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer

	exitCode := run([]string{}, &stdout, &stderr)

	if exitCode != 1 {
		t.Errorf("Expected exit code 1, got %d", exitCode)
	}

	if !strings.Contains(stderr.String(), "Usage:") {
		t.Error("Expected usage message in stderr")
	}
}

func TestRun_InvalidARN(t *testing.T) {
	var stdout, stderr bytes.Buffer

	exitCode := run([]string{"invalid-arn"}, &stdout, &stderr)

	if exitCode != 1 {
		t.Errorf("Expected exit code 1, got %d", exitCode)
	}

	if !strings.Contains(stderr.String(), "invalid ARN") {
		t.Errorf("Expected invalid ARN error message, got: %s", stderr.String())
	}
}

func TestRun_ValidARNFormat(t *testing.T) {
	// This test only validates ARN parsing, not actual AWS connection
	// because we don't want to make real AWS calls in unit tests.
	var stdout, stderr bytes.Buffer

	// We use a valid ARN format but expect it to fail on AWS connection
	// since we don't have real credentials configured in tests.
	_ = run([]string{"arn:aws:bedrock-agentcore:us-west-2:123456789012:runtime/test"}, &stdout, &stderr)

	// If the ARN was invalid, we would get "invalid ARN" error
	// Any other error (like credential error) means ARN parsing succeeded
	if strings.Contains(stderr.String(), "invalid ARN") {
		t.Error("ARN should be valid but got invalid ARN error")
	}
}

func TestRun_HelpFlag(t *testing.T) {
	var stdout, stderr bytes.Buffer

	exitCode := run([]string{"-h"}, &stdout, &stderr)

	// -h should show help and exit with code 0
	if exitCode != 0 {
		t.Errorf("Expected exit code 0 for help, got %d", exitCode)
	}

	output := stdout.String() + stderr.String()
	if !strings.Contains(output, "Usage:") || !strings.Contains(output, "ARN") {
		t.Error("Expected usage/help message")
	}
}
