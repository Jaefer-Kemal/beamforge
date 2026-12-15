//go:build linux

package sandbox

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
	"time"
)

// sandboxCredential returns the unprivileged user learner code runs as, taken
// from BEAMFORGE_SANDBOX_UID / BEAMFORGE_SANDBOX_GID. It is only used when the
// orchestrator itself runs as root (as it does in the Docker image); otherwise
// runs keep the current user.
func sandboxCredential() *syscall.Credential {
	if os.Geteuid() != 0 {
		return nil
	}
	uid, err1 := strconv.Atoi(os.Getenv("BEAMFORGE_SANDBOX_UID"))
	gid, err2 := strconv.Atoi(os.Getenv("BEAMFORGE_SANDBOX_GID"))
	if err1 != nil || err2 != nil || uid <= 0 || gid <= 0 {
		return nil
	}
	return &syscall.Credential{Uid: uint32(uid), Gid: uint32(gid), NoSetGroups: true}
}

func platformClearsEnv() bool { return true }

// platformIsolated reports whether learner runs use a separate user.
func platformIsolated() bool { return sandboxCredential() != nil }

func platformPrepare(cmd *exec.Cmd, workDir string) {
	attr := &syscall.SysProcAttr{Setpgid: true}
	if cred := sandboxCredential(); cred != nil {
		attr.Credential = cred
	}
	cmd.SysProcAttr = attr
	// On context timeout, kill the whole process group, not just `erl`.
	cmd.Cancel = func() error {
		platformKill(cmd)
		return nil
	}
	cmd.WaitDelay = 2 * time.Second
}

func platformPrepareWorkspace(dir string) error {
	cred := sandboxCredential()
	if cred == nil {
		return nil
	}
	return chownTree(dir, int(cred.Uid), int(cred.Gid))
}

func chownTree(dir string, uid, gid int) error {
	if err := os.Chown(dir, uid, gid); err != nil {
		return err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		p := dir + string(os.PathSeparator) + e.Name()
		if e.IsDir() {
			if err := chownTree(p, uid, gid); err != nil {
				return err
			}
		} else if err := os.Chown(p, uid, gid); err != nil {
			return err
		}
	}
	return nil
}

func platformKill(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	// Negative pid = the process group started with Setpgid.
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	_ = cmd.Process.Kill()
}
