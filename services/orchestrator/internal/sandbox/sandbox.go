// Package sandbox applies the process-level limits every learner run gets:
// a minimal environment, a capped output buffer, a per-process heap ceiling
// on the BEAM, and (on Linux, when configured) a separate unprivileged user
// and a process group that is killed as a whole on timeout.
//
// This is defence in depth, not a security boundary on its own: the container
// must still hold no secrets that learner code could use.
package sandbox

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
)

// MaxOutputBytes caps what one run may print before it is stopped.
const MaxOutputBytes = 256 * 1024

// HeapLimitWords is the default max_heap_size for every BEAM process
// (16M words = 128 MB on 64-bit); a process that exceeds it is killed.
const HeapLimitWords = "16777216"

// ErlFlags returns the emulator flags added in front of every learner `erl` run.
func ErlFlags() []string {
	return []string{"+hmax", HeapLimitWords, "+hmaxk", "true"}
}

// Prepare configures cmd before it starts. workDir becomes HOME and TMPDIR.
func Prepare(cmd *exec.Cmd, workDir string) {
	cmd.Dir = workDir
	cmd.Env = minimalEnv(workDir)
	platformPrepare(cmd, workDir)
}

// PrepareWorkspace makes a freshly created session directory usable by the
// sandbox user (no-op unless a sandbox user is configured).
func PrepareWorkspace(dir string) error {
	return platformPrepareWorkspace(dir)
}

func minimalEnv(workDir string) []string {
	if !platformClearsEnv() {
		return os.Environ()
	}
	env := []string{
		"HOME=" + workDir,
		"TMPDIR=" + workDir,
		"LANG=C.UTF-8",
	}
	if p := os.Getenv("PATH"); p != "" {
		env = append(env, "PATH="+p)
	}
	return env
}

// CappedBuffer collects output up to a limit. Once the limit is passed it
// drops further output, marks itself truncated and calls onOverflow once,
// which the caller uses to kill the run.
type CappedBuffer struct {
	mu         sync.Mutex
	buf        bytes.Buffer
	limit      int
	truncated  bool
	onOverflow func()
	scrubDir   string
}

func NewCappedBuffer(limit int, onOverflow func()) *CappedBuffer {
	return &CappedBuffer{limit: limit, onOverflow: onOverflow}
}

func (c *CappedBuffer) Write(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.truncated {
		return len(p), nil
	}
	room := c.limit - c.buf.Len()
	if len(p) <= room {
		c.buf.Write(p)
		return len(p), nil
	}
	if room > 0 {
		c.buf.Write(p[:room])
	}
	c.truncated = true
	if c.onOverflow != nil {
		go c.onOverflow()
	}
	return len(p), nil
}

func (c *CappedBuffer) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := Scrub(c.buf.String(), c.scrubDir)
	if c.truncated {
		out += "\n[output truncated: the program printed more than 256 KB and was stopped]"
	}
	return out
}

func (c *CappedBuffer) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.Len()
}

func (c *CappedBuffer) Truncated() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.truncated
}

// Kill stops the run and everything it started.
func Kill(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	platformKill(cmd)
}

var learnerPath = regexp.MustCompile(`^(src/|include/)?[A-Za-z][A-Za-z0-9_]{0,63}\.(erl|hrl)$`)

// ValidLearnerPath reports whether a client-supplied file path is one the
// workspace accepts: a module or header name, optionally under src/ or include/.
func ValidLearnerPath(p string) bool {
	return learnerPath.MatchString(p)
}

// ResolveInside joins rel onto base and confirms the result stays inside base.
func ResolveInside(base, rel string) (string, bool) {
	if !ValidLearnerPath(rel) {
		return "", false
	}
	full := filepath.Join(base, filepath.FromSlash(rel))
	cleanBase := filepath.Clean(base) + string(filepath.Separator)
	if !strings.HasPrefix(full, cleanBase) {
		return "", false
	}
	return full, true
}

// Scrub removes the server-side workspace path from text shown to learners.
func Scrub(text, workDir string) string {
	if workDir == "" || text == "" {
		return text
	}
	for _, prefix := range []string{
		filepath.Clean(workDir) + string(filepath.Separator),
		filepath.Clean(workDir) + "/",
		filepath.ToSlash(filepath.Clean(workDir)) + "/",
		filepath.Clean(workDir),
		filepath.ToSlash(filepath.Clean(workDir)),
	} {
		text = strings.ReplaceAll(text, prefix, "")
	}
	return text
}

// Bytes returns the captured output with the workspace path removed.
func (c *CappedBuffer) Bytes() []byte { return []byte(c.String()) }

// WithScrub makes String and Bytes hide workDir from learner-facing output.
func (c *CappedBuffer) WithScrub(workDir string) *CappedBuffer {
	c.mu.Lock()
	c.scrubDir = workDir
	c.mu.Unlock()
	return c
}
