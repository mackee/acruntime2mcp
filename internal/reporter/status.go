package reporter

import (
	"fmt"
	"io"
)

// StatusReporter reports startup status.
type StatusReporter interface {
	OnStart(target string)
	OnSuccess(target string)
	OnFailure(target string, err error)
}

type statusReporter struct {
	stdout io.Writer
	stderr io.Writer
}

// NewStatusReporter creates a reporter writing to stdout/stderr.
func NewStatusReporter(stdout, stderr io.Writer) StatusReporter {
	return &statusReporter{stdout: stdout, stderr: stderr}
}

func (r *statusReporter) OnStart(target string) {
	fmt.Fprintf(r.stderr, "Verifying connectivity to %s...\n", target)
}

func (r *statusReporter) OnSuccess(target string) {
	fmt.Fprintf(r.stderr, "Startup handshake succeeded for %s\n", target)
}

func (r *statusReporter) OnFailure(target string, err error) {
	fmt.Fprintf(r.stderr, "Startup handshake failed for %s: %v\n", target, err)
}
