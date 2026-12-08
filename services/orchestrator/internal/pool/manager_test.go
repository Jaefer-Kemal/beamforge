package pool_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/beamforge/orchestrator/internal/pool"
)

func findProjectRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd failed: %v", err)
	}
	dir := wd
	for i := 0; i < 6; i++ {
		if _, err := os.Stat(filepath.Join(dir, "runtimes", "erl-harness")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	t.Fatalf("failed to locate project root from %s", wd)
	return ""
}

func TestManagerSessionRefCountPreventsPrematureCleanup(t *testing.T) {
	mgr, err := pool.NewManager(findProjectRoot(t))
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	const sharedID = "concurrent-lint-and-verify-session"
	s1, err := mgr.ClaimSession(sharedID)
	if err != nil {
		t.Fatalf("first ClaimSession failed: %v", err)
	}
	s2, err := mgr.ClaimSession(sharedID)
	if err != nil {
		t.Fatalf("second ClaimSession failed: %v", err)
	}
	if s1 != s2 {
		t.Fatalf("expected identical *Session for matching ID")
	}
	if s1.RefCount != 2 {
		t.Fatalf("expected RefCount=2 after two claims, got %d", s1.RefCount)
	}

	wsDir := s1.WorkspaceDir
	mgr.ReleaseSession(sharedID)
	if _, err := os.Stat(wsDir); err != nil {
		t.Fatalf("WorkspaceDir deleted prematurely while RefCount=1 remains: %v", err)
	}
	if s1.RefCount != 1 {
		t.Fatalf("expected RefCount=1 after first release, got %d", s1.RefCount)
	}

	mgr.ReleaseSession(sharedID)
	if _, err := os.Stat(wsDir); !os.IsNotExist(err) {
		t.Fatalf("expected WorkspaceDir to be removed after final release, stat err=%v", err)
	}
}

func TestManagerLintSemaphoreIsolatedFromWorkerSemaphore(t *testing.T) {
	mgr, err := pool.NewManager(findProjectRoot(t))
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// Saturate all worker slots first.
	var workerReleases []func()
	for i := 0; i < mgr.MaxWorkers(); i++ {
		rel, err := mgr.AcquireWorker(ctx, 200*time.Millisecond)
		if err != nil {
			t.Fatalf("AcquireWorker #%d failed unexpectedly: %v", i, err)
		}
		workerReleases = append(workerReleases, rel)
	}
	defer func() {
		for _, rel := range workerReleases {
			rel()
		}
	}()

	// Lint slot must still be immediately acquirable even while workers are saturated.
	lintRel, err := mgr.AcquireLint(ctx, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("AcquireLint blocked by saturated workers: %v", err)
	}
	lintRel()

	// Conversely, saturating lint slots must not block a free worker once workers release.
	workerReleases[0]()
	workerReleases = workerReleases[1:]

	l1, err := mgr.AcquireLint(ctx, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("AcquireLint #1 failed: %v", err)
	}
	l2, err := mgr.AcquireLint(ctx, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("AcquireLint #2 failed: %v", err)
	}
	defer l1()
	defer l2()

	wRel, err := mgr.AcquireWorker(ctx, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("AcquireWorker blocked by saturated lint semaphore: %v", err)
	}
	wRel()
}
