package startup

import (
	"context"

	"github.com/mackee/acruntime2mcp/internal/handshake"
	"github.com/mackee/acruntime2mcp/internal/reporter"
)

// Gate coordinates startup handshake and request acceptance.
type Gate struct {
	Handshake handshake.StartupHandshakeService
	Reporter  reporter.StatusReporter
	Target    string
}

// Run performs handshake before starting request handling.
func (g Gate) Run(ctx context.Context, runServer func() error) error {
	g.Reporter.OnStart(g.Target)

	_, err := g.Handshake.Run(ctx)
	if err != nil {
		g.Reporter.OnFailure(g.Target, err)
		return err
	}

	g.Reporter.OnSuccess(g.Target)
	return runServer()
}
