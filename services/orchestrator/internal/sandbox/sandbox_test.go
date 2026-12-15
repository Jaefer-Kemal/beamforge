package sandbox

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestValidLearnerPath(t *testing.T) {
	ok := []string{"inventory.erl", "src/inventory.erl", "include/records.hrl", "src/xmpp_c2s_statem.erl"}
	bad := []string{"../x.erl", "src/../../etc/passwd", "/abs.erl", "src/a.beam", "ebin/x.erl", "src/.hidden.erl", "a b.erl", "src/x.erl\x00", `..\x.erl`, ""}
	for _, p := range ok {
		if !ValidLearnerPath(p) {
			t.Errorf("expected %q to be allowed", p)
		}
	}
	for _, p := range bad {
		if ValidLearnerPath(p) {
			t.Errorf("expected %q to be rejected", p)
		}
	}
}

func TestResolveInside(t *testing.T) {
	base := t.TempDir()
	if p, ok := ResolveInside(base, "src/a.erl"); !ok || !strings.HasPrefix(p, base) {
		t.Fatalf("valid path rejected: %q %v", p, ok)
	}
	if _, ok := ResolveInside(base, "../../app/bin/orchestrator"); ok {
		t.Fatal("traversal accepted")
	}
}

func TestCappedBufferStopsAndCallsOverflowOnce(t *testing.T) {
	calls := make(chan struct{}, 4)
	b := NewCappedBuffer(10, func() { calls <- struct{}{} })
	b.Write([]byte("12345"))
	b.Write([]byte("67890abc"))
	b.Write([]byte("more"))
	if !b.Truncated() {
		t.Fatal("expected truncated")
	}
	if !strings.HasPrefix(b.String(), "1234567890") || !strings.Contains(b.String(), "output truncated") {
		t.Fatalf("unexpected content %q", b.String())
	}
	time.Sleep(50 * time.Millisecond)
	if len(calls) != 1 {
		t.Fatalf("overflow called %d times", len(calls))
	}
}

func TestScrub(t *testing.T) {
	dir := filepath.Join(os.TempDir(), "beamforge_sandboxes", "bf_sess_ws-abc_123")
	in := dir + "/src/beam_intro.erl:1:1: syntax error before: "
	if got := Scrub(in, dir); got != "src/beam_intro.erl:1:1: syntax error before: " {
		t.Fatalf("got %q", got)
	}
}

func TestSignVerdict(t *testing.T) {
	files := map[string]string{"src/b.erl": "-module(b).", "src/a.erl": "-module(a)."}
	t.Setenv("BEAMFORGE_VERDICT_KEY", "")
	if SignVerdict("ch01-l02", "PASSED", 100, files) != "" {
		t.Fatal("signed without a key")
	}
	key := strings.Repeat("k", 40)
	t.Setenv("BEAMFORGE_VERDICT_KEY", key)
	if runtime.GOOS == "linux" && !platformIsolated() {
		if SignVerdict("ch01-l02", "PASSED", 100, files) != "" {
			t.Fatal("signed while learner code is not isolated")
		}
		t.Setenv("BEAMFORGE_SANDBOX_UID", "65534")
		t.Setenv("BEAMFORGE_SANDBOX_GID", "65534")
		if !platformIsolated() {
			t.Skip("not running as root; cannot test the isolated signing path")
		}
	}
	if SignVerdict("ch01-l02", "FAILED", 0, files) != "" {
		t.Fatal("signed a failure")
	}
	tok := SignVerdict("ch01-l02", "PASSED", 100, files)
	parts := strings.Split(tok, ".")
	if len(parts) != 2 {
		t.Fatalf("bad token %q", tok)
	}
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(parts[0]))
	if base64.RawURLEncoding.EncodeToString(mac.Sum(nil)) != parts[1] {
		t.Fatal("signature mismatch")
	}
	raw, _ := base64.RawURLEncoding.DecodeString(parts[0])
	var c verdictClaims
	_ = json.Unmarshal(raw, &c)
	if c.Ex != "ch01-l02" || c.St != "passed" || c.Fh != FilesHash(files) || c.Exp <= c.Iat {
		t.Fatalf("bad claims %+v", c)
	}
	// Logged so the web app's TypeScript implementation can be checked against it.
	t.Logf("FilesHash fixture: %s", FilesHash(map[string]string{"src/a.erl": "x", "src/b.erl": "y"}))
}

func erlOrSkip(t *testing.T) string {
	p, err := exec.LookPath("erl")
	if err != nil {
		t.Skip("erl not installed")
	}
	return p
}

func TestRunawayOutputIsCappedAndStopped(t *testing.T) {
	erl := erlOrSkip(t)
	dir := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, erl, append(ErlFlags(), "-noshell", "-eval", "F = fun L() -> io:format(\"spam spam spam spam spam~n\"), L() end, F().")...)
	Prepare(cmd, dir)
	out := NewCappedBuffer(MaxOutputBytes, func() { Kill(cmd) })
	cmd.Stdout, cmd.Stderr = out, out
	start := time.Now()
	_ = cmd.Run()
	if !out.Truncated() {
		t.Fatal("expected truncated output")
	}
	if took := time.Since(start); took > 10*time.Second {
		t.Fatalf("runaway program ran for %v", took)
	}
	if out.Len() > MaxOutputBytes {
		t.Fatalf("buffer exceeded cap: %d", out.Len())
	}
}

func TestTimeoutKillsChildProcesses(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("process groups are Linux-only")
	}
	erl := erlOrSkip(t)
	dir := t.TempDir()
	marker := "bf_sandbox_child_" + strings.ReplaceAll(filepath.Base(dir), "-", "")
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	// Start an OS child that outlives erl unless the whole group is killed.
	script := "os:cmd(\"sh -c 'exec -a " + marker + " sleep 120' &\"), timer:sleep(60000)."
	cmd := exec.CommandContext(ctx, erl, append(ErlFlags(), "-noshell", "-eval", script)...)
	Prepare(cmd, dir)
	_ = cmd.Run()
	time.Sleep(500 * time.Millisecond)
	ps, _ := exec.Command("pgrep", "-f", marker).Output()
	if strings.TrimSpace(string(ps)) != "" {
		_ = exec.Command("pkill", "-f", marker).Run()
		t.Fatalf("child process survived the timeout: pids %s", ps)
	}
}

func TestEnvironmentIsMinimal(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("environment is only cleared on Linux")
	}
	erl := erlOrSkip(t)
	t.Setenv("BEAMFORGE_VERDICT_KEY", "secret-value-that-must-not-leak-000000")
	dir := t.TempDir()
	cmd := exec.CommandContext(context.Background(), erl, append(ErlFlags(), "-noshell", "-eval", "io:format(\"~p\", [os:getenv(\"BEAMFORGE_VERDICT_KEY\")]), halt().")...)
	Prepare(cmd, dir)
	out := NewCappedBuffer(MaxOutputBytes, nil)
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Run(); err != nil {
		t.Fatalf("erl failed: %v %s", err, out.String())
	}
	if strings.Contains(out.String(), "secret-value") {
		t.Fatal("signing key visible to learner code")
	}
}
