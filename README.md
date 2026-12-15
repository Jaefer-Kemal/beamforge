<div align="center">

<img src="apps/web-ide/src/app/icon.svg" width="96" height="96" alt="BeamForge Logo" />

# BeamForge

### Interactive In-Browser Training Platform for Erlang/OTP & BEAM Ecosystem Languages

[![Version](https://img.shields.io/badge/version-0.9.0--beta-A90533.svg?style=flat-square)](https://github.com/Jaefer-Kemal/beamforge)
[![Erlang/OTP](https://img.shields.io/badge/Erlang%2FOTP-26%2B-A90533.svg?style=flat-square)](https://www.erlang.org/)
[![Go](https://img.shields.io/badge/Go%20Orchestrator-1.22+-00ADD8.svg?style=flat-square)](https://golang.org/)
[![Next.js](https://img.shields.io/badge/Next.js-14.2%20(App%20Router)-000000.svg?style=flat-square)](https://nextjs.org/)
[![TypeScript](https://img.shields.io/badge/TypeScript-5.5%20Strict-3178C6.svg?style=flat-square)](https://www.typescriptlang.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-10B981.svg?style=flat-square)](LICENSE)
[![Specs](https://img.shields.io/badge/Architecture-Specs%2001--08-8B5CF6.svg?style=flat-square)](docs/specs/)

[**Explore Curriculum**](#curriculum-master-blueprint-5-worlds--12-chapters) &nbsp;|&nbsp;
[**Architecture Deep-Dive**](#system-architecture--dual-engine-topology) &nbsp;|&nbsp;
[**Authentication & Cloud**](#authentication--cloud-persistence-neon-auth--lakebase-postgres) &nbsp;|&nbsp;
[**Quickstart Guide**](#quickstart--local-development) &nbsp;|&nbsp;
[**Roadmap & Coming Soon**](#roadmap--future-platform-expansion) &nbsp;|&nbsp;
[**Security**](#security-model--known-gaps) &nbsp;|&nbsp;
[**Specifications Suite**](#formal-engineering-specifications)

</div>

---

## Purpose & Mission

For developers trained in imperative, object-oriented languages (Python, JavaScript, Java, C++, Go), learning **Erlang and the BEAM ecosystem** is one of the steepest and most disorienting paradigm shifts in computer science:

1. **A Radical Term & Syntax Model:** Prolog-rooted syntax, immutable data terms, single-assignment variables (`X = 1`, where reassignment is impossible), and pervasive pattern matching on tuples, maps, and raw bitstrings.
2. **Iteration Without Loops:** No `for`, `while`, or `until` constructs exist; all iteration demands pure recursive thinking, accumulator patterns, and strict Tail-Call Optimization (TCO).
3. **Share-Nothing Actor Concurrency:** Eliminating shared mutable memory, threads, and mutexes entirely. Processes are lightweight isolated actors with private heaps communicating purely via asynchronous message mailboxes (`Pid ! Message`).
4. **The OTP Mindset ("Let It Crash"):** Replacing defensive `try/catch` boilerplate with supervision trees, restart strategies (`one_for_one`, `rest_for_one`), and generic standard behaviours (`gen_server`, `gen_statem`, `gen_event`).

### The Problem: The BEAM "Learning Desert"
For decades, mastering Erlang and BEAM languages has been notoriously difficult. Beginners encounter either 20-year-old academic papers, terse man pages, or trivial syntax cheat sheets that abandon learners long before they understand real OTP architecture, binary wire framing, or fault tolerance. There has never been an interactive, deliberate-practice learning environment built specifically for the BEAM.

### The Mission: Hands-On BEAM Mastery
**BeamForge** exists to make the **BEAM ecosystem accessible, hands-on, and rigorous**. Rather than passively reading docs, learners write real code in the browser, verified instantaneously by native AST analyzers, bytecode disassemblers, and live OTP supervisor test harnesses.

Starting with a complete 12-chapter Erlang/OTP core and expanding to **Elixir, Gleam, and other BEAM languages**, BeamForge empowers software engineers to internalize the mental models required to build systems capable of the legendary 99.9999999% ("nine nines") uptime for which the BEAM is world-renowned.

---

## Key Capabilities & Core Innovations

### 1. Interactive Deliberate Practice Workspace
- **Boot.dev-Style Dual-Pane Layout:** Clean, uncrowded 50/50 horizontal split between concept lessons with official OTP signature cards (left) and the code editor with live test verification drawers (right).
- **Daylight & Midnight Theme Support:** Flat, high-contrast light and dark themes with one accent color (Erlang red), tuned for long coding sessions on desktop and phones.
- **Progress That Reads Plainly:** The syllabus is a table of contents: five parts, twelve chapters, a Continue button, and "N of 93 complete". Chapters 1 to 4 are free; the rest need a free account.
- **Zero Trivia Quizzes:** Every lesson demands functional implementation. No multiple-choice trivia masquerading as learning.

### 2. Dual-Engine Execution Pipeline: Run vs Submit
- **Run (Low-Friction Experimentation):** Instant compilation and execution against visible test cases with standard output capture (`io:format/1,2`).
- **Submit (Comprehensive Mastery Verification):** Executes multi-stage evaluation including export audits, AST rule checks, bytecode inspection, visible tests, and hidden edge-case suites. A passing result comes back as a signed verdict; the server only records a pass it can verify (see [Security Model](#security-model--known-gaps)).

### 3. AST Inspection & Tail-Recursion Bytecode Grader
- **Syntactic Rule Enforcement (`bf_ast_verifier.erl`):** Uses Erlang's native `epp:parse_file/2` parser to detect forbidden remote calls (e.g. banning `lists:sum/1` when manual recursion is taught) and verify required language constructs (guards, binary syntax, pattern matches).
- **Opcode Disassembly (`beam_disasm`):** Disassembles compiled `.beam` files to verify that recursive self-calls use tail-call opcodes (`call_only` / `call_last`) rather than body-recursive stack allocations (`call` + `return`), guaranteeing true $O(1)$ stack frame discipline.

### 4. Unified Test Suite & Visual Erlang Term Diffing
- **Token Monospace Diffs (`<ErlangTermDiffCard />`):** Side-by-side and inline token diffs highlighting exact atom, tuple, list, or binary mismatches when a test fails.
- **Interactive Test Cards:** Displays execution duration in milliseconds, status badges, and expected outputs. Results are grouped under Tests, Console and Checks tabs.

### 5. Developer Experience, Autocomplete & Real-Time Linter
- **300ms Debounced BEAM Micro-Linter (`bf_linter.erl`):** Erlang scanning and parsing engine that analyzes active code as you type, rendering Monaco red squiggly underlines and hover diagnostics before submission.
- **Self-Hosted Editor:** Monaco is served from the app's own origin (`/monaco`), not a CDN, so the editor works offline and behind strict firewalls.
- **Tab-Expandable Snippets & OTP IntelliSense:** Native Monaco completions for `case`, `try...catch`, `receive...after`, `-module`, `-export`, and OTP standard library signatures (`lists:`, `maps:`, `erlang:`, `gen_server:`, `ets:`).
- **Terminal-Authentic Error Navigation:** Clickable `➔ Jump to File:Line:Col` links on compilation error cards that focus and position the Monaco cursor instantly.

### 6. Milestone Capstone Studio (Chapter 12)
- Dedicated multi-file IDE environment for crafting a complete 5-node production XMPP chat server (`xmpp_sup`, `xmpp_stream_parser`, `xmpp_session_registry`, `xmpp_c2s_statem`, and `xmpp_router`).
- Features a live BEAM supervision tree visualizer, milestone stepper, and XMPP stanza packet inspector.

---

## Curriculum Master Blueprint: 5 Worlds & 12 Chapters

BeamForge encompasses **87 hands-on lessons plus a 6-milestone capstone** structured across 5 thematic engineering worlds:

| World | Thematic Focus | Chapters | Key Projects & Engineering Concepts | Lessons |
| :---: | :--- | :---: | :--- | :---: |
| **World 1** | **The Functional Core & Term Anatomy** | CH 1 – 4 | Functional foundations, pattern matching, guard sequences, accumulator loops, tail-call optimization, `inventory.erl` order processor, higher-order functions (`map`/`fold`/`filter`), binary bitstrings, and network packet headers. | 31 Lessons |
| **World 2** | **The Actor Model & "Let It Crash"** | CH 5 – 6 | BEAM process primitives (`spawn`, `!`, `receive`), actor loops, selective receive mailboxes, bank ledgers with race condition testing, links vs monitors, exit traps, and resilient queue workers. | 18 Lessons |
| **World 3** | **Production OTP Architecture** | CH 7 – 9 | `gen_server` call/cast patterns, non-blocking init with `{continue, Term}`, `gen_statem` protocol state machines (circuit breakers), `gen_event`, OTP supervision restart strategies (`one_for_one`, `one_for_all`, `rest_for_one`), child specs, off-heap ETS tables, and ETS heir failover handshakes. | 23 Lessons |
| **World 4** | **Raw TCP & Protocol Engineering** | CH 10 – 11 | Raw `gen_tcp` sockets, `{active, once}` backpressure flow control, multi-worker acceptor pools, mini-TCP KV server, RFC 7622 JID parsers with sub-binary unpinning (`binary:copy/1`), RFC 6120 XML packet framing, and RFC 6121 priority presence routing. | 15 Lessons |
| **World 5** | **The Distributed XMPP Capstone Engine** | CH 12 | **5-Module Production Capstone Studio:** Root supervision hierarchy (`rest_for_one`), high-concurrency ETS session registry with process monitors, 4-state C2S connection FSM (`gen_statem`), and stanza routing engine with offline spools. | 6 Milestones |

---

## System Architecture & Dual-Engine Topology

```
┌────────────────────────────────────────────────────────────────────────┐
│                        Next.js 14 Web IDE                              │
│          (Monaco Editor / Term Diffs Drawer / Verification UI)        │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │ HTTP / WebSocket (Port 8080)
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│                     Go Orchestrator (Control Plane)                    │
│   • Concurrency Semaphore (Worker Pool)   • Per-Session Workspaces     │
│   • Workspaces & Session Directories      • OS Subprocess Supervision  │
│   • Diagnostics & ANSI Normalization      • AST Rule Aggregation       │
└───────────────────────────────────┬────────────────────────────────────┘
                                    │ fork() / execve()
                                    ▼
┌────────────────────────────────────────────────────────────────────────┐
│                      BEAM Runtime (Execution Plane)                    │
│   • erlc (Bytecode Compilation)           • epp AST Rule Verifier      │
│   • beam_disasm Tail-Recursion Checker    • Timeout-Bounded OS Process │
│   • Ephemeral Execution via init:stop()   • Per-Process Garbage Coll.  │
└────────────────────────────────────────────────────────────────────────┘
```

### Why BEAM + Go?
- **Go Orchestrator:** Provides high-throughput, low-memory HTTP/WebSocket concurrency with a small memory footprint, managing per-session student workspaces and bounding concurrency so small cloud containers are not exhausted. Learner code runs as an unprivileged OS user with a minimal environment, resource caps and path confinement — see [Security Model & Known Gaps](#security-model--known-gaps).
- **BEAM VM Execution:** Provides preemptive reduction-based scheduling (4,000 reductions per time slice), per-process isolated garbage collection ($O(1)$ teardown), and comprehensive fault tolerance.
- For a deep systems comparison analyzing BEAM vs. JVM (Java), CLR (.NET), Python, and native binaries under cloud workloads, consult [docs/specs/08_BEAM_EXECUTION_AND_CLOUD_DEPLOYMENT_ARCHITECTURE.md](docs/specs/08_BEAM_EXECUTION_AND_CLOUD_DEPLOYMENT_ARCHITECTURE.md).

---

## Roadmap & Future Platform Expansion

The following platform capabilities, multi-language tracks, and pedagogical systems are planned for upcoming releases:

| Horizon | Capability / Feature | Target Language / Area | Architectural Design & Scope |
| :---: | :--- | :--- | :--- |
| **Shipped** | **XP, Levels, Streaks & Badges** | Platform Progression | XP per lesson (reading a solution completes a lesson for 0 XP), levels, daily streaks, 14 achievements, a leaderboard, and chapter gating (chapters 1 to 4 free, a free account from chapter 5).
| **Coming Soon** | **Multi-BEAM Language Track: Elixir** | Elixir / Phoenix | First-class Elixir track utilizing `elixirc`. Exercises covering Elixir syntax, pattern matching, pipeline operator (`\|>`), `GenServer`, `Supervisor`, `Task`, `Agent`, `Registry`, and Phoenix Channel wire protocols. |
| **Coming Soon** | **Multi-BEAM Language Track: Gleam** | Gleam (Type-Safe BEAM) | Hands-on Gleam track exploring statically typed functional programming on the BEAM VM, algebraic data types, type-safe actor loops, and zero-overhead BEAM interoperability. |
| **Planned** | **Multi-BEAM Language Track: LFE** | LFE (Lisp Flavoured Erlang) | Exploration of homoiconic S-expressions, meta-programming macros, and distributed systems architecture on the BEAM. |
| **Planned** | **Extensible Polyglot Runner Interface** | Backend Orchestrator | Abstracting the Go `Runner` into a pluggable `LanguageRunner` interface (`ErlangRunner`, `ElixirRunner`, `GleamRunner`) sharing the same bounded semaphore pool, `tmpfs` disk caching, and execution pipelines. |
| **Planned** | **7 Production Incident Triage Labs** | Reliability Engineering | Realistic "Fix-the-Production-Outage" scenarios with live incident banners: Slowloris TCP floods, selective receive mailbox OOM cascades, and supervision restart blizzard recovery. |
| **Planned** | **Live Distributed Node Clustering** | Distributed Systems | Interactive multi-node simulation in the browser: connecting virtual BEAM nodes (`net_adm:ping/1`), global process registries (`global`), and decentralized process groups (`pg`). |
| **Planned** | **BEAM Footprint Runtime Scorecard** | Telemetry & Profiling | Sub-millisecond telemetry cards capturing exact peak stack words, heap size, reduction counts, and sub-binary memory leaks per submission. |

---

## Authentication & Cloud Persistence (Neon Auth & Lakebase Postgres)

BeamForge features a hybrid serverless identity and persistence architecture powered by **Neon Auth** (Managed Better Auth engine) and **Neon Lakebase Postgres**:

### 1. Zero-Friction Guest Mode & Anti-Spoiler Preserved Suspense
- **Instant Onboarding:** New learners start coding and solving challenges immediately without registration barriers or credit cards.
- **Preserved Suspense & Progressive Discovery:** Foundational chapters (World 1: Chapters 1 through 4) are 100% free and open. Rather than spoiling gating mechanics upfront with discount banners or locks, learners experience the curriculum naturally. Chapter 5 and later need a free account, which also saves progress to the cloud. The syllabus shows this once, at the chapter 4/5 boundary.
- **Plain Locks:** A locked chapter says why once ("Finish chapter N first" or "Needs a free account"); its lessons do not repeat the message.

### 2. Transparent Guest-to-Cloud Auto-Migration
- When a guest signs in or creates an account (via in-modal Email/Password or full-page Google OAuth redirect), BeamForge automatically scans browser `localStorage` for:
  - Completed lesson IDs and earned XP
  - Active in-progress code drafts across all chapters
  - Accepted solution files
  - Streak counters and role levels
- All guest artifacts are seamlessly transferred into Neon Lakebase Postgres tables (`beamforge_users`, `beamforge_submissions`, `beamforge_drafts`) and re-keyed without losing a single line of written code.

### 3. Dual-Mode Topology: Cloud vs. Local/Offline
BeamForge dynamically switches between two operation modes based on environment configuration:
- **Cloud Mode (Production & Authenticated Dev):** Connected to Neon Auth and Neon PostgreSQL. Sessions are cryptographically signed with cookies, and user submissions, drafts, and profile statistics persist across devices and browsers.
- **Local / Offline Mode (Zero Configuration Fallback):** If `NEON_AUTH_BASE_URL` is omitted or the local environment is offline, BeamForge operates with complete offline functionality using browser `localStorage`. Demo profiles (`user_alpha`, `user_beta`, `user_master`) are available outside production, or when `BEAMFORGE_ENABLE_DEMO_USERS=1`.

### 4. Environment Variables Configuration

Copy `apps/web-ide/.env.example` to `apps/web-ide/.env.local` and fill in the values:

```env
# Neon Auth (managed Better Auth) and Neon Postgres
NEON_AUTH_BASE_URL=https://<your-endpoint>.neonauth.<region>.aws.neon.tech/<database>/auth
NEXT_PUBLIC_NEON_AUTH_BASE_URL=https://<your-endpoint>.neonauth.<region>.aws.neon.tech/<database>/auth
NEON_AUTH_COOKIE_SECRET=<random-32-character-secret>
DATABASE_URL=postgres://<user>:<password>@<ep-endpoint>.<region>.aws.neon.tech/<database>?sslmode=require

# Go orchestrator, as seen from the browser
NEXT_PUBLIC_ORCHESTRATOR_URL=http://localhost:8080

# Shared secret that signs and verifies "passed" results (at least 32 random characters).
# Must be identical on the web app and the orchestrator. Optional in local development,
# required in production (without it, passes are not recorded).
BEAMFORGE_VERDICT_KEY=
```

Orchestrator-only settings (all optional): `BEAMFORGE_ALLOWED_ORIGINS` (comma-separated browser origins, defaults to the production site plus localhost), `MAX_CONCURRENT_WORKERS`, and `BEAMFORGE_SANDBOX_UID` / `BEAMFORGE_SANDBOX_GID` (the unprivileged user learner code runs as; set in the Docker image).

---

## Quickstart & Local Development

### Prerequisites
- **Erlang/OTP:** 26 or newer, including `eunit` (`erl` and `erlc` must be on your system `PATH`).
- **Go:** 1.22 or higher.
- **Node.js:** 18.18 or newer (20.x recommended) with `npm`.

### 1. Clone the Repository
```bash
git clone https://github.com/Jaefer-Kemal/beamforge.git
cd beamforge
```

### 2. Precompile the Erlang Grader Harness
```bash
cd runtimes/erl-harness
erlc -o ebin apps/bf_grader/src/*.erl
cd ../..
```

### 3. Start the Go Orchestrator (Backend API)
```bash
cd services/orchestrator
go run ./cmd/server
# Orchestrator will listen on http://localhost:8080
```

### 4. Start the Next.js Web IDE (Frontend)
In a separate terminal window:
```bash
cd apps/web-ide
npm install
npm run dev
# Web IDE will be live at http://localhost:3000
# `npm run dev` and `npm run build` first copy the Monaco editor into public/monaco (git-ignored).
```

Open `http://localhost:3000` in your browser. Click any chapter or lesson to begin writing and executing Erlang code immediately.

---

## Production Cloud Deployment (Render / Docker)

The reference deployment is the web app on **Vercel** and the orchestrator on **Render** (Docker). Any container host works for the orchestrator.

- **Web app (Vercel):** project root `apps/web-ide`. Set the variables from the section above, plus the same `BEAMFORGE_VERDICT_KEY` as the orchestrator.
- **Orchestrator (Render, `render.yaml` + `Dockerfile`):** a multi-stage Go build on Alpine. The image runs as root only to drop privileges: learner code runs as the unprivileged `bfrunner` user (uid/gid 10001) with a minimal environment. Set `BEAMFORGE_VERDICT_KEY` (same value as the web app) in the service environment; add any new web domain to `BEAMFORGE_ALLOWED_ORIGINS`.
- **Concurrency limiting:** the orchestrator is a bounded worker pool (`MAX_CONCURRENT_WORKERS`), which keeps small (512 MB) instances from running out of memory.
- **Deploy order:** set `BEAMFORGE_VERDICT_KEY` on both services before shipping a version that signs verdicts, otherwise production refuses to record passes.
- More detail: [docs/specs/08_BEAM_EXECUTION_AND_CLOUD_DEPLOYMENT_ARCHITECTURE.md](docs/specs/08_BEAM_EXECUTION_AND_CLOUD_DEPLOYMENT_ARCHITECTURE.md#7-render-deployment-specification).

---

## Security Model & Known Gaps

A December 2026 audit ([docs/SECURITY_AUDIT_2026-12.md](docs/SECURITY_AUDIT_2026-12.md)) found no SQL injection (every query uses Neon's parameterized `sql` tagged template) and several access-control and execution problems. Most are now fixed:

- **Identity:** `/api/user-progress` takes the user from the signed-in session only, and guest progress migrates into the signed-in account.
- **Grading:** the orchestrator signs a passed result (HMAC-SHA256, 2-hour lifetime, bound to the exercise and the submitted files). The web app records a pass only with a valid token and computes XP on the server.
- **Execution:** learner code runs as an unprivileged user with a minimal environment, output and heap caps, and process-group kill on timeout. File paths are allow-listed and confined to the session directory.
- **Orchestrator edge:** an origin allow-list, a 512 KB request cap, in-flight limits per connection, and per-IP rate limits.

**Still open** (tracker item 285.4c): network isolation for learner code and a global AST deny-list for dangerous calls (`os:cmd/1`, `open_port/2` and similar). Until then, do not run the orchestrator on a host that holds secrets or can reach internal services.

---

## Formal Engineering Specifications

BeamForge was designed and verified using a comprehensive RFC-style specification suite:

| Specification Document | Focus Area & Systems Scope |
| :--- | :--- |
| [**Spec 01: Architecture & AST Grader**](docs/specs/01_ARCHITECTURE_AND_AST_GRADER.md) | Dual `Run` vs `Submit` engine, AST verifier (`epp`), and `beam_disasm` TCO rules. |
| [**Spec 02: Visual Design System**](docs/specs/02_UI_BOOTDEV_GLASS_SPEC.md) | Workspace layout, visual design principles, and high-contrast ergonomics. |
| [**Spec 03: Curriculum Master Blueprint**](docs/specs/03_CURRICULUM_MASTER_BLUEPRINT.md) | Comprehensive 12-chapter curriculum master specification. |
| [**Spec 04: Pedagogy & Lesson Template**](docs/specs/04_PEDAGOGY_AND_LESSON_TEMPLATE.md) | Boot.dev pedagogical rules, cognitive load design, and test assertions. |
| [**Spec 05: Execution & Audit Tracker**](docs/specs/05_EXECUTION_TRACKER.md) | Verification phases, test matrices, and cross-check audit history. |
| [**Spec 06: Developer Experience & Linter**](docs/specs/06_DEV_EXPERIENCE_LINTER_AND_AUTOCOMPLETE_SPEC.md) | Native BEAM micro-linter (`bf_linter.erl`), Monaco autocomplete, and snippets. |
| [**Spec 07: Visual Pedagogy & Triage**](docs/specs/07_VISUAL_PEDAGOGY_AND_INCIDENT_TRIAGE.md) | Step-driven SVG visualizers, term diffing, and incident triage labs. |
| [**Spec 08: BEAM Execution & Cloud Blueprint**](docs/specs/08_BEAM_EXECUTION_AND_CLOUD_DEPLOYMENT_ARCHITECTURE.md) | Runtime comparative analysis (BEAM vs JVM/CLR/Python) and Render deployment guide. |

---

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright &copy; 2026 Jaefer Mohammed Kemal.
