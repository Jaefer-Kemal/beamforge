package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/beamforge/orchestrator/internal/bridge"
	"github.com/beamforge/orchestrator/internal/gateway"
	"github.com/beamforge/orchestrator/internal/pool"
	"github.com/beamforge/orchestrator/internal/sandbox"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Resolve monorepo root directory
	projectRoot := findProjectRoot()
	log.Printf("[BeamForge] Monorepo root detected: %s", projectRoot)

	// Initialize pool manager and runner
	poolMgr, err := pool.NewManager(projectRoot)
	if err != nil {
		log.Fatalf("[BeamForge] Failed to initialize pool manager: %v", err)
	}

	runner := bridge.NewRunner(poolMgr)
	wsHandler := gateway.NewHandler(poolMgr, runner)

	handler := buildRouter(poolMgr, runner, wsHandler)

	serverAddr := ":" + port
	log.Printf("====================================================================")
	log.Printf("==> [BeamForge Orchestrator] Gateway running on http://localhost%s", serverAddr)
	log.Printf("    Mode        : Native BEAM Bridge (Erlang/OTP %s)", poolMgr.OTPRelease())
	log.Printf("    WebSocket   : ws://localhost%s/ws", serverAddr)
	log.Printf("    REST Health : http://localhost%s/health", serverAddr)
	log.Printf("====================================================================")

	if err := http.ListenAndServe(serverAddr, handler); err != nil {
		log.Fatalf("Server terminated: %v", err)
	}
}

func buildRouter(poolMgr *pool.Manager, runner *bridge.Runner, wsHandler *gateway.Handler) http.Handler {
	mux := http.NewServeMux()

	// 1. Healthcheck Endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]interface{}{
			"status":         "ok",
			"otp_release":    poolMgr.OTPRelease(),
			"mode":           "native_beam_bridge",
			"pool_warm":      poolMgr.WarmCount(),
			"max_workers":    poolMgr.MaxWorkers(),
			"active_workers": poolMgr.ActiveWorkers(),
			"timestamp":      time.Now().UTC().Format(time.RFC3339),
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	// Root Welcome / Discovery / WebSocket Fallback Endpoint
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		// If client attempted a WebSocket upgrade at root, upgrade cleanly via wsHandler
		if r.Header.Get("Upgrade") == "websocket" {
			wsHandler.ServeWS(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		resp := map[string]interface{}{
			"service":   "BeamForge Orchestrator",
			"status":    "ok",
			"ws":        "/ws",
			"health":    "/health",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		}
		_ = json.NewEncoder(w).Encode(resp)
	})

	// 2. 5-Channel Multiplexed WebSocket Gateway
	mux.HandleFunc("/ws", wsHandler.ServeWS)

	// 3. REST Verification Endpoint (Fallback)
	mux.HandleFunc("/api/v1/verify", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			ExerciseID   string                        `json:"exercise_id"`
			SessionID    string                        `json:"session_id"`
			Files        map[string]string             `json:"files"`
			VisibleTests []bridge.VisibleTestCaseInput `json:"visible_tests"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		req.SessionID = gateway.NewSessionID("http") // never reuse a client-chosen workspace

		session, err := poolMgr.ClaimSession(req.SessionID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer poolMgr.ReleaseSession(req.SessionID)

		ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
		defer cancel()

		report, err := runner.RunVerification(ctx, session, req.ExerciseID, req.Files, req.VisibleTests...)
		if report != nil {
			report.VerdictToken = sandbox.SignVerdict(req.ExerciseID, report.Verdict, report.Score, req.Files)
		}
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error(), "report": report})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(report)
	})

	// 4. REST Run Endpoint (Visible test cases & stdout)
	mux.HandleFunc("/api/v1/run", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			ExerciseID      string                        `json:"exercise_id"`
			SessionID       string                        `json:"session_id"`
			Files           map[string]string             `json:"files"`
			CustomTestCalls []string                      `json:"custom_test_calls"`
			VisibleTests    []bridge.VisibleTestCaseInput `json:"visible_tests"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		req.SessionID = gateway.NewSessionID("http") // never reuse a client-chosen workspace

		session, err := poolMgr.ClaimSession(req.SessionID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer poolMgr.ReleaseSession(req.SessionID)

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		result, err := runner.RunCode(ctx, session, req.ExerciseID, req.Files, req.CustomTestCalls, req.VisibleTests...)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"error": err.Error(), "result": result})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(result)
	})

	// 4. REST Shell Eval Endpoint (Fallback)
	// /api/v1/eval was removed: it evaluated arbitrary expressions outside the
	// compile, AST and limit checks. Use /api/v1/run.

	mux.HandleFunc("/api/v1/lint", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			Code      string `json:"code"`
			Filename  string `json:"filename"`
			SessionID string `json:"session_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		if req.Filename == "" {
			req.Filename = "src/buffer.erl"
		}
		req.SessionID = gateway.NewSessionID("http") // never reuse a client-chosen workspace

		session, err := poolMgr.ClaimSession(req.SessionID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer poolMgr.ReleaseSession(req.SessionID)

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		diags, rawOut, err := runner.CompileFiles(ctx, session, map[string]string{req.Filename: req.Code})
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"diagnostics": diags,
			"raw_output":  rawOut,
			"error":       err,
		})
	})

	// 6. REST Live XMPP Capstone Chat & Chaos Endpoint
	mux.HandleFunc("/api/v1/xmpp/chat", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			SessionID       string            `json:"session_id"`
			Action          string            `json:"action"`
			Message         string            `json:"message"`
			MsgID           string            `json:"msg_id"`
			BobOnline       bool              `json:"bob_online"`
			OfflineMessages []string          `json:"offline_messages"`
			Files           map[string]string `json:"files"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		sessionID := gateway.NewSessionID("xmpp") // never reuse a client-chosen workspace

		session, err := poolMgr.ClaimSession(sessionID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer poolMgr.ReleaseSession(sessionID)

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		resp, err := runner.RunXmppChat(ctx, session, bridge.XmppChatRequest{
			Action:          req.Action,
			Message:         req.Message,
			MsgID:           req.MsgID,
			BobOnline:       req.BobOnline,
			OfflineMessages: req.OfflineMessages,
			Files:           req.Files,
		})
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{"ok": false, "error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	// CORS Wrapper
	return enableCORS(mux)
}

// enableCORS applies the edge rules to every request: an origin allow-list,
// a body size cap and per-IP rate limits on the grader endpoints.
func enableCORS(next http.Handler) http.Handler {
	heavy := gateway.NewRateLimiter(20, 1.0/3.0) // run, verify, chat: burst 20, then 1 every 3 s
	light := gateway.NewRateLimiter(60, 2)       // lint: burst 60, then 2 a second
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if !gateway.OriginAllowed(origin) {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, gateway.MaxRequestBytes)
		}
		if r.Method == http.MethodPost {
			limiter := heavy
			if r.URL.Path == "/api/v1/lint" {
				limiter = light
			}
			if !limiter.Allow(gateway.ClientIP(r)) {
				w.Header().Set("Retry-After", "5")
				http.Error(w, "too many requests; wait a few seconds and try again", http.StatusTooManyRequests)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func findProjectRoot() string {
	if env := os.Getenv("PROJECT_ROOT"); env != "" {
		if _, err := os.Stat(filepath.Join(env, "runtimes", "erl-harness")); err == nil {
			return env
		}
	}

	var candidates []string

	// 1. Walk upward from executable path
	if exePath, err := os.Executable(); err == nil {
		dir := filepath.Dir(exePath)
		for i := 0; i < 6; i++ {
			candidates = append(candidates, dir)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	// 2. Walk upward from current working directory
	if cwd, err := os.Getwd(); err == nil {
		dir := cwd
		for i := 0; i < 6; i++ {
			candidates = append(candidates, dir)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}

	for _, cand := range candidates {
		cand = filepath.Clean(cand)
		harnessPath := filepath.Join(cand, "runtimes", "erl-harness")
		if info, err := os.Stat(harnessPath); err == nil && info.IsDir() {
			return cand
		}
	}

	cwd, _ := os.Getwd()
	return cwd
}
