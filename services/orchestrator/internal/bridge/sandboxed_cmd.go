package bridge

import (
	"context"
	"os/exec"

	"github.com/beamforge/orchestrator/internal/pool"
	"github.com/beamforge/orchestrator/internal/sandbox"
)

// newErlCmd builds an `erl` command for learner code: heap ceiling, minimal
// environment, separate user and process group (Linux), and capped output
// with the workspace path removed.
func (r *Runner) newErlCmd(ctx context.Context, session *pool.Session, args ...string) (*exec.Cmd, *sandbox.CappedBuffer, *sandbox.CappedBuffer) {
	full := append(sandbox.ErlFlags(), args...)
	cmd := exec.CommandContext(ctx, r.poolMgr.ErlPath(), full...)
	sandbox.Prepare(cmd, session.WorkspaceDir)
	kill := func() { sandbox.Kill(cmd) }
	stdout := sandbox.NewCappedBuffer(sandbox.MaxOutputBytes, kill).WithScrub(session.WorkspaceDir)
	stderr := sandbox.NewCappedBuffer(sandbox.MaxOutputBytes, kill).WithScrub(session.WorkspaceDir)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	return cmd, stdout, stderr
}

// newErlcCmd builds the compiler command; stdout and stderr share one capped buffer.
func (r *Runner) newErlcCmd(ctx context.Context, session *pool.Session, args ...string) (*exec.Cmd, *sandbox.CappedBuffer) {
	cmd := exec.CommandContext(ctx, r.poolMgr.ErlcPath(), args...)
	sandbox.Prepare(cmd, session.WorkspaceDir)
	out := sandbox.NewCappedBuffer(sandbox.MaxOutputBytes, func() { sandbox.Kill(cmd) }).WithScrub(session.WorkspaceDir)
	cmd.Stdout = out
	cmd.Stderr = out
	return cmd, out
}
