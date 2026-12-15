//go:build !linux

package sandbox

import "os/exec"

// On Windows and macOS (local development) runs keep the developer's
// environment and user; only the output cap and heap limit apply.

func platformClearsEnv() bool { return false }

// Local development: signing is allowed so the full flow can be tested.
func platformIsolated() bool { return true }

func platformPrepare(cmd *exec.Cmd, workDir string) {}

func platformPrepareWorkspace(dir string) error { return nil }

func platformKill(cmd *exec.Cmd) {
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}
