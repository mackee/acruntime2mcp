package reporter

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestStatusReporter_OnStart(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := NewStatusReporter(&stdout, &stderr)

	r.OnStart("arn:test")

	if !strings.Contains(stderr.String(), "arn:test") {
		t.Fatalf("stderr should include target, got %q", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout should be empty, got %q", stdout.String())
	}
}

func TestStatusReporter_OnSuccess(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := NewStatusReporter(&stdout, &stderr)

	r.OnSuccess("arn:test")

	if !strings.Contains(stderr.String(), "arn:test") {
		t.Fatalf("stderr should include target, got %q", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout should be empty, got %q", stdout.String())
	}
}

func TestStatusReporter_OnFailure(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := NewStatusReporter(&stdout, &stderr)

	r.OnFailure("arn:test", errors.New("boom"))

	if !strings.Contains(stderr.String(), "arn:test") {
		t.Fatalf("stderr should include target, got %q", stderr.String())
	}
	if !strings.Contains(stderr.String(), "boom") {
		t.Fatalf("stderr should include error, got %q", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout should be empty, got %q", stdout.String())
	}
}
