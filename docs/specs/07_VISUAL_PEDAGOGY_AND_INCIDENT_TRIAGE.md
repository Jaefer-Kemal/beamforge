# Specification 07: Interactive Step-Diagrams (Replacing ASCII Art), Mental Model Checks, Term Diffs, BEAM Scorecards & Production Incident Triage Labs

## 0. Strict Non-Destructive & Anti-Clutter Guardrails
1. **No Ugly ASCII Art Boxes:** Remove raw `+----+` or `/ \` ASCII architecture blocks from `ch01.ts`–`ch12.ts` markdown strings and replace them with `<BeamConceptVisualizer/>` scenes.
2. **Deterministic Left-Pane Vertical Slot Order (Zero Layout Conflict):**
   Inside `LessonSplitView.tsx` and `CapstoneStudioView.tsx`, the Left Pane scroll container MUST render elements in this exact vertical flow without adding extra columns or floating popups:
   - **Slot 1 (Top, only on `'incident_triage'` lessons):** `<IncidentAlertBanner alert="{lesson.incidentAlert}"/>`
   - **Slot 2 (Concept Guide):** Markdown lesson description (`conceptMarkdown`).
   - **Slot 3 (Interactive Step-Diagram, collapsible):** `<BeamConceptVisualizer scene="{lesson.visualScene}"/>` (`max-h-[260px]`, static by default, user-stepped via `◀ Prev` / `Next ▶`).
   - **Slot 4 (Official OTP Doc Cards):** `<OtpDocSignatureCard/>` list.
   - **Slot 5 (Pre-Coding Concept Check, collapsible):** `<MentalModelCheckCard check="{lesson.mentalModelCheck}"/>`.
   - **Slot 6 (Bottom):** Assignment Rules & Verification Constraints box.
3. **Backward-Compatible Optional Fields:** All new fields on `CurriculumLevel` (`visualScene?`, `mentalModelCheck?`, `incidentAlert?`) and verification responses (`beam_footprint?`) MUST be optional (`?`) so existing code never breaks.
4. **Icons Instead of Emojis:** All UI components, badges, banners, and buttons MUST use structured Lucide SVG icons (e.g., `AlertTriangle`, `Brain`, `Zap`, `GitDiff`, `Activity`, `CheckCircle2`) and never raw OS emojis (no `🚨`, `🧠`, `⚡`).

---

## 1. `<BeamConceptVisualizer/>` — The 7 Interactive Step-Driven Scenes

Located at `apps/web-ide/src/components/pedagogy/BeamConceptVisualizer.tsx`.
- **Controls Header:** Scene Icon + Title, Step Pill (`Step {n} of 4`), `[ ◀ Prev ]`, `[ Next ▶ ]`, `[ ↺ Reset ]`, and a `[ Hide / Show ]` collapse toggle so the user can collapse the diagram while coding if desired.
- **Zero Auto-Looping Motion:** Diagrams only transition when the user clicks a step button.
- **Theme Aware:** Uses crisp slate/white glass tokens in Light Mode and glowing translucent slate/emerald/violet tokens in Dark Mode.

### The 15 Mandatory Scenes (`VisualSceneId`):
1. `'xmpp_5_module_capstone_arch'` (**Chapter 12 Capstone & XMPP Overview — Replaces the ASCII Diagram!**):
   - Renders a sleek, interactive 5-node SVG/Glass architecture diagram of the BeamForge XMPP Server:
     - Top Supervisor Node: `xmpp_sup` (`rest_for_one` Violet badge)
     - Middle Core Nodes: `xmpp_session_registry` (Amber ETS Table badge) $\leftrightarrow$ `xmpp_router` (Emerald Dispatcher badge)
     - Connection & Framing Pipeline: `TCP Socket` $\rightarrow$ `xmpp_stream_parser` (Binary Framer) $\rightarrow$ `xmpp_c2s_statem` (4-State FSM)
   - **4 Interactive Steps:**
     - **Step 1 (Supervision Boot - M1):** Highlights `xmpp_sup` booting `xmpp_session_registry` then `xmpp_router` under `rest_for_one`.
     - **Step 2 (Stream Framing & C2S Handshake - M2 & M4):** Highlights raw TCP bytes entering `xmpp_stream_parser:feed_chunk/2` and driving `xmpp_c2s_statem` from `wait_for_stream` $\rightarrow$ `wait_for_sasl` $\rightarrow$ `authenticated`.
     - **Step 3 (Resource Bind & ETS Registration - M3):** Highlights `xmpp_c2s_statem` binding `alice@localhost/obsidian`, registering its PID in `xmpp_session_registry` ETS table, and attaching `erlang:monitor/2`.
     - **Step 4 (Stanza Routing & Offline Fallback - M5):** Highlights `xmpp_router:route_stanza/3` looking up target PIDs in ETS and delivering `{deliver_stanza, XmlBin}` to online peers or storing in the offline queue.
2. `'tco_vs_body_stack'` (**Chapter 2 Tail Recursion & `inventory.erl`**):
   - 4-step side-by-side comparison of **Body Recursion (`Price + calc(Rest)`)** accumulating 4 stack frames (`Frame 1..4`) vs **Tail Recursion (`calc(Rest, Acc + Price)`)** reusing `Frame 1` in-place via the BEAM `call_last` opcode ($O(1)$ memory).
3. `'sub_binary_procbin_refc'` (**Chapter 4 Bit Syntax & Sub-Binary Leaks**):
   - 4-step diagram showing a 64 KB off-heap `ProcBin` (`refc = 1`), how pattern matching `<<Header:16/binary, _/binary>>` creates a 16-byte `SubBinary` pointer that pins the entire 64 KB buffer in RAM, and how `binary:copy/1` copies the 16 bytes to the process heap so the 64 KB `ProcBin` drops to `refc = 0 (GC Freed)`.
4. `'mailbox_selective_receive'` (**Chapter 5 Actor Mailbox & Save Queue**):
   - 4-step diagram showing a BEAM process mailbox `[ {log, 1}, {metric, 2}, {urgent, 99} ]`, the internal **Save Queue**, and the scan pointer moving unmatched messages into the Save Queue, extracting `{urgent, 99}`, and splicing the Save Queue back to the front.
5. `'links_monitors_signals'` (**Chapter 6 Links, `trap_exit`, Monitors & `my_gen_server`**):
   - 4-step interactive comparison between Caller `<0.105.0>` and Worker `<0.210.0>`: (1) Bidirectional `link` cascading crash, (2) `process_flag(trap_exit, true)` converting crash into `{'EXIT', <0.210.0>, badarith}`, (3) unidirectional `erlang:monitor/2` emitting `{'DOWN', #Ref, process, <0.210.0>, badarith}`, and (4) untrappable `exit(Pid, kill)`.
6. `'supervision_rest_for_one_ets_heir'` (**Chapters 8 & 9 Supervision Strategies & ETS Heir Handover**):
   - 4-step pipeline `[1. table_heir] -> [2. pricing_cache (owns ETS)] -> [3. order_gateway]` showing `pricing_cache` crashing, ETS ownership jumping to `table_heir` via `'ETS-TRANSFER'`, `rest_for_one` restarting workers 2 & 3 while keeping worker 1 alive, and `table_heir` giving the ETS table back via `ets:give_away/3`.
7. `'tcp_xmpp_stream_framing'` (**Chapter 11 XMPP Wire & Framing Overview**):
   - 4-step sliding byte-stream diagram showing 3 fragmented TCP packets (`"<stream:str"`, `"eam to='localhost'><message>Hi</mes"`, `"sage><ping id='p1'/>"`) arriving under `{active, once}`, wrapping cleanly across viewports, accumulating inside `BufferBin`, slicing out complete XML stanzas, and re-arming `inet:setopts(Socket, [{active, once}])`.
8. `'clause_pattern_guards'` (**Chapters 1 & 2 Multi-Clause Routing, Unification & Guards**):
   - 4-step diagram illustrating top-down clause shape matching, same-variable unification (`{X, X}`), guard BIF filtering (`when`), and catch-all (`_`) fallback preventing `error:function_clause`.
9. `'foldl_vs_foldr_eval'` (**Chapter 3 Higher-Order Folds: `lists:foldl/3` vs `lists:foldr/3`**):
   - 4-step comparison of `[H | T]` cons-cell traversal, constant `O(1)` tail-recursive `foldl` evaluation order (`1 -> 2 -> 3`) vs `O(N)` stack-unwinding `foldr` (`3 -> 2 -> 1`).
10. `'beam_process_isolation'` (**Chapter 5 Process Spawning, Private Heaps & Preemption**):
    - 4-step diagram showing `spawn/1` (~2.6 KB private heap), asynchronous copy signals (`Pid ! Copy(Msg)`), ~4,000-reduction scheduler preemption, and share-nothing exception containment.
11. `'unbounded_mailbox_oom'` (**Chapter 5 Incident #101: Unbounded Mailbox Growth & Backpressure**):
    - 4-step producer -> worker queue meter demonstrating fast async burst saturation, `O(N^2)` selective-receive scan degradation, node OOM failure, and bounded ack/sync throttling.
12. `'otp_gen_server_ioc'` (**Chapter 7 OTP `gen_server` Inversion of Control**):
    - 4-step callback lifecycle showing `start_link -> init/1`, synchronous `call -> handle_call/3`, asynchronous `cast -> handle_cast/2`, and out-of-band `handle_info/2` across `gen_server:loop/6`.
13. `'supervision_strategies_only'` (**Chapter 8 Supervision Strategies & Intensity Budgets**):
    - 4-step restart policy comparison separating `one_for_one`, `one_for_all`, `rest_for_one`, and supervisor `intensity`/`period` escalation without unrelated ETS state-handover visuals.
14. `'tcp_backpressure_acceptor'` (**Chapter 10 Raw TCP Acceptors & Socket Backpressure**):
    - 4-step socket lifecycle covering `gen_tcp:listen/2`, `gen_tcp:controlling_process/2` worker hand-off, single-packet `{active, once}` delivery, and kernel TCP window (`Win=0`) flow control.
15. `'xmpp_c2s_fsm_presence'` (**Chapter 11 XMPP C2S `gen_statem` Lifecycle & Presence Routing**):
    - 4-step XMPP session state progression (`wait_for_stream -> wait_for_auth -> wait_for_bind -> session_established`) paired with priority-based presence routing and offline/error fallback.

---

## 2. `<MentalModelCheckCard/>` & `<ErlangTermDiffCard/>`
- **`MentalModelCheckCard.tsx`:** 1-question interactive prediction card in Slot 5 of the Left Pane with 3 options (`A`, `B`, `C`), instant Emerald/Amber feedback, and a reset button. Uses Lucide `Brain` and `CheckCircle2` icons.
- **`ErlangTermDiffCard.tsx`:** Structured test case result card in the bottom drawer displaying `erlangCall` with a **`Copy Call`** button, duration in `ms`, and a side-by-side `Expected Term` vs `Actual Term` monospace diff highlighting mismatched tokens. Uses Lucide `GitDiff` icon.

---

## 3. `<BeamFootprintCard/>` & Go Orchestrator Telemetry
- `services/orchestrator/internal/bridge/erl_runner.go` captures real OTP 29 process metrics (`peak_stack_words`, `heap_words`, `reductions`, `sub_binary_leak_free`, `tco_verified`) and returns them in `beam_footprint` on both `POST /api/v1/run` and `POST /api/v1/verify`.
- `BeamFootprintCard.tsx` renders these 4 metrics as a compact glass telemetry strip across desktop and mobile (`grid-cols-1 sm:grid-cols-2 lg:grid-cols-4`) at the top of the bottom results drawer using Lucide `Activity` and `Zap` icons, displaying conditional `0 Pinned` vs `Active Leak` ProcBin status driven by `leakFree`.

---

## 4. "Production Incident Triage" Labs (`lessonType: 'incident_triage'`)
Add 7 realistic "Fix-the-Production-Outage" labs across Chapters 5–11 (`ch05-l07`, `ch06-l07`, `ch07-l07`, `ch08-l06`, `ch09-l07`, `ch10-l06`, `ch11-l07`) pre-loaded with buggy production Erlang code, an `<IncidentAlertBanner/>` (featuring Lucide `AlertTriangle` icon) in Slot 1 of the Left Pane, and live Go Orchestrator verifiers.
