package gateway

import (
	"crypto/rand"
	"encoding/hex"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// MaxRequestBytes caps an HTTP body or a WebSocket message.
const MaxRequestBytes = 512 * 1024

// MaxInFlightPerConn caps concurrent grader requests on one WebSocket.
const MaxInFlightPerConn = 4

var defaultOrigins = []string{
	"https://beamforge-eight.vercel.app",
	"http://localhost:3000",
	"http://127.0.0.1:3000",
}

// AllowedOrigins reads BEAMFORGE_ALLOWED_ORIGINS (comma-separated) and falls
// back to the production site plus local development.
func AllowedOrigins() []string {
	raw := strings.TrimSpace(os.Getenv("BEAMFORGE_ALLOWED_ORIGINS"))
	if raw == "" {
		return defaultOrigins
	}
	var out []string
	for _, o := range strings.Split(raw, ",") {
		if o = strings.TrimRight(strings.TrimSpace(o), "/"); o != "" {
			out = append(out, o)
		}
	}
	return out
}

// OriginAllowed reports whether a browser Origin may call the orchestrator.
// Requests without an Origin header (health checks, curl, server-to-server)
// are not browser cross-site requests and are allowed; rate limits still apply.
func OriginAllowed(origin string) bool {
	if origin == "" {
		return true
	}
	origin = strings.TrimRight(origin, "/")
	for _, o := range AllowedOrigins() {
		if strings.EqualFold(o, origin) {
			return true
		}
	}
	return false
}

// NewSessionID returns an unguessable server-made workspace ID. Client-chosen
// IDs are never used, so two visitors can't share a workspace.
func NewSessionID(prefix string) string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return prefix + "-" + time.Now().Format("150405.000000000")
	}
	return prefix + "-" + hex.EncodeToString(b)
}

// ClientIP returns the caller's address. Behind Render's proxy the real client
// is the last X-Forwarded-For entry (entries before it can be client-supplied).
func ClientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if ip := strings.TrimSpace(parts[len(parts)-1]); ip != "" {
			return ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// RateLimiter is a per-key token bucket.
type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	capacity float64
	perSec   float64
}

type bucket struct {
	tokens float64
	last   time.Time
}

// NewRateLimiter allows bursts of capacity and refills perSec tokens a second.
func NewRateLimiter(capacity, perSec float64) *RateLimiter {
	rl := &RateLimiter{buckets: make(map[string]*bucket), capacity: capacity, perSec: perSec}
	go rl.sweep()
	return rl
}

func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := time.Now()
	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{tokens: rl.capacity, last: now}
		rl.buckets[key] = b
	}
	b.tokens += now.Sub(b.last).Seconds() * rl.perSec
	if b.tokens > rl.capacity {
		b.tokens = rl.capacity
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func (rl *RateLimiter) sweep() {
	for range time.Tick(5 * time.Minute) {
		rl.mu.Lock()
		cutoff := time.Now().Add(-10 * time.Minute)
		for k, b := range rl.buckets {
			if b.last.Before(cutoff) {
				delete(rl.buckets, k)
			}
		}
		rl.mu.Unlock()
	}
}
