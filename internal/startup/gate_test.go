package startup

import (
	"context"
	"errors"
	"testing"

	"github.com/mackee/mcp-proxy-for-agentcore-runtime/internal/handshake"
)

type fakeHandshake struct {
	result handshake.HandshakeResult
	err    error
}

func (f *fakeHandshake) Run(_ context.Context) (handshake.HandshakeResult, error) {
	return f.result, f.err
}

type fakeReporter struct {
	calls []string
}

func (f *fakeReporter) OnStart(target string) {
	f.calls = append(f.calls, "start:"+target)
}

func (f *fakeReporter) OnSuccess(target string) {
	f.calls = append(f.calls, "success:"+target)
}

func (f *fakeReporter) OnFailure(target string, err error) {
	f.calls = append(f.calls, "failure:"+target+":"+err.Error())
}

func TestGate_Run_Success(t *testing.T) {
	reporter := &fakeReporter{}
	gate := Gate{
		Handshake: &fakeHandshake{result: handshake.HandshakeResult{ProtocolVersion: "2024-11-05"}},
		Reporter:  reporter,
		Target:    "arn:test",
	}
	called := false

	err := gate.Run(context.Background(), func() error {
		called = true
		return nil
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !called {
		t.Fatal("runServer should be called after successful handshake")
	}
	if len(reporter.calls) != 2 || reporter.calls[0] != "start:arn:test" || reporter.calls[1] != "success:arn:test" {
		t.Fatalf("unexpected reporter calls: %v", reporter.calls)
	}
}

func TestGate_Run_Failure(t *testing.T) {
	reporter := &fakeReporter{}
	gate := Gate{
		Handshake: &fakeHandshake{err: errors.New("boom")},
		Reporter:  reporter,
		Target:    "arn:test",
	}
	called := false

	err := gate.Run(context.Background(), func() error {
		called = true
		return nil
	})

	if err == nil {
		t.Fatal("expected error")
	}
	if called {
		t.Fatal("runServer should not be called when handshake fails")
	}
	if len(reporter.calls) != 2 || reporter.calls[0] != "start:arn:test" {
		t.Fatalf("unexpected reporter calls: %v", reporter.calls)
	}
	if reporter.calls[1] != "failure:arn:test:boom" {
		t.Fatalf("unexpected reporter calls: %v", reporter.calls)
	}
}
