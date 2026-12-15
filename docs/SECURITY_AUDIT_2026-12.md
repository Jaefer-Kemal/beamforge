# BeamForge Security & UI Audit — December 2026

**Scope:** `apps/web-ide` (Next.js API routes and auth), `services/orchestrator` (Go), `runtimes/erl-harness`, the live deployment at `beamforge-eight.vercel.app`, and docs/specs.
**Method:** Code review plus one read-only request against production (`GET /api/user-progress?mode=leaderboard`). No destructive requests were sent.
**Status:** Analysis and plan only. No application code was changed.

---

## 1. SQL Injection — NOT VULNERABLE

Every query in `apps/web-ide/src/app/api/user-progress/route.ts` uses `@neondatabase/serverless`'s `` sql`...` `` tagged template, which sends each `${value}` as a bound parameter (`$1`, `$2`, …). A repo-wide search found no `sql.unsafe`, no string-built `.query()` and no concatenated SQL. The Go orchestrator does not touch the database.

| Item | Severity | Note |
| :--- | :--- | :--- |
| `ensureTable()` runs ~12 DDL statements (`CREATE TABLE`, `ALTER`, `CREATE INDEX`) on **every** request | Medium (performance and least privilege) | Move them into a one-time migration (`scripts/neon_schema.sql`) and give the runtime DB role DML-only rights. |
| `err.message` is returned in JSON responses | Low | Leaks schema details. Log on the server and return a generic error code. |
| `beamforge_submissions.files` has no size limit | Low | Cap the request body (e.g. 256 KB) and the number of files. |

## 2. Findings (ordered by severity)

### F1 — Broken access control on `/api/user-progress` · CRITICAL · partly confirmed on production
The route never calls `auth.getSession()`, and there is no `middleware.ts`. It acts on whatever `userId`, `targetUserId` or `user.id` the client sends.
- **Confirmed on production:** `GET ?mode=leaderboard` returns every user's `id`, including real 36-character Neon Auth account IDs (`dbConnected: true`).
- **From the code:** with such an ID, anyone can:
  - `GET ?userId=<id>` — read the user's email, avatar, bio, all accepted solutions and all drafts.
  - `GET ?mode=submissions&userId=<id>` — read the full submission history with source code.
  - `POST {action:'reset_user_progress', userId}` — **delete** all of the user's submissions and drafts.
  - `POST {action:'update_profile', userId, …}` — overwrite the user's name, email, bio and avatar URL.
  - `POST {action:'save_draft', userId, …}` — overwrite the user's drafts.

### F2 — Client-authoritative grading · HIGH
`record_submission` trusts the client-supplied `status` and `xpReward`. Posting `{status:'passed', xpReward: 999999}` completes any lesson and tops the leaderboard. The orchestrator's `sha256:` "signature" (`erl_runner.go` ~L1188) is an unkeyed hash that anyone can recompute, and the API never checks it anyway.

### F3 — Guest migration crosses accounts · HIGH
`migrate_guest` runs `UPDATE beamforge_submissions SET user_id = $target WHERE user_id = 'guest'`, which moves **every** server-side guest submission to whoever signs in next. `targetUserId` also comes from the request body, so anyone can write into any account. Production already has a `guest` row on the leaderboard.

### F4 — Learner code runs with full OS privileges · CRITICAL
`erl_runner.go` launches `erl -eval …` as the orchestrator's user, with no seccomp, no separate user, no network isolation and no global BIF/module deny-list (`forbidden_remote_calls` applies per lesson only). Any learner can run `os:cmd("…")`, `open_port({spawn, …})`, `file:read_file/1`, `gen_tcp:connect/3` and so on: arbitrary command execution inside the Render container.

### F5 — Path traversal when writing files · HIGH
`writeFilesLocked` does `filepath.Join(session.WorkspaceDir, path)` on client-supplied map keys. A key like `../../../app/bin/orchestrator` writes outside the sandbox directory and could replace the server binary or the harness `.beam` files.

### F6 — Orchestrator edge hardening · MEDIUM
- `Access-Control-Allow-Origin: *`, and the WebSocket `CheckOrigin` returns `true` for every origin.
- No `http.MaxBytesReader` and no `conn.SetReadLimit`.
- No authentication or per-IP rate limiting. The concurrency semaphore only queues requests, so cheap floods can starve real users.

### F7 — Insecure auth fallback · MEDIUM
`lib/auth/server.ts` falls back to a hard-coded `NEON_AUTH_COOKIE_SECRET` when the env var is missing. In production it should refuse to start instead.

### F8 — Documentation overstated security · LOW (fixed in this pass)
README / Spec 08 claimed "Rate Limiting & Auth", "Isolated Process Sandbox" and "Absolute Security". These are now corrected.

## 3. Remediation Plan

| # | Fix | Files | Closes |
| :--- | :--- | :--- | :--- |
| 1 | Add a `requireUser(req)` helper that returns the session user from `auth.getSession()`; derive the user ID **only** from the session; return 401 otherwise. Keep leaderboard reads public but stop returning raw IDs (return display name, XP and a rank or opaque handle). | `lib/auth/server.ts`, `app/api/user-progress/route.ts` | F1 |
| 2 | Hide the preset demo users (`user_alpha/beta/master`) behind `NODE_ENV !== 'production'`. | `types/user.ts`, `route.ts`, `BootDevTopBar.tsx` | F1 |
| 3 | Make the orchestrator issue an HMAC-SHA256 verdict token (`userId`, `exerciseId`, `status`, `score`, `exp`) with a shared secret; `record_submission` stores `passed` only with a valid token; compute XP on the server from lesson metadata. | `erl_runner.go`, `route.ts` | F2 |
| 4 | Keep guest progress in the browser only and migrate it into the session user's account; delete the `WHERE user_id = 'guest'` update; cap how many items and how many bytes a migration may contain. | `route.ts`, `lib/auth/guestMigration.ts` | F3 |
| 5 | Sandbox execution: run `erl` as an unprivileged UID with no network (`unshare -n` or nsjail/bubblewrap), a read-only root, a tmpfs workspace, `ulimit`/cgroup memory, CPU and PID limits; also add a global AST deny-list (`os`, `open_port`, `file`, `erlang:halt`, `code`, `net_kernel`, plus `gen_tcp`/`gen_udp` outside CH10–12). | `Dockerfile`, `erl_runner.go`, `bf_ast_verifier.erl` | F4 |
| 6 | Validate file keys: reject absolute paths, `..`, NUL bytes and anything that doesn't match `^(src/|include/)?[a-z][a-z0-9_]*\.(erl|hrl)$`; confirm the cleaned path stays under `WorkspaceDir`. | `erl_runner.go` | F5 |
| 7 | Allow-list CORS and WebSocket origins via env; add `MaxBytesReader` (256 KB), `SetReadLimit`, and per-IP token-bucket rate limiting. | `cmd/server/main.go`, `internal/gateway/ws_mux.go` | F6 |
| 8 | Fail closed when `NEON_AUTH_COOKIE_SECRET` is missing in production; move the DDL into migrations; return generic error bodies. | `lib/auth/server.ts`, `route.ts` | F7, §1 |

## 4. UI Breakage Observed on Production

| Width | Issue | Location |
| :--- | :--- | :--- |
| ~800px | Nav labels wrap onto two lines ("Why BEAM?", "5 Worlds", "XMPP Capstone", "Sign In", "Resume (ch01-l08)") | `LandingNavbar.tsx` |
| ~800px | Progress widget text overlaps ("CH0 of 8" / "1 Completed"); chapter and lesson selectors truncated to "CH1:" / "L1:" | `BootDevTopBar.tsx` |
| ~800px | Bottom drawer tabs wrap; "⌘↵ Submit" hint clipped at the right edge | `LessonSplitView.tsx` |
| ~800px | Five-column worlds grid cuts descriptions off at two lines | `LandingWorldsSection.tsx` |
| 375px | Hero "Tail-Recursive (Passes)" toggle wraps to three lines | `InteractiveHeroPreview.tsx` |
| 375px | A comparison `<table>` overflows the viewport; it is hidden only by `overflow-x: hidden` on `html`/`body` | `LandingArchitectureComparison.tsx`, `globals.css` |
| all | Copy mismatch: the landing page says "99.9% Uptime" while lesson 1 teaches nine nines (99.9999999%) | `LandingMetricsStrip.tsx` |

## 4. Status (updated after phase 2)

| Finding | Status | Notes |
| :--- | :--- | :--- |
| F1, F3, F7 | Fixed | Session-only identity, guest migration into the signed-in account, ephemeral cookie secret. |
| F2 | Fixed | Signed verdict tokens; the web app requires one to record a pass. Deploy note below. |
| F5 | Fixed | Path allow-list plus a confinement check. |
| F6 | Fixed | Origin allow-list, 512 KB request cap, 4 in-flight requests per connection, per-IP rate limits. `/api/v1/eval` removed. |
| F4 | Partly fixed | Unprivileged user, minimal environment, output and heap caps, process-group kill. Network isolation and the global AST deny-list are open (tracker 285.4c). |

**Deploy order.** Set the same `BEAMFORGE_VERDICT_KEY` (at least 32 random characters) on Render and on Vercel *before* shipping the web change. Without it, production refuses to record passes (fail closed). The Render image must run as root with `BEAMFORGE_SANDBOX_UID/GID` set (the Dockerfile does this); without them the orchestrator does not sign verdicts. If the site gets a new domain, add it to `BEAMFORGE_ALLOWED_ORIGINS`.
