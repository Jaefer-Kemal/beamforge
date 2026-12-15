# Specification 02: Boot.dev Ergonomics + BeamForge Visual Design System (Light & Dark Mode)

> **Revision (Dec 2026):** The earlier "Apple iOS / macOS Glassmorphism" direction is retired. The blur was invisible over near-opaque panels and cost GPU time, and the rendered UI read as a generic AI-SaaS template (pastel mesh, rainbow gradient headline, orange gradient CTA, icon-in-colored-square cards, stat tiles, pill badges everywhere). The file name is kept so existing links keep working.

## 1. Visual Design System Principles

BeamForge should look like a **BEAM engineering instrument**, not a startup landing page. Every visual decision should come from the subject: processes, mailboxes, supervision trees, bytecode, wire frames.

### 1.1 Rules (enforced on all new UI work)
1. **No glassmorphism.** Do not add new `backdrop-filter` / `backdrop-blur` effects. Use flat, opaque surfaces separated by 1px hairline borders and spacing, not by stacked shadows.
2. **One brand accent.** Erlang red (`#A90533`) is the single brand accent. Pass/fail colors (emerald/crimson) are used **only** for test status, never for decoration. No rainbow or multi-stop gradient text and no gradient buttons.
3. **Show the subject itself.** Prefer real artifacts — live supervision trees, mailbox queues, `beam_disasm` opcodes, term diffs, stanza frames — over icons in colored squares and vanity stat tiles.
4. **Typographic hierarchy over chrome.** Use a monospace face for identifiers, chapter IDs, numbers and labels, and a sans-serif for prose. Hierarchy comes from size and weight, not from badges. Limit each header to **two** pills or badges.
5. **Dark-first.** Design Midnight first and derive Daylight from it. Both must meet WCAG AA contrast (4.5:1 for body text).
6. **Motion has meaning.** Animate only things that represent runtime behavior (a message moving, a process restarting). Honor `prefers-reduced-motion`.
7. **Nothing wraps or truncates by accident.** Nav labels, toolbar buttons and selectors must never wrap onto two lines at any width from 360px to 1920px. Collapse into a menu before that happens. Do not hide overflow bugs with `overflow-x: hidden` on `html`.

### 1.2 Tokens
Concrete color, type and spacing tokens live in `apps/web-ide/src/app/globals.css` and `tailwind.config.ts`. They are being redefined as part of the landing page and workspace redesign. Until then, the existing `--bf-*` variables stay in place, but new components must not use `.glass-panel`, `.glass-popover` or `.glass-pill`.

### 1.3 Responsive QA Matrix (required before merging UI changes)
| Width | Must check |
| :--- | :--- |
| 375px (mobile) | Landing hero, code toggle, Guide/Code/Results tabs, bottom action bar |
| 768px (tablet) | Landing nav, worlds grid, lesson top bar |
| 800–1024px | Landing nav labels (no wrapping), lesson progress widget (no overlap), chapter/lesson selectors (no truncation), bottom drawer tabs |
| 1440px+ | Max content width, line length ≤ 75ch in lesson prose |

---

## 2. The Boot.dev Top Navigation & Progression Bar (`BootDevTopBar.tsx`)

Must sit at the top of the screen (`h-14 px-4`) as a flat bar with a bottom hairline border and 3 distinct zones:

1. **Left Zone (Brand & Learner Stats):**
   - **BeamForge Logo + Course Title** (`Mastering Erlang/OTP & XMPP`).
   - **Gamified Stats Pill:** XP Badge (`⚡ 1,250 XP`), Engineer Role Badge (`Level 3 • OTP Apprentice`), and Connection Status dot (`OTP 29 Live`).
   - **View Switcher Pill:** `📖 Lesson Workspace` | `🗺️ Course Syllabus` | `🏗️ Capstone Studio` (when in Ch 12).
2. **Center Zone (Interactive Lesson Progress Dots):**
   - Displays a connected horizontal row of circular nodes (`o─o─o─o─o─o`) representing every lesson in the currently selected Chapter:
     - Completed Lesson: Filled Emerald circle with subtle glow.
     - Active Lesson: Larger highlighted ring with pulse.
     - Upcoming Lesson: Muted outlined circle.
     - Clicking any dot jumps directly to that lesson.
3. **Right Zone (Chapter & Lesson Dropdowns + Navigation Arrows + Theme Toggle):**
   - **Chapter Selector Dropdown (`CH2: Control Flow & Recursion ▾`):** Opens a popover listing all 12 Chapters (`1: Functional Foundations`, `2: Control Flow & Sequential Erlang`, ..., `12: Final XMPP Capstone`) with radio/check completion indicators.
   - **Lesson Selector Dropdown (`L7: Inventory Order Processor ▾`):** Opens a popover listing all lessons inside the current chapter (`1: Advanced Pattern Matching`, `2: Guards`, ..., `7: Assignment: Inventory Order Processor`).
   - **Prev (`←`) & Next (`→`) Pill Buttons:** Rounded pill buttons to step backward or forward one lesson.
   - **Light / Dark Theme Toggle Button:** Sun/Moon icon button switching themes smoothly.

---

## 3. Standard Lesson & Problem Set View: The 50/50 Split Workspace (`LessonSplitView.tsx`)

Used for Chapters 1 through 11. **Strictly 2 main columns** so the screen is never cluttered:

### 3.1 Left Pane (50% Width — Interactive Textbook, Doc Cards & Assignment Spec)
A clean, vertically scrollable reading pane with rich typography (`Inter` + `JetBrains Mono` code blocks):
1. **Lesson Header:** Chapter & Lesson badge, Title, Difficulty tag, and Lesson Type badge (`Concept & Code`, `Guided Demo`, or `Real-World Assignment`).
2. **Deep Concept & Architecture Guide:** Thorough explanation written in clear, engaging prose with syntax-highlighted Erlang examples and diagrams.
3. **Embedded "📖 Official Erlang Docs & Under-the-Hood Reference" Cards:**
   - Displays the exact Erlang function signature/spec (e.g., `lists:foldl(Fun, Acc0, List1) -> Acc1` or `erlang:monitor(process, Item) -> MonitorRef`), parameter breakdown, time/memory complexity on the BEAM, AND direct clickable links to `[https://www.erlang.org/doc/](https://www.erlang.org/doc/)...` and `[https://github.com/erlang/otp/](https://github.com/erlang/otp/)...`.
4. **Assignment Specification & Strict Rules Card:**
   - Lists each function to implement (e.g., `1. process_order/2`, `2. calculate_order_total/2`, `3. restock/2`).
   - **Example Data & Expected Behavior** block.
   - **Strict Rules Box:** Highlights AST/Bytecode rules enforced by the checker (e.g., *"Must use tail recursion"*, *"Do not use library functions that perform the main work for you"*).

### 3.2 Right Pane (50% Width — Code Editor, Boot.dev Action Strip & Test Cases Drawer)
1. **Top Header:** File tabs (for single or multi-file lessons) + `"Reset Template"` button.
2. **Center:** Monaco Editor (automatically switching between crisp Light theme `vs` and Dark theme `vs-dark` based on the active theme).
3. **The Boot.dev Action Bar (Positioned cleanly below the editor):**
   - **`▶ Submit` (Primary Button):** Runs full grading (`POST /api/v1/verify`: Compile + AST/TCO Rules + Visible Tests + Hidden Tests).
   - **`▷ Run` (Secondary Button):** Runs `POST /api/v1/run` (Executes visible suggested test cases + prints `io:format` console output).
   - **`👁 Solution` (Tertiary Button):** Opens a diff/preview or loads the annotated reference solution with an explanation of how it satisfies the BEAM/TCO rules.
   - **`🧪 Test Cases` Toggle Pill:** Switches the bottom drawer to show the exact Erlang EUnit test expressions (e.g., `inventory:process_order(Inventory, Orders)`) so the student can inspect the test inputs at any time.
4. **Bottom Collapsible Output & Verification Drawer:**
   - **Tab 1 (`Test & Rule Results`):** Shows AST Rule Checks (`✓ Tail Recursion Verified via BEAM Bytecode`, `✓ No Forbidden Library Calls`) + Individual Test Case cards (Input, Expected Term, Actual Return Term, Pass/Fail badge).
   - **Tab 2 (`Console / Erlang Shell Output`):** Shows `io:format` output or interactive demo logs (especially for `guided_demo` lessons where a pre-built TCP or XMPP script runs).
   - **Tab 3 (`Test Suite Source`):** Read-only view of the visible test cases so the learner never has to guess how their module is being called.

---

## 4. Dedicated Final Capstone Studio View (Chapter 12 — `CapstoneStudioView.tsx`)

When the learner reaches **Chapter 12 (Build a Production XMPP Server)**, the workspace expands into a dedicated **Capstone Studio Page**:
- **Left Sidebar:** Multi-file OTP Application Tree (`src/xmpp_sup.erl`, `src/xmpp_stream_parser.erl`, `src/xmpp_c2s_statem.erl`, `src/xmpp_session_ets.erl`, `src/xmpp_router.erl`) + **Milestone Blueprint Guide** explaining which module and function to implement at each step of the capstone.
- **Center Pane:** Multi-tab Monaco Editor + Capstone Milestone Verifier (`Verify Milestone 1..5`).
- **Right Inspector Pane:** Live **BEAM Supervision Tree Visualizer** + **Live XMPP Stanza Terminal** showing real TCP XML frames (`<stream:stream>`, `<auth>`, `<iq>`, `<presence>`, `<message>`) flowing through the learner's server.