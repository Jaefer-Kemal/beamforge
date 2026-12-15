package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/beamforge/orchestrator/internal/bridge"
	"github.com/beamforge/orchestrator/internal/pool"
	"github.com/beamforge/orchestrator/internal/sandbox"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return OriginAllowed(r.Header.Get("Origin"))
	},
}

type Frame struct {
	Channel int             `json:"channel"` // 1: PTY, 2: VFS, 3: LSP, 4: Telemetry, 5: Grader
	Type    string          `json:"type"`
	ID      string          `json:"id,omitempty"`
	Payload json.RawMessage `json:"payload"`
}

type ResponseFrame struct {
	Channel int         `json:"channel"`
	Type    string      `json:"type"`
	ID      string      `json:"id,omitempty"`
	Payload interface{} `json:"payload"`
}

type Handler struct {
	poolMgr *pool.Manager
	runner  *bridge.Runner
	limiter *RateLimiter
}

func NewHandler(poolMgr *pool.Manager, runner *bridge.Runner) *Handler {
	return &Handler{
		poolMgr: poolMgr,
		runner:  runner,
		limiter: NewRateLimiter(20, 1.0/3.0),
	}
}

func (h *Handler) ServeWS(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS Gateway] Upgrade error: %v", err)
		return
	}
	defer conn.Close()

	// Never reuse a client-chosen workspace ID.
	sessionID := NewSessionID("ws")
	conn.SetReadLimit(MaxRequestBytes)
	clientIP := ClientIP(r)
	inFlight := make(chan struct{}, MaxInFlightPerConn)

	session, err := h.poolMgr.ClaimSession(sessionID)
	if err != nil {
		log.Printf("[WS Gateway] Failed to claim session %s: %v", sessionID, err)
		return
	}
	defer h.poolMgr.ReleaseSession(sessionID)

	var writeMu sync.Mutex
	sendResponse := func(resp ResponseFrame) {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = conn.WriteJSON(resp)
	}

	// Send initial greeting with OTP release and session status
	sendResponse(ResponseFrame{
		Channel: 1,
		Type:    "connected",
		Payload: map[string]interface{}{
			"status":      "ok",
			"otp_release": h.poolMgr.OTPRelease(),
			"session_id":  session.ID,
			"banner":      fmt.Sprintf("Connected to the BeamForge grader (Erlang/OTP %s)", h.poolMgr.OTPRelease()),
		},
	})

	connCtx, connCancel := context.WithCancel(context.Background())
	defer connCancel()

	var wg sync.WaitGroup
	defer wg.Wait()

	for {
		messageType, data, err := conn.ReadMessage()
		if err != nil {
			break
		}

		if messageType == websocket.BinaryMessage && len(data) > 0 {
			channel := int(data[0])
			payload := string(data[1:])
			wg.Add(1)
			go func(ch int, p string) {
				defer wg.Done()
				ctx, cancel := context.WithTimeout(connCtx, 55*time.Second)
				defer cancel()
				h.handleBinaryChannel(ctx, ch, p, session, sendResponse)
			}(channel, payload)
		} else {
			var frame Frame
			if err := json.Unmarshal(data, &frame); err == nil {
				// Answer heartbeats & lightweight file sync inline without blocking on OTP subprocesses
				if frame.Channel == 0 || (frame.Channel == 2 && frame.Type != "lint") {
					h.handleJSONChannel(connCtx, frame, session, sendResponse)
					continue
				}
				if f := frame; f.Channel == 5 && !h.limiter.Allow(clientIP) {
					sendResponse(ResponseFrame{Channel: f.Channel, Type: "error", ID: f.ID, Payload: map[string]interface{}{"error": "too many requests; wait a few seconds and try again"}})
					continue
				}
				select {
				case inFlight <- struct{}{}:
				default:
					sendResponse(ResponseFrame{Channel: frame.Channel, Type: "error", ID: frame.ID, Payload: map[string]interface{}{"error": "too many requests in progress on this connection"}})
					continue
				}
				wg.Add(1)
				go func(f Frame) {
					defer wg.Done()
					defer func() { <-inFlight }()
					ctx, cancel := context.WithTimeout(connCtx, 55*time.Second)
					defer cancel()
					h.handleJSONChannel(ctx, f, session, sendResponse)
				}(frame)
			}
		}
	}
}

func (h *Handler) handleBinaryChannel(
	ctx context.Context,
	channel int,
	payload string,
	session *pool.Session,
	send func(ResponseFrame),
) {
	switch channel {
	case 1: // Channel 0x01: PTY / Shell evaluation
		res, _ := h.runner.EvalShell(ctx, session, payload)
		send(ResponseFrame{Channel: 1, Type: "shell_output", Payload: res})
	}
}

func (h *Handler) handleJSONChannel(
	ctx context.Context,
	frame Frame,
	session *pool.Session,
	send func(ResponseFrame),
) {
	switch frame.Channel {
	case 0: // 0x00 Control & Keep-Alive Heartbeat (prevents Render 100s proxy timeout)
		if frame.Type == "ping" {
			send(ResponseFrame{
				Channel: 0,
				Type:    "pong",
				ID:      frame.ID,
				Payload: map[string]interface{}{"status": "alive", "timestamp": time.Now().UTC().Format(time.RFC3339)},
			})
		}

	case 1: // 0x01 PTY
		var req struct {
			Command string `json:"command"`
		}
		_ = json.Unmarshal(frame.Payload, &req)
		out, err := h.runner.EvalShell(ctx, session, req.Command)
		if err != nil && out == "" {
			out = err.Error()
		}
		send(ResponseFrame{
			Channel: 1,
			Type:    "output",
			ID:      frame.ID,
			Payload: map[string]string{"text": out},
		})

	case 2: // 0x02 VFS
		var req struct {
			Files map[string]string `json:"files"`
		}
		_ = json.Unmarshal(frame.Payload, &req)
		if frame.Type == "lint" {
			diags, rawOut, err := h.runner.CompileFiles(ctx, session, req.Files)
			errStr := ""
			if err != nil {
				errStr = err.Error()
			}
			send(ResponseFrame{
				Channel: 3, // Emits to diagnostics channel
				Type:    "diagnostics",
				ID:      frame.ID,
				Payload: map[string]interface{}{
					"diagnostics": diags,
					"raw_output":  rawOut,
					"error":       errStr,
				},
			})
			return
		}
		// File sync writes to disk in <1ms without spawning erlc per keystroke (diagnostics come from debounced /api/v1/lint)
		if err := h.runner.SyncFiles(session, req.Files); err != nil {
			send(ResponseFrame{
				Channel: 2,
				Type:    "sync_error",
				ID:      frame.ID,
				Payload: map[string]string{"error": err.Error()},
			})
		}

	case 4: // 0x04 Telemetry / Chaos Faults
		switch frame.Type {
		case "kill_process":
			var req struct {
				PID string `json:"pid"`
			}
			_ = json.Unmarshal(frame.Payload, &req)
			chaosRes, err := h.runner.RunChaosKill(ctx, session, req.PID)
			send(ResponseFrame{
				Channel: 4,
				Type:    "chaos_result",
				ID:      frame.ID,
				Payload: map[string]interface{}{
					"result": chaosRes,
					"error":  err,
				},
			})

		case "xmpp_handshake":
			transcript, err := h.runner.RunXmppHandshake(ctx, session)
			send(ResponseFrame{
				Channel: 4,
				Type:    "xmpp_transcript",
				ID:      frame.ID,
				Payload: map[string]interface{}{
					"transcript": transcript,
					"error":      err,
				},
			})
		}

	case 5: // 0x05 Grader
		if frame.Type == "run_code" {
			var req struct {
				ExerciseID      string                        `json:"exercise_id"`
				Files           map[string]string             `json:"files"`
				CustomTestCalls []string                      `json:"custom_test_calls"`
				VisibleTests    []bridge.VisibleTestCaseInput `json:"visible_tests"`
			}
			_ = json.Unmarshal(frame.Payload, &req)

			send(ResponseFrame{
				Channel: 5,
				Type:    "run_progress",
				ID:      frame.ID,
				Payload: map[string]interface{}{"status": "running"},
			})

			res, err := h.runner.RunCode(ctx, session, req.ExerciseID, req.Files, req.CustomTestCalls, req.VisibleTests...)
			errStr := ""
			if err != nil {
				errStr = err.Error()
				if res == nil {
					res = &bridge.RunResult{
						Mode:       "run",
						ExerciseID: req.ExerciseID,
						CompileOk:  false,
						Stdout:     errStr,
						Diagnostics: []bridge.Diagnostic{{
							File:     "Orchestrator",
							Line:     1,
							Col:      1,
							Severity: "error",
							Message:  errStr,
						}},
					}
				}
			}
			send(ResponseFrame{
				Channel: 5,
				Type:    "run_result",
				ID:      frame.ID,
				Payload: map[string]interface{}{
					"exercise_id": req.ExerciseID,
					"result":      res,
					"error":       errStr,
				},
			})
			return
		}

		var req struct {
			ExerciseID   string                        `json:"exercise_id"`
			Files        map[string]string             `json:"files"`
			VisibleTests []bridge.VisibleTestCaseInput `json:"visible_tests"`
		}
		_ = json.Unmarshal(frame.Payload, &req)

		// Send "running" status for stage 1
		send(ResponseFrame{
			Channel: 5,
			Type:    "stage_progress",
			ID:      frame.ID,
			Payload: map[string]interface{}{"stage_index": 0, "status": "running"},
		})

		time.Sleep(100 * time.Millisecond)

		report, err := h.runner.RunVerification(ctx, session, req.ExerciseID, req.Files, req.VisibleTests...)
		if report != nil {
			report.VerdictToken = sandbox.SignVerdict(req.ExerciseID, report.Verdict, report.Score, req.Files)
		}
		errStr := ""
		if err != nil {
			errStr = err.Error()
			if report == nil {
				report = h.runner.GenerateFailureReport(req.ExerciseID, errStr)
			}
		}
		send(ResponseFrame{
			Channel: 5,
			Type:    "report",
			ID:      frame.ID,
			Payload: map[string]interface{}{
				"exercise_id": req.ExerciseID,
				"report":      report,
				"error":       errStr,
			},
		})
	}
}
