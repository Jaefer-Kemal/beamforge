package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/beamforge/orchestrator/internal/bridge"
	"github.com/beamforge/orchestrator/internal/pool"
	"github.com/gorilla/websocket"
)

func TestWSMuxSyncDoesNotBlockVerifyCh02L02(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd error: %v", err)
	}
	projectRoot := filepath.Clean(filepath.Join(wd, "..", "..", "..", ".."))

	poolMgr, err := pool.NewManager(projectRoot)
	if err != nil {
		t.Fatalf("NewManager failed: %v", err)
	}
	runner := bridge.NewRunner(poolMgr)
	handler := NewHandler(poolMgr, runner)

	srv := httptest.NewServer(http.HandlerFunc(handler.ServeWS))
	defer srv.Close()

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "?session_id=test-ws-ch02-l02"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("WebSocket dial failed: %v", err)
	}
	defer conn.Close()

	// Consume initial connected frame
	var connected ResponseFrame
	if err := conn.ReadJSON(&connected); err != nil {
		t.Fatalf("Failed reading connected greeting: %v", err)
	}
	if connected.Type != "connected" {
		t.Fatalf("Expected connected frame, got %+v", connected)
	}

	// Simulate rapid typing flood (20 un-debounced Channel 2 VFS syncs) followed by ping & submit
	for i := 0; i < 20; i++ {
		if err := conn.WriteJSON(map[string]interface{}{
			"channel": 2,
			"type":    "sync",
			"id":      "sync-" + string(rune('a'+i)),
			"payload": map[string]interface{}{
				"files": map[string]string{
					"src/guard_validator.erl": "-module(guard_validator).\n-export([validate_port/1, classify_temperature/1, safe_ratio/2]).\n%% draft\n",
				},
			},
		}); err != nil {
			t.Fatalf("WriteJSON sync failed: %v", err)
		}
	}

	if err := conn.WriteJSON(map[string]interface{}{
		"channel": 0,
		"type":    "ping",
		"id":      "ping-1",
		"payload": map[string]interface{}{},
	}); err != nil {
		t.Fatalf("WriteJSON ping failed: %v", err)
	}

	// Valid solution submitted immediately after rapid keystrokes
	sol := `-module(guard_validator).
-export([validate_port/1, classify_temperature/1, safe_ratio/2]).

validate_port(Port) when is_integer(Port), Port >= 1024, Port =< 65535 -> {ok, unprivileged_port};
validate_port(Port) when is_integer(Port), Port >= 1, Port =< 1023 -> {ok, privileged_port};
validate_port(_) -> {error, invalid_port}.

classify_temperature(T) when is_number(T), T =< 0 -> freezing;
classify_temperature(T) when is_number(T), T > 0, T =< 25 -> temperate;
classify_temperature(T) when is_number(T), T > 25 -> hot;
classify_temperature(_) -> {error, invalid_temperature}.

safe_ratio(N, D) when is_number(N), is_number(D), D =/= 0, (N / D) >= 2.0 -> high_ratio;
safe_ratio(N, D) when is_number(N), is_number(D), D =/= 0 -> normal_ratio;
safe_ratio(_, _) -> {error, invalid_ratio}.
`
	if err := conn.WriteJSON(map[string]interface{}{
		"channel": 5,
		"type":    "run_verification",
		"id":      "verify-1",
		"payload": map[string]interface{}{
			"exercise_id": "ch02-l02",
			"files":       map[string]string{"src/guard_validator.erl": sol},
		},
	}); err != nil {
		t.Fatalf("WriteJSON verify failed: %v", err)
	}

	_ = conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	var gotPong, gotStageProgress, gotReport bool
	var verdict string
	var score float64

	for !(gotPong && gotStageProgress && gotReport) {
		var resp ResponseFrame
		if err := conn.ReadJSON(&resp); err != nil {
			t.Fatalf("ReadJSON error (pong=%v, progress=%v, report=%v): %v", gotPong, gotStageProgress, gotReport, err)
		}
		if resp.Channel == 0 && resp.Type == "pong" {
			gotPong = true
		}
		if resp.Channel == 5 && resp.Type == "stage_progress" {
			gotStageProgress = true
		}
		if resp.Channel == 5 && resp.Type == "report" {
			gotReport = true
			raw, _ := json.Marshal(resp.Payload)
			var body struct {
				Report struct {
					Verdict string  `json:"verdict"`
					Score   float64 `json:"score"`
				} `json:"report"`
			}
			_ = json.Unmarshal(raw, &body)
			verdict = body.Report.Verdict
			score = body.Report.Score
		}
	}

	if verdict != "PASSED" || score != 100 {
		t.Fatalf("Expected PASSED/100 for ch02-l02 over WS after keystroke flood, got verdict=%q score=%v", verdict, score)
	}
}
