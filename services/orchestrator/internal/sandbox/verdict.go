package sandbox

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"sort"
	"time"
)

// VerdictTTL is how long a signed verdict stays valid for recording.
const VerdictTTL = 2 * time.Hour

type verdictClaims struct {
	V   int    `json:"v"`
	Ex  string `json:"ex"`
	St  string `json:"st"`
	Sc  int    `json:"sc"`
	Fh  string `json:"fh"`
	Iat int64  `json:"iat"`
	Exp int64  `json:"exp"`
}

// FilesHash is a stable SHA-256 over the submitted files: for each path in
// sorted order, path NUL content NUL. The web app computes the same value.
func FilesHash(files map[string]string) string {
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	h := sha256.New()
	for _, p := range paths {
		h.Write([]byte(p))
		h.Write([]byte{0})
		h.Write([]byte(files[p]))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// SignVerdict returns a token the web app accepts as proof that the grader
// passed these exact files for this exercise. It returns "" when no signing
// key is configured (BEAMFORGE_VERDICT_KEY), or when the verdict is not a pass.
func SignVerdict(exerciseID, verdict string, score int, files map[string]string) string {
	key := os.Getenv("BEAMFORGE_VERDICT_KEY")
	// Never sign unless learner code is isolated from this process: otherwise
	// code running as the same user could read the key from /proc.
	if len(key) < 32 || verdict != "PASSED" || score != 100 || !platformIsolated() {
		return ""
	}
	now := time.Now()
	claims := verdictClaims{
		V: 1, Ex: exerciseID, St: "passed", Sc: score,
		Fh: FilesHash(files), Iat: now.Unix(), Exp: now.Add(VerdictTTL).Unix(),
	}
	body, err := json.Marshal(claims)
	if err != nil {
		return ""
	}
	payload := base64.RawURLEncoding.EncodeToString(body)
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(payload))
	return payload + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
