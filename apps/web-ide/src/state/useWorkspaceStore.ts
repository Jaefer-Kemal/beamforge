'use client';

import { create } from 'zustand';
import { canonicalLessonId, lessonXpReward } from '../lib/xp';
import { 
  BeamNode, 
  BeamEdge, 
  BeamPulse, 
  WorkspaceFile, 
  VerificationStage, 
  XmppC2SState, 
  XmppStanza,
  ExerciseManifest,
  AppTheme,
  RunResult,
  BeamFootprint,
} from '../types/workspace';
import { EXERCISES } from './exercisesData';
import { 
  CURRICULUM_WORLDS, 
  getLevelById, 
  getNextLevelId, 
  getLessonById, 
  getLessonByChapterAndNum,
  ALL_CURRICULUM_CHAPTERS,
  ALL_LESSONS_FLAT,
} from '../data/curriculumCatalog';
import { wsMux, WSConnectionStatus, WSResponseFrame } from '../lib/ws-multiplexer';
import { ORCHESTRATOR_HTTP_URL, getOrchestratorHttpUrl } from '../lib/orchestratorConfig';
import { UserProfile, DEFAULT_USERS, GUEST_USER, xpToRole } from '../types/user';
import { triggerCelebrationConfetti } from '../lib/confetti';
import { Badge, BADGE_CATALOG, isBadgeUnlocked } from '../types/badges';
import { toLocalDayKey, shiftDayKey } from '../lib/streak';
import type { UserSubmissionRecord } from '../types/submissions';
import { authClient } from '../lib/auth/client';
import { migrateGuestProgress } from '../lib/auth/guestMigration';
import { getSynchronousCompletedLevelIds } from '../lib/curriculumAccess';

export const getUserDraftKey = (userId: string, exerciseId: string) => `beamforge_draft_${userId}_${exerciseId}`;

export const loadUserDraft = (userId: string, exerciseId: string): WorkspaceFile[] | null => {
  if (typeof window === 'undefined') return null;
  try {
    const raw = localStorage.getItem(getUserDraftKey(userId, exerciseId));
    if (raw) {
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed) && parsed.length > 0) return parsed;
    }
  } catch {}
  return null;
};

let cloudDraftTimer: any = null;
export const syncDraftToCloud = (userId: string, exerciseId: string, files: WorkspaceFile[]) => {
  if (typeof window === 'undefined') return;
  if (cloudDraftTimer) clearTimeout(cloudDraftTimer);
  cloudDraftTimer = setTimeout(() => {
    try {
      const filesMap: Record<string, string> = {};
      files.forEach((f) => {
        filesMap[f.path] = f.content;
      });
      fetch('/api/user-progress', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          action: 'save_draft',
          userId,
          exerciseId,
          files: filesMap,
        }),
      }).catch(() => {});
    } catch {}
  }, 1200);
};

export const saveUserDraft = (userId: string, exerciseId: string, files: WorkspaceFile[]) => {
  if (typeof window === 'undefined') return;
  try {
    localStorage.setItem(getUserDraftKey(userId, exerciseId), JSON.stringify(files));
    syncDraftToCloud(userId, exerciseId, files);
  } catch {}
};

export const clearUserDraft = (userId: string, exerciseId: string) => {
  if (typeof window === 'undefined') return;
  try {
    localStorage.removeItem(getUserDraftKey(userId, exerciseId));
  } catch {}
};

export const getUserDraftBackupKey = (userId: string, exerciseId: string) =>
  `beamforge_draft_backup_${userId}_${exerciseId}`;

export const saveUserDraftBackup = (userId: string, exerciseId: string, files: WorkspaceFile[]) => {
  if (typeof window === 'undefined') return;
  try {
    localStorage.setItem(getUserDraftBackupKey(userId, exerciseId), JSON.stringify(files));
  } catch {}
};

export const loadUserDraftBackup = (userId: string, exerciseId: string): WorkspaceFile[] | null => {
  if (typeof window === 'undefined') return null;
  try {
    const raw = localStorage.getItem(getUserDraftBackupKey(userId, exerciseId));
    if (raw) {
      const parsed = JSON.parse(raw);
      if (Array.isArray(parsed) && parsed.length > 0) return parsed;
    }
  } catch {}
  return null;
};

export const clearUserDraftBackup = (userId: string, exerciseId: string) => {
  if (typeof window === 'undefined') return;
  try {
    localStorage.removeItem(getUserDraftBackupKey(userId, exerciseId));
  } catch {}
};

export const ALL_EXERCISES: Record<string, ExerciseManifest> = { ...EXERCISES };
for (const world of CURRICULUM_WORLDS) {
  for (const level of world.levels) {
    ALL_EXERCISES[level.id] = {
      id: level.id,
      title: level.title,
      track: level.worldId,
      description: level.subtitle,
      lessonMarkdown: level.conceptMarkdown,
      files: level.files,
      initialNodes: level.initialNodes || (level.id === 'otp-04-ets-heir-resilience' ? EXERCISES['otp-04-ets-heir-resilience']?.initialNodes : []),
      initialEdges: level.initialEdges || (level.id === 'otp-04-ets-heir-resilience' ? EXERCISES['otp-04-ets-heir-resilience']?.initialEdges : []),
      initialXmppState: level.initialXmppState,
    };
  }
}

export interface TerminalEntry {
  id: string;
  type: 'input' | 'output' | 'error' | 'otp_report';
  text: string;
  timestamp: string;
}

export interface SuccessToastData {
  lessonId: string;
  lessonTitle: string;
  xpAwarded: number;
  nextLessonId?: string;
  nextLessonTitle?: string;
  nextChapterNum?: number;
  nextLessonNum?: number;
  isNewChapter?: boolean;
}

interface WorkspaceState {
  // Navigation & View Mode
  activeView: 'curriculum_map' | 'workspace' | 'references' | 'inspector';
  setActiveView: (view: 'curriculum_map' | 'workspace' | 'references' | 'inspector') => void;

  // ── Phase 2: Boot.dev Glassmorphic UI State ──────────────────────────────

  /** Dual-theme: 'light' (Daylight Frosted Glass) or 'dark' (Midnight Glass) */
  theme: AppTheme;
  setTheme: (theme: AppTheme) => void;
  toggleTheme: () => void;

  /** Editor word wrapping: 'off' (horizontal scroll) or 'on' (soft wrap) */
  editorWordWrap: 'on' | 'off';
  setEditorWordWrap: (wrap: 'on' | 'off') => void;
  toggleEditorWordWrap: () => void;

  /** Boot.dev top-bar view switcher: lesson workspace / syllabus */
  bootDevView: 'lesson' | 'syllabus';
  setBootDevView: (view: 'lesson' | 'syllabus') => void;

  /** Currently selected chapter number (1-12) */
  activeChapter: number;
  setActiveChapter: (ch: number) => void;

  /** Currently selected lesson number within activeChapter */
  activeLesson: number;
  setActiveLesson: (lesson: number) => void;

  /** Navigate to previous lesson */
  goToPrevLesson: () => void;

  /** Navigate to next lesson */
  goToNextLesson: () => void;

  /** Bottom lesson output drawer tab */
  lessonOutputTab: 'test_results' | 'console' | 'verification' | 'solution';
  setLessonOutputTab: (tab: 'test_results' | 'console' | 'verification' | 'solution') => void;

  /** Whether the lesson output drawer is open */
  isLessonOutputOpen: boolean;
  setLessonOutputOpen: (open: boolean) => void;

  /** Whether the solution pane is visible */
  isSolutionVisible: boolean;
  setSolutionVisible: (visible: boolean) => void;

  /** Run result — stdout + visible test case outcomes */
  runResult: RunResult | null;
  beamFootprint: BeamFootprint | null;
  setBeamFootprint: (footprint: BeamFootprint | null) => void;
  isRunning: boolean;
  runCode: (keepTab?: boolean, overrideExerciseId?: string, overrideFiles?: Record<string, string>) => Promise<void>;
  clearRunResult: () => void;

  // ─────────────────────────────────────────────────────────────────────────

  // Mastery & Progression State
  currentUser: UserProfile;
  switchUser: (userId: string) => Promise<void>;
  resetUserProgress: () => Promise<void>;
  completedLevelIds: string[];
  completedWithXpLevelIds: string[];
  celebrationBadge: Badge | null;
  isBadgeCelebrationOpen: boolean;
  openBadgeCelebration: (badge: Badge) => void;
  closeBadgeCelebration: () => void;
  isAuthModalOpen: boolean;
  setIsAuthModalOpen: (open: boolean) => void;
  isSuccessToastOpen: boolean;
  successToastData: SuccessToastData | null;
  openSuccessToast: (data: SuccessToastData) => void;
  closeSuccessToast: () => void;
  totalXp: number;
  unlockedWorldIds: string[];
  devModeUnlockedAll: boolean;
  unlockedSolutionLessonIds: string[];
  isHydrated: boolean;
  hydrateFromStorageAndDb: () => Promise<void>;
  toggleDevModeUnlockedAll: () => void;
  unlockSolutionForLesson: (lessonId: string) => void;
  loadSolutionForActiveExercise: () => void;
  advanceToNextLevel: () => void;
  onLevelCompleted: (levelId: string) => void;

  // Connection & Backend Mode
  wsStatus: WSConnectionStatus;
  setWsStatus: (status: WSConnectionStatus) => void;
  isBackendOnline: boolean;
  checkBackendHealth: (force?: boolean) => Promise<boolean>;

  // Exercises
  activeExerciseId: string;
  exercises: typeof ALL_EXERCISES;
  switchExercise: (id: string) => void;

  // VFS & Editor
  files: WorkspaceFile[];
  activeFilePath: string;
  openTabPaths: string[];
  openFile: (path: string) => void;
  closeTab: (path: string) => void;
  updateFileContent: (path: string, content: string) => void;
  resetWorkspace: () => void;

  // Workspace UI Layout
  isCommandPaletteOpen: boolean;
  setCommandPaletteOpen: (open: boolean) => void;

  // Live BEAM Process Graph
  nodes: BeamNode[];
  edges: BeamEdge[];
  pulses: BeamPulse[];
  selectedNodeId: string | null;
  setSelectedNodeId: (id: string | null) => void;
  updateNodePosition: (id: string, x: number, y: number) => void;

  // Terminal
  terminalEntries: TerminalEntry[];
  addTerminalEntry: (entry: Omit<TerminalEntry, 'id' | 'timestamp'>) => void;
  executeTerminalCommand: (cmd: string) => void;
  clearTerminal: () => void;

  // Chaos Grader Pipeline
  isVerifying: boolean;
  verificationStages: VerificationStage[];
  runVerificationSuite: (overrideExerciseId?: string, overrideFiles?: Record<string, string>) => Promise<void>;

  // XMPP Inspector
  xmppState: XmppC2SState;
  socketMode: '{active, once}' | '{active, true}';
  xmppStanzas: XmppStanza[];
  setSocketMode: (mode: '{active, once}' | '{active, true}') => void;
  sendFragmentedXmlPacket: () => void;

  // Interactive Chaos Actions
  killProcess: (pid: string) => void;
  sendTestMessage: (targetPid: string, payload: string) => void;
  injectMailboxFlood: (targetPid: string) => void;

  // Submissions & User-Scoped History
  submissions: UserSubmissionRecord[];
  isLoadingSubmissions: boolean;
  activeSubmissionDetail: UserSubmissionRecord | null;
  setActiveSubmissionDetail: (sub: UserSubmissionRecord | null) => void;
  fetchSubmissions: (exerciseId?: string) => Promise<void>;
  recordSubmission: (sub: Omit<UserSubmissionRecord, 'id' | 'createdAt'>) => Promise<void>;
  restoreSubmissionToEditor: (sub: UserSubmissionRecord) => void;
  resetCurrentExerciseToStarter: () => void;
  canUndoRestore: boolean;
  undoRestore: () => void;
  clearUndoRestore: () => void;
}

const INITIAL_STAGES: VerificationStage[] = [
  {
    id: 'compile_and_typecheck',
    title: '1. In-Memory Compilation & Eqwalizer Typecheck',
    status: 'pending',
    assertionDetails: 'OTP 29 compiler: 0 errors • Eqwalizer: 0 type mismatches',
  },
  {
    id: 'functional_unit',
    title: '2. Functional Unit Tests (EUnit & PropEr)',
    status: 'pending',
    assertionDetails: 'session_cache_SUITE: put_and_lookup_test, concurrent_reads_test (500 runs)',
  },
  {
    id: 'under_the_hood_beam',
    title: '3. Under-the-Hood BEAM & Memory Invariants',
    status: 'pending',
    assertionDetails: 'Tail-call recursion O(1) stack check • No sub-binary heap leaks (< 16 B)',
  },
  {
    id: 'chaos_resilience',
    title: '4. Supervision Fault Injection & State Survival',
    status: 'pending',
    assertionDetails: 'exit(whereis(Worker), kill) -> Supervisor restart -> ETS Heir table preserved',
  },
];

const INITIAL_TERMINAL: TerminalEntry[] = [
  {
    id: 'init-1',
    type: 'output',
    text: 'Erlang/OTP 29 [erts-15.0] [source] [64-bit] [smp:4:4] [ds:4:4:10] [async-threads:1]',
    timestamp: '14:00:00',
  },
  {
    id: 'init-2',
    type: 'output',
    text: 'Eshell V15.0 (press Ctrl+G for job control, help(). for commands)',
    timestamp: '14:00:00',
  },
  {
    id: 'init-3',
    type: 'output',
    text: '1> session_sup:start_link().',
    timestamp: '14:00:01',
  },
  {
    id: 'init-4',
    type: 'output',
    text: '{ok,<0.140.0>}',
    timestamp: '14:00:01',
  },
];

const INITIAL_XMPP_STANZAS: XmppStanza[] = [
  {
    id: 'st-1',
    direction: 'in',
    timestamp: '14:02:10.120',
    rawXml: "<stream:stream from='alice@localhost' to='localhost' version='1.0' xml:lang='en' xmlns='jabber:client' xmlns:stream='http://etherx.jabber.org/streams'>",
    description: 'Initial C2S Stream Opening Tag',
  },
  {
    id: 'st-2',
    direction: 'out',
    timestamp: '14:02:10.125',
    rawXml: "<stream:stream from='localhost' id='c2s-sess-42' version='1.0' xmlns='jabber:client' xmlns:stream='http://etherx.jabber.org/streams'>",
    description: 'Server Stream Header Response',
  },
  {
    id: 'st-3',
    direction: 'out',
    timestamp: '14:02:10.128',
    rawXml: "<stream:features><mechanisms xmlns='urn:ietf:params:xml:ns:xmpp-sasl'><mechanism>PLAIN</mechanism></mechanisms></stream:features>",
    description: 'Stream Features Advertisement',
  },
];

const syncUserToStorageAndDb = (user: UserProfile) => {
  if (typeof window === 'undefined') return;
  try {
    localStorage.setItem('bf_current_user_id', user.id);
    localStorage.setItem(`beamforge_user_${user.id}`, JSON.stringify(user));
    localStorage.setItem(
      'beamforge_progress',
      JSON.stringify({
        completedLevelIds: user.completedLevelIds,
        totalXp: user.totalXp,
        unlockedWorldIds: ['world-1-foundations'],
        devModeUnlockedAll: false,
        unlockedSolutionLessonIds: user.unlockedSolutionLessonIds,
      })
    );
    localStorage.setItem('bf_last_active_exercise', user.lastActiveExercise);

    const tzOffsetMinutes = -new Date().getTimezoneOffset();
    fetch('/api/user-progress', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ user, tzOffsetMinutes }),
    }).catch(() => {});
  } catch (err) {
    console.warn('[Sync] Progress save warning:', err);
  }
};

const loadInitialUser = (): UserProfile => {
  return GUEST_USER;
};

// ── Self-Healing Backend Health Check & Auto-Recovery Timer ──────────────────
let healthRetryTimer: any = null;
let healthRetryCount = 0;
const MAX_HEALTH_RETRIES = 12; // 12 retries * 5s = 60s total window for Render cold start recovery

function scheduleBackendHealthRetry() {
  if (typeof window === 'undefined') return;
  if (healthRetryTimer) return;
  if (healthRetryCount >= MAX_HEALTH_RETRIES) {
    healthRetryCount = 0;
    return;
  }
  healthRetryTimer = setTimeout(async () => {
    healthRetryTimer = null;
    healthRetryCount++;
    try {
      const res = await fetch(`${getOrchestratorHttpUrl()}/health`, { cache: 'no-store' });
      if (res.ok) {
        healthRetryCount = 0;
        useWorkspaceStore.getState().checkBackendHealth(true);
        return;
      }
    } catch {}
    scheduleBackendHealthRetry();
  }, 5000);
}

function createUniqueSessionId(prefix: string): string {
  return `${prefix}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 6)}`;
}

let verifyWatchdogTimer: ReturnType<typeof setTimeout> | null = null;
let verifyAckTimer: ReturnType<typeof setTimeout> | null = null;
let syncFilesTimer: ReturnType<typeof setTimeout> | null = null;
let activeVerifyMode: 'none' | 'ws' | 'http' = 'none';
let activeVerifyWsId: string | null = null;
// The exact files sent for grading; the signed verdict is bound to them.
let activeVerifyFiles: Record<string, string> | null = null;
let activeVerifyFallbackFn: (() => void) | null = null;

function clearVerifyTimers() {
  if (verifyWatchdogTimer) {
    clearTimeout(verifyWatchdogTimer);
    verifyWatchdogTimer = null;
  }
  if (verifyAckTimer) {
    clearTimeout(verifyAckTimer);
    verifyAckTimer = null;
  }
  activeVerifyFallbackFn = null;
}

export const useWorkspaceStore = create<WorkspaceState>((set, get) => {
  const initialUser = loadInitialUser();
  const lastActiveId = 'ch01-l01';
  const defaultLesson = getLessonById(lastActiveId) || getLessonById('ch01-l01');
  const defaultEx = ALL_EXERCISES['erl-101-pattern-matching'] || ALL_EXERCISES['otp-04-ets-heir-resilience'];
  const initialFiles: WorkspaceFile[] = (defaultLesson && defaultLesson.files) ? defaultLesson.files : (defaultEx?.files || []);

  const applyVerificationReport = (report: any, targetExerciseId: string, fileMap: Record<string, string>) => {
    if (report.stages) {
      const mappedStages: VerificationStage[] = report.stages.map((st: any) => ({
        id: st.id,
        title: st.title,
        status: st.status === 'passed' ? 'passed' : 'failed',
        timeMs: st.time_ms,
        assertionDetails: st.details,
      }));
      set({ verificationStages: mappedStages, isVerifying: false, isBackendOnline: true });
    } else {
      set({ isVerifying: false, isBackendOnline: true });
    }
    if (report.visible_tests && report.visible_tests.length > 0) {
      set({
        runResult: {
          mode: 'run',
          exerciseId: targetExerciseId,
          compileOk: true,
          stdout: report.stdout || '',
          visibleTests: report.visible_tests.map((t: any) => ({
            callStr: t.call_str || t.callStr || '',
            expected: t.expected || '',
            actual: t.actual || '',
            passed: Boolean(t.passed),
            timeMs: t.time_ms ?? t.timeMs ?? 0,
          })),
          totalDurationMs: report.total_time_ms || 0,
          diagnostics: [],
        },
      });
    }
    if (report.beam_footprint || report.beamFootprint) {
      set({ beamFootprint: report.beam_footprint || report.beamFootprint });
    }
    const isPassed = report.score === 100 && report.verdict === 'PASSED';
    if (isPassed) {
      get().onLevelCompleted(targetExerciseId);
    }

    const hasCompileError = report.stages?.some((st: any) => (st.id === 'compile' || st.id === 'compile_and_export_audit') && st.status === 'failed') || (report.diagnostics && report.diagnostics.length > 0);
    get().recordSubmission({
      userId: get().currentUser?.id || 'user_alpha',
      exerciseId: targetExerciseId,
      status: isPassed ? 'passed' : hasCompileError ? 'compile_error' : 'failed',
      score: Number(report.score ?? (isPassed ? 100 : 0)),
      files: fileMap,
      stagesSummary: report.stages?.map((st: any) => ({
        id: st.id,
        title: st.title,
        status: st.status === 'passed' ? 'passed' : 'failed',
        timeMs: st.time_ms,
        details: st.details,
      })),
      durationMs: Number(report.total_time_ms || 0),
      verdictToken: typeof report.verdict_token === 'string' ? report.verdict_token : undefined,
    });

    if (isPassed) {
      get().addTerminalEntry({
        type: 'output',
        text: `==> [bf_grader] ALL VERIFICATION STAGES PASSED! (Score: 100/100, Signature: ${report.signature || 'ed25519:verified'})`,
      });
    } else {
      get().addTerminalEntry({
        type: 'error',
        text: `==> [bf_grader] Verification failed: score ${report.score ?? 0}/100. Check failed stages & test assertions.`,
      });
    }
  };

  // Initialize WebSocket multiplexer listeners
  wsMux.onStatusChange((status) => {
    // wsStatus is decoupled from isBackendOnline so WebSocket reconnects/drops do NOT disable Submit button
    set({ wsStatus: status });
    if (status === 'connected') {
      if (typeof get === 'function' && get()?.addTerminalEntry) {
        get().addTerminalEntry({
          type: 'output',
          text: `[Gateway] Connected to live Go Orchestrator (${ORCHESTRATOR_HTTP_URL}) • Erlang/OTP`,
        });
      }
    } else if ((status === 'disconnected' || status === 'fallback_sim') && typeof get === 'function') {
      const state = get();
      if (state?.isVerifying && activeVerifyMode === 'ws') {
        const fallbackFn = activeVerifyFallbackFn;
        clearVerifyTimers();
        if (fallbackFn) {
          fallbackFn();
        } else {
          activeVerifyMode = 'none';
          activeVerifyWsId = null;
          set({
            isVerifying: false,
            verificationStages: state.verificationStages.length > 0
              ? state.verificationStages
              : [{
                  id: 'compile_and_typecheck',
                  title: 'Connection Interrupted During Grading',
                  status: 'failed',
                  timeMs: 0,
                  assertionDetails: 'Live WebSocket connection dropped while waiting for BEAM grading results. Please click Submit again to retry cleanly.',
                }],
          });
        }
      }
      if (state?.isRunning) {
        set({ isRunning: false });
      }
    }
  });

  wsMux.onMessage((frame: WSResponseFrame) => {
    // Channel 1: PTY / Shell output
    if (frame.channel === 1 && frame.type === 'output') {
      if (frame.payload && frame.payload.text) {
        get().addTerminalEntry({
          type: 'output',
          text: frame.payload.text,
        });
      }
    }

    // Channel 4: Telemetry & Chaos Results
    if (frame.channel === 4) {
      if (frame.type === 'chaos_result' && frame.payload?.result) {
        const res = frame.payload.result;
        const oldPid = res.old_pid;
        const newPid = res.new_pid;

        // Update process node in graph
        set((state) => ({
          nodes: state.nodes.map((n) =>
            n.id === oldPid
              ? { ...n, id: newPid, status: 'running', reductions: 140, mailboxLen: 0 }
              : n
          ),
          edges: state.edges.map((e) => {
            if (e.target === oldPid) return { ...e, target: newPid };
            if (e.source === oldPid) return { ...e, source: newPid };
            return e;
          }),
        }));

        if (res.supervisor_report) {
          get().addTerminalEntry({
            type: 'otp_report',
            text: res.supervisor_report,
          });
        }
      } else if (frame.type === 'xmpp_transcript' && frame.payload?.transcript) {
        const rawEntries = frame.payload.transcript;
        const mappedStanzas: XmppStanza[] = rawEntries.map((t: any, idx: number) => ({
          id: `live-st-${idx}-${Date.now()}`,
          direction: t.direction === 'c2s' ? 'in' : 'out',
          timestamp: new Date().toISOString().substring(11, 23),
          rawXml: t.xml,
          description: `Stage: ${t.stage} (${t.latency_us} µs)`,
        }));
        set({ xmppStanzas: mappedStanzas, xmppState: 'session_established' });
        get().addTerminalEntry({
          type: 'output',
          text: `[XMPP Simulator] Received ${mappedStanzas.length} stanzas from live gen_statem session. Handshake verified.`,
        });
      }
    }

    // Channel 5: Grader Pipeline Reports & Run Results
    if (frame.channel === 5) {
      if (frame.type === 'stage_progress') {
        if (activeVerifyMode === 'ws' && (!frame.id || !activeVerifyWsId || frame.id === activeVerifyWsId)) {
          if (verifyAckTimer) {
            clearTimeout(verifyAckTimer);
            verifyAckTimer = null;
          }
        }
        return;
      }
      if (frame.type === 'report') {
        if (activeVerifyMode === 'http' || (activeVerifyWsId && frame.id && frame.id !== activeVerifyWsId)) {
          return;
        }
        clearVerifyTimers();
        activeVerifyMode = 'none';
        activeVerifyWsId = null;
        const report = frame.payload?.report;
        const targetExerciseId = frame.payload?.exercise_id || report?.exercise_id || get().activeExerciseId;
        const rawErr = typeof frame.payload?.error === 'string' ? frame.payload.error : '';

        if (!report) {
          const errDetail = rawErr || 'Backend verification did not return a report. Please retry Submit.';
          set({
            isVerifying: false,
            verificationStages: [
              {
                id: 'functional_unit',
                title: 'Backend Grader Execution',
                status: 'failed',
                timeMs: 0,
                assertionDetails: errDetail,
              },
            ],
          });
          get().addTerminalEntry({
            type: 'error',
            text: `==> [bf_grader] Verification aborted: ${errDetail}`,
          });
          return;
        }

        const fileMap: Record<string, string> = activeVerifyFiles ? { ...activeVerifyFiles } : {};
        if (Object.keys(fileMap).length === 0) {
          get().files.forEach((f) => { fileMap[f.path] = f.content; });
        }
        activeVerifyFiles = null;
        applyVerificationReport(report, targetExerciseId, fileMap);
      } else if (frame.type === 'run_result') {
        const payload = frame.payload || {};
        const resObj = payload.result;
        const targetExerciseId = payload.exercise_id || resObj?.exercise_id || get().activeExerciseId;
        const errMsg = typeof payload.error === 'string' && payload.error ? payload.error : 'BEAM test execution failed to return results.';
        set({
          isRunning: false,
          runResult: resObj ? {
            mode: 'run',
            exerciseId: targetExerciseId,
            compileOk: resObj.compile_ok ?? payload.compile_ok ?? true,
            stdout: resObj.stdout ?? payload.stdout ?? '',
            visibleTests: (resObj.visible_tests || payload.visible_tests || []).map((t: any) => ({
              callStr: t.call_str || t.callStr || '',
              expected: t.expected || '',
              actual: t.actual || '',
              passed: Boolean(t.passed),
              timeMs: t.time_ms ?? t.timeMs ?? 0,
            })),
            totalDurationMs: resObj.total_duration_ms ?? payload.total_duration_ms ?? 0,
            diagnostics: resObj.diagnostics || payload.diagnostics || [],
          } : {
            mode: 'run',
            exerciseId: targetExerciseId,
            compileOk: false,
            stdout: errMsg,
            visibleTests: [],
            totalDurationMs: 0,
            diagnostics: [{ file: 'BEAM Runtime', line: 1, col: 1, severity: 'error', message: errMsg }],
          },
        });
      }
    }
  });

  return {
    // Navigation & View Mode
    activeView: 'workspace',
    setActiveView: (view) => set({ activeView: view }),

    // ── Phase 2: Boot.dev Glassmorphic UI ─────────────────────────────────
    theme: 'light' as AppTheme,
    setTheme: (theme: AppTheme) => {
      set({ theme });
      if (typeof window !== 'undefined') {
        localStorage.setItem('bf_theme', theme);
        document.documentElement.classList.toggle('dark', theme === 'dark');
        document.documentElement.classList.toggle('theme-dark', theme === 'dark');
      }
    },
    toggleTheme: () => {
      const next: AppTheme = get().theme === 'light' ? 'dark' : 'light';
      get().setTheme(next);
    },

    editorWordWrap: 'off' as 'on' | 'off',
    setEditorWordWrap: (wrap: 'on' | 'off') => {
      set({ editorWordWrap: wrap });
      if (typeof window !== 'undefined') {
        try {
          localStorage.setItem('beamforge_editor_word_wrap', wrap);
        } catch {}
      }
    },
    toggleEditorWordWrap: () => {
      const next = get().editorWordWrap === 'on' ? 'off' : 'on';
      get().setEditorWordWrap(next);
    },

    bootDevView: 'lesson',
    setBootDevView: (view) => set({ bootDevView: view }),

    activeChapter: defaultLesson ? defaultLesson.chapterNumber : 1,
    setActiveChapter: (ch) => {
      const target = getLessonByChapterAndNum(ch, 1);
      if (target) {
        set({ activeChapter: ch, activeLesson: 1 });
        get().switchExercise(target.id);
      } else {
        set({ activeChapter: ch, activeLesson: 1 });
      }
    },

    activeLesson: defaultLesson ? defaultLesson.lessonNumber : 1,
    setActiveLesson: (lesson) => {
      const ch = get().activeChapter;
      const target = getLessonByChapterAndNum(ch, lesson);
      if (target) {
        set({ activeLesson: lesson });
        get().switchExercise(target.id);
      } else {
        set({ activeLesson: lesson });
      }
    },

    goToPrevLesson: () => {
      const { activeLesson, activeChapter } = get();
      if (activeLesson > 1) {
        get().setActiveLesson(activeLesson - 1);
      } else if (activeChapter > 1) {
        const prevCh = activeChapter - 1;
        const prevChapterLessons = ALL_CURRICULUM_CHAPTERS[prevCh];
        const maxLesson = prevChapterLessons ? prevChapterLessons.length : 6;
        get().setActiveChapter(prevCh);
        get().setActiveLesson(maxLesson);
      }
    },

    goToNextLesson: () => {
      const { activeLesson, activeChapter } = get();
      const currChapterLessons = ALL_CURRICULUM_CHAPTERS[activeChapter];
      const maxLesson = currChapterLessons ? currChapterLessons.length : 6;
      if (activeLesson < maxLesson) {
        get().setActiveLesson(activeLesson + 1);
      } else if (activeChapter < 12) {
        get().setActiveChapter(activeChapter + 1);
        get().setActiveLesson(1);
      }
    },

    lessonOutputTab: 'test_results',
    setLessonOutputTab: (tab) => set({ lessonOutputTab: tab }),

    isLessonOutputOpen: false,
    setLessonOutputOpen: (open) => set({ isLessonOutputOpen: open }),

    isSolutionVisible: false,
    setSolutionVisible: (visible) => set({ isSolutionVisible: visible }),

    runResult: null,
    beamFootprint: null,
    setBeamFootprint: (footprint) => set({ beamFootprint: footprint }),
    isRunning: false,
    clearRunResult: () => set({ runResult: null }),
    runCode: async (keepTab?: boolean, overrideExerciseId?: string, overrideFiles?: Record<string, string>) => {
      set({ isRunning: true, isLessonOutputOpen: true, runResult: null });
      if (!keepTab) set({ lessonOutputTab: 'test_results' });
      get().addTerminalEntry({ type: 'output', text: '[BeamForge] Running visible test cases...' });

      const fileMap: Record<string, string> = overrideFiles && Object.keys(overrideFiles).length > 0 ? overrideFiles : {};
      if (Object.keys(fileMap).length === 0) {
        get().files.forEach((f) => { fileMap[f.path] = f.content; });
      }

      const activeId = overrideExerciseId || get().activeExerciseId;
      const lesson = getLessonById(activeId);
      const visibleTestInputs = (lesson?.visibleTestCases || []).map((tc) => ({
        id: tc.id,
        call_str: tc.erlangCall || tc.callStr || '',
        expected: tc.expectedOutput || '',
        title: tc.title || '',
      }));

      const controller = new AbortController();
      const requestTimeout = setTimeout(() => controller.abort(), 35000);

      try {
        const res = await fetch(`${getOrchestratorHttpUrl()}/api/v1/run`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          signal: controller.signal,
          body: JSON.stringify({
            exercise_id: activeId,
            session_id: createUniqueSessionId(`bootdev-${activeId}`),
            files: fileMap,
            visible_tests: visibleTestInputs,
          }),
        });
        clearTimeout(requestTimeout);

        if (res.ok) {
          set({ isBackendOnline: true });
          const data = await res.json();
          const runResult: RunResult = {
            mode: 'run',
            exerciseId: data.exercise_id || activeId,
            compileOk: data.compile_ok ?? true,
            stdout: data.stdout || '',
            visibleTests: (data.visible_tests || []).map((t: any) => ({
              callStr: t.call_str,
              expected: t.expected,
              actual: t.actual,
              passed: t.passed,
              timeMs: t.time_ms,
            })),
            totalDurationMs: data.total_duration_ms || 0,
            diagnostics: (data.diagnostics || []).map((d: any) => ({
              file: d.file || '',
              line: Number(d.line) || 1,
              col: Number(d.col) || 1,
              severity: d.severity || 'error',
              message: d.message || '',
            })),
          };
          const footprint: BeamFootprint | null = data.beam_footprint || data.beamFootprint || null;
          set({ runResult, beamFootprint: footprint, isLessonOutputOpen: true });
          if (!keepTab) set({ lessonOutputTab: 'test_results' });
          if (!runResult.compileOk) {
            get().addTerminalEntry({
              type: 'error',
              text: `[erlc] Compilation Failed:\n${runResult.stdout || 'Check syntax errors.'}`,
            });
          } else {
            const passCount = runResult.visibleTests.filter((t) => t.passed).length;
            get().addTerminalEntry({
              type: 'output',
              text: `[Run] Complete: ${passCount}/${runResult.visibleTests.length} tests passed. stdout: ${runResult.stdout || '(none)'}`,
            });
          }
        } else {
          let errDetail = `Backend responded with HTTP ${res.status}`;
          try {
            const errJson = await res.json();
            if (errJson?.error) errDetail = String(errJson.error);
          } catch {}
          set({
            runResult: {
              mode: 'run',
              exerciseId: activeId,
              compileOk: false,
              stdout: `[Run Error] ${errDetail}`,
              visibleTests: [],
              totalDurationMs: 0,
              diagnostics: [
                {
                  file: 'Go Orchestrator',
                  line: 1,
                  col: 1,
                  severity: 'error',
                  message: errDetail,
                },
              ],
            },
            beamFootprint: null,
          });
          get().addTerminalEntry({ type: 'error', text: `[Run] Failed: ${errDetail}` });
        }
      } catch (err: any) {
        clearTimeout(requestTimeout);
        const isAbort = err?.name === 'AbortError';
        if (!isAbort) {
          scheduleBackendHealthRetry();
        }
        const msg = isAbort
          ? 'Test execution timed out after 35s while waiting for the cloud worker (Render may be waking up or busy). Please click Run again.'
          : `[BeamForge Offline Error]\n\nGo Orchestrator backend (${ORCHESTRATOR_HTTP_URL}) is OFFLINE.\n\nCode execution was NOT performed because the BEAM/OTP runtime is not reachable.\nTo run and compile Erlang code, start the Go Orchestrator:\n  1. Open a terminal in services/orchestrator\n  2. Run: .\\orchestrator.exe (or go run ./cmd/server)`;
        set({
          isBackendOnline: isAbort ? get().isBackendOnline : false,
          runResult: {
            mode: 'run',
            exerciseId: activeId,
            compileOk: false,
            stdout: msg,
            visibleTests: [],
            totalDurationMs: 0,
            diagnostics: [
              {
                file: 'Go Orchestrator',
                line: 1,
                col: 1,
                severity: 'error',
                message: isAbort
                  ? 'Execution timed out after 35s (cloud worker waking or busy). Please retry Run.'
                  : `Backend Offline: Cannot reach ${ORCHESTRATOR_HTTP_URL}`,
              },
            ],
          },
          beamFootprint: null,
          isLessonOutputOpen: true,
        });
        if (!keepTab) set({ lessonOutputTab: 'test_results' });
        get().addTerminalEntry({
          type: 'error',
          text: isAbort
            ? '[BeamForge] Run timed out after 35s waiting for backend worker. Please retry.'
            : `[BeamForge] Error: Go Orchestrator is OFFLINE (${ORCHESTRATOR_HTTP_URL}). Start the backend to execute code.`,
        });
      } finally {
        clearTimeout(requestTimeout);
        set({ isRunning: false });
      }
    },
    // ─────────────────────────────────────────────────────────────────────

    // Mastery & Progression State
    currentUser: initialUser,
    switchUser: async (userId: string) => {
      const currentU = get().currentUser;
      const activeExId = get().activeExerciseId;
      // 1. Save current user's draft before switching
      if (currentU && activeExId && get().files.length > 0) {
        saveUserDraft(currentU.id, activeExId, get().files);
      }

      let targetUser = DEFAULT_USERS[userId] || DEFAULT_USERS['user_alpha'];
      if (typeof window !== 'undefined') {
        const cached = localStorage.getItem(`beamforge_user_${userId}`);
        if (cached) {
          try {
            targetUser = JSON.parse(cached);
          } catch {}
        }
      }

      try {
        const res = await fetch(`/api/user-progress?userId=${userId}`);
        if (res.ok) {
          const data = await res.json();
          if (data.user) {
            targetUser = data.user;
          }
        }
      } catch {}

      syncUserToStorageAndDb(targetUser);

      set({
        currentUser: targetUser,
        completedLevelIds: targetUser.completedLevelIds,
        completedWithXpLevelIds: targetUser.completedLevelIds,
        totalXp: targetUser.totalXp,
        celebrationBadge: null,
        isBadgeCelebrationOpen: false,
        isSuccessToastOpen: false,
        successToastData: null,
        unlockedSolutionLessonIds: targetUser.unlockedSolutionLessonIds,
        activeSubmissionDetail: null,
      });

      const exToLoad = targetUser.lastActiveExercise || activeExId || 'ch01-l01';
      get().switchExercise(exToLoad);
      get().fetchSubmissions(exToLoad);

      get().addTerminalEntry({
        type: 'output',
        text: `[User Switched] Active profile: ${targetUser.name} (${targetUser.role}) • ${targetUser.totalXp} XP`,
      });
    },

    resetUserProgress: async () => {
      const activeUser = get().currentUser || DEFAULT_USERS['user_alpha'];
      const freshUser: UserProfile = {
        ...activeUser,
        totalXp: 0,
        level: 1,
        role: 'BEAM Initiate',
        completedLevelIds: [],
        unlockedSolutionLessonIds: [],
        streakDays: 1,
        lastActiveExercise: 'ch01-l01',
        lastActivityDate: new Date().toISOString().split('T')[0],
      };
      if (typeof window !== 'undefined') {
        localStorage.removeItem('beamforge_user_profile_v2');
        localStorage.removeItem(`beamforge_user_${activeUser.id}`);
        localStorage.removeItem('beamforge_progress');
        // Clear all drafts, accepted files, completions and submissions cache for this user
        Object.keys(localStorage).forEach((k) => {
          if (
            k.startsWith(`beamforge_draft_${activeUser.id}`) ||
            k.startsWith(`beamforge_submissions_${activeUser.id}`) ||
            k.startsWith(`beamforge_accepted_${activeUser.id}`) ||
            k.startsWith(`beamforge_completed_${activeUser.id}_`) ||
            k.startsWith('beamforge_completed_')
          ) {
            localStorage.removeItem(k);
          }
        });
      }
      try {
        fetch('/api/user-progress', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ action: 'reset_submissions', userId: activeUser.id }),
        }).catch(() => {});
        fetch('/api/user-progress', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ action: 'reset_drafts', userId: activeUser.id }),
        }).catch(() => {});
      } catch {}
      syncUserToStorageAndDb(freshUser);
      set({
        currentUser: freshUser,
        completedLevelIds: [],
        completedWithXpLevelIds: [],
        totalXp: 0,
        celebrationBadge: null,
        isBadgeCelebrationOpen: false,
        isSuccessToastOpen: false,
        successToastData: null,
        unlockedSolutionLessonIds: [],
        submissions: [],
        activeSubmissionDetail: null,
      });
      get().switchExercise('ch01-l01');
      get().addTerminalEntry({
        type: 'output',
        text: `[Reset] User progress for ${freshUser.name} wiped clean. Starting fresh from scratch (0 XP, Chapter 1 L01).`,
      });
    },

    completedLevelIds: initialUser.completedLevelIds,
    completedWithXpLevelIds: initialUser.completedLevelIds,
    celebrationBadge: null,
    isBadgeCelebrationOpen: false,
    openBadgeCelebration: (badge: Badge) => set({ celebrationBadge: badge, isBadgeCelebrationOpen: true }),
    closeBadgeCelebration: () => set({ isBadgeCelebrationOpen: false, celebrationBadge: null }),
    isAuthModalOpen: false,
    setIsAuthModalOpen: (open: boolean) => set({ isAuthModalOpen: open }),
    isSuccessToastOpen: false,
    successToastData: null,
    openSuccessToast: (data: SuccessToastData) => set({ isSuccessToastOpen: true, successToastData: data }),
    closeSuccessToast: () => set({ isSuccessToastOpen: false, successToastData: null }),
    totalXp: initialUser.totalXp,
    unlockedWorldIds: ['world-1-foundations'],
    devModeUnlockedAll: false,
    unlockedSolutionLessonIds: initialUser.unlockedSolutionLessonIds || [],
    isHydrated: false,

    hydrateFromStorageAndDb: async () => {
      if (typeof window === 'undefined') return;
      try {
        // Theme hydration: restore persisted preference from localStorage across all routes
        const storedTheme = localStorage.getItem('bf_theme') as AppTheme | null;
        if (storedTheme === 'dark' || storedTheme === 'light') {
          set({ theme: storedTheme });
          document.documentElement.classList.toggle('dark', storedTheme === 'dark');
          document.documentElement.classList.toggle('theme-dark', storedTheme === 'dark');
        }

        // Editor word wrap hydration: restore persisted preference from localStorage
        const storedWrap = localStorage.getItem('beamforge_editor_word_wrap');
        if (storedWrap === 'on' || storedWrap === 'off') {
          set({ editorWordWrap: storedWrap });
        }

        // 0. Detect active Neon Auth session (handles Google OAuth redirect & returning authenticated sessions)
        let currentUserId = localStorage.getItem('bf_current_user_id') || 'guest';
        try {
          const sessionRes = await authClient.getSession();
          if (sessionRes?.data?.user) {
            const sessionUser = sessionRes.data.user;
            localStorage.setItem('bf_is_authenticated', 'true');
            localStorage.setItem('bf_current_user_id', sessionUser.id);
            currentUserId = sessionUser.id;

            const googleName = sessionUser.name || sessionUser.email?.split('@')[0] || 'BEAM Explorer';
            const googleEmail = sessionUser.email || undefined;
            const googlePhoto = (sessionUser as any).image || undefined;

            // Preserve session identity immediately in cached profile
            const existingRaw = localStorage.getItem(`beamforge_user_${sessionUser.id}`);
            let initialProfile: UserProfile = existingRaw ? JSON.parse(existingRaw) : {
              id: sessionUser.id,
              name: googleName,
              email: googleEmail,
              avatarUrl: googlePhoto,
              role: 'BEAM Newcomer',
              level: 1,
              avatarColor: '#3B82F6',
              bio: 'Exploring Erlang & OTP on the interactive BEAM platform.',
              completedLevelIds: [],
              totalXp: 0,
              unlockedSolutionLessonIds: [],
              lastActiveExercise: 'ch01-l01',
              streakDays: 1,
            };
            if (googleName && (!initialProfile.name || initialProfile.name === 'BEAM Engineer' || initialProfile.name === 'Alpha Tester' || initialProfile.name === 'Guest Learner')) {
              initialProfile.name = googleName;
            }
            if (googleEmail) initialProfile.email = googleEmail;
            if (googlePhoto && !initialProfile.avatarUrl) initialProfile.avatarUrl = googlePhoto;
            localStorage.setItem(`beamforge_user_${sessionUser.id}`, JSON.stringify(initialProfile));

            set((state) => ({
              currentUser: {
                ...state.currentUser,
                ...initialProfile,
                isGuest: false,
              },
            }));

            // Sync identity immediately to Neon database backend
            fetch('/api/user-progress', {
              method: 'POST',
              headers: { 'Content-Type': 'application/json' },
              body: JSON.stringify({
                action: 'update_profile',
                userId: sessionUser.id,
                name: googleName,
                email: googleEmail,
                avatarUrl: googlePhoto,
              }),
            }).catch(() => {});

            // Auto-migrate any local guest progress and send Google identity
            await migrateGuestProgress(sessionUser.id, {
              name: googleName,
              email: googleEmail,
              avatarUrl: googlePhoto,
            });
          }
        } catch {}

        // 1. Immediate client storage hydration
        let cachedUser: UserProfile | null = null;
        const cachedRaw = localStorage.getItem(`beamforge_user_${currentUserId}`);
        if (cachedRaw) {
          try { cachedUser = JSON.parse(cachedRaw); } catch {}
        }
        if (!cachedUser) {
          const legacyRaw = localStorage.getItem('beamforge_progress');
          if (legacyRaw) {
            try {
              const parsed = JSON.parse(legacyRaw);
              const fallbackBase = currentUserId === 'guest' ? GUEST_USER : (DEFAULT_USERS[currentUserId] || DEFAULT_USERS['user_alpha']);
              cachedUser = {
                ...fallbackBase,
                completedLevelIds: parsed.completedLevelIds || [],
                totalXp: parsed.totalXp ?? 0,
                unlockedSolutionLessonIds: parsed.unlockedSolutionLessonIds || [],
              };
            } catch {}
          }
        }

        // Clean legacy un-namespaced keys and scan user-scoped beamforge_completed_${currentUserId}_* keys
        const directCompleted: string[] = [];
        const userPrefix = `beamforge_completed_${currentUserId}_`;
        try {
          const keysToRemove: string[] = [];
          for (let i = 0; i < localStorage.length; i++) {
            const k = localStorage.key(i);
            if (k) {
              if (k.startsWith(userPrefix)) {
                directCompleted.push(k.replace(userPrefix, ''));
              } else if (k.startsWith('beamforge_completed_ch') || k.startsWith('beamforge_completed_ps')) {
                // Legacy un-namespaced key that causes cross-user pollution - purge!
                keysToRemove.push(k);
              }
            }
          }
          keysToRemove.forEach((k) => {
            try { localStorage.removeItem(k); } catch {}
          });
        } catch {}

        if (cachedUser || directCompleted.length > 0) {
          const fallbackUser: UserProfile = currentUserId === 'guest'
            ? GUEST_USER
            : (DEFAULT_USERS[currentUserId] || {
                id: currentUserId,
                name: 'BEAM Explorer',
                isGuest: false,
                role: 'BEAM Newcomer',
                level: 1,
                avatarColor: '#3B82F6',
                bio: 'Exploring Erlang & OTP on the interactive BEAM platform.',
                completedLevelIds: [],
                totalXp: 0,
                unlockedSolutionLessonIds: [],
                lastActiveExercise: 'ch01-l01',
                streakDays: 1,
              });
          const baseUser = cachedUser || fallbackUser;
          const mergedInitialCompleted = Array.from(new Set([...(baseUser.completedLevelIds || []), ...directCompleted]));
          const fullUser: UserProfile = { ...baseUser, completedLevelIds: mergedInitialCompleted };
          set((state) => ({
            currentUser: fullUser,
            completedLevelIds: Array.from(new Set([...state.completedLevelIds, ...mergedInitialCompleted])),
            completedWithXpLevelIds: Array.from(new Set([...state.completedWithXpLevelIds, ...mergedInitialCompleted])),
            totalXp: Math.max(state.totalXp, fullUser.totalXp || 0),
            unlockedSolutionLessonIds: Array.from(new Set([...state.unlockedSolutionLessonIds, ...(fullUser.unlockedSolutionLessonIds || [])])),
            isHydrated: true,
          }));
        }

        // 2. Fetch authoritative progress directly from Neon DB backend
        const tzOffset = typeof window !== 'undefined' ? -new Date().getTimezoneOffset() : 0;
        const res = await fetch(`/api/user-progress?userId=${encodeURIComponent(currentUserId)}&tzOffset=${tzOffset}`);
        if (res.ok) {
          const data = await res.json();
          if (data.user) {
            const dbUser: UserProfile = data.user;
            const authoritativeCompleted: string[] = data.completedLevelIds || dbUser.completedLevelIds || [];
            const acceptedFiles: Record<string, Record<string, string>> = data.acceptedFiles || {};
            const cloudDrafts: Record<string, Record<string, string>> = data.drafts || {};

            // Immediate cross-device sync into user-scoped localStorage
            authoritativeCompleted.forEach((lid: string) => {
              try { localStorage.setItem(`beamforge_completed_${currentUserId}_${lid}`, 'true'); } catch {}
            });

            Object.entries(acceptedFiles).forEach(([exId, filesMap]) => {
              try {
                localStorage.setItem(`beamforge_accepted_${currentUserId}_${exId}`, JSON.stringify(filesMap));
              } catch {}
            });

            // Sync in-progress cloud drafts to localStorage if not locally present
            Object.entries(cloudDrafts).forEach(([exId, filesMap]) => {
              const draftKey = getUserDraftKey(currentUserId, exId);
              try {
                if (!localStorage.getItem(draftKey)) {
                  const draftList: WorkspaceFile[] = Object.entries(filesMap).map(([p, c]) => ({
                    path: p,
                    content: c,
                    name: p.split('/').pop() || p,
                    language: p.endsWith('.erl') ? 'erlang' : p.endsWith('.hrl') ? 'erlang' : 'plaintext',
                  }));
                  localStorage.setItem(draftKey, JSON.stringify(draftList));
                }
              } catch {}
            });

            set((state) => {
              // Authoritative completed & solution unlocks from Neon backend:
              const authoritativeUserCompleted = authoritativeCompleted;
              const mergedUnlockedSolutions = Array.isArray(dbUser.unlockedSolutionLessonIds)
                ? dbUser.unlockedSolutionLessonIds
                : state.unlockedSolutionLessonIds;
              const canonicalXp = dbUser.totalXp ?? (authoritativeUserCompleted.length * 100);

              // Never let 'BEAM Engineer' or stale fallback name overwrite a real Google user name!
              const resolvedName = (dbUser.name && dbUser.name !== 'BEAM Engineer' && dbUser.name !== 'Alpha Tester' && dbUser.name !== 'Guest Learner')
                ? dbUser.name
                : (state.currentUser?.name && state.currentUser.name !== 'BEAM Engineer' && state.currentUser.name !== 'Alpha Tester')
                ? state.currentUser.name
                : 'BEAM Explorer';

              const resolvedAvatarUrl = dbUser.avatarUrl || state.currentUser?.avatarUrl || undefined;
              const resolvedEmail = dbUser.email || state.currentUser?.email || undefined;
              const resolvedCustomAvatar = dbUser.customAvatarId || state.currentUser?.customAvatarId || undefined;

              const mergedUser: UserProfile = {
                ...state.currentUser,
                ...dbUser,
                name: resolvedName,
                avatarUrl: resolvedAvatarUrl,
                email: resolvedEmail,
                customAvatarId: resolvedCustomAvatar,
                completedLevelIds: authoritativeUserCompleted,
                totalXp: canonicalXp,
                unlockedSolutionLessonIds: mergedUnlockedSolutions,
              };

              // If the currently open exercise has accepted files in DB and current files are just unmodified starter code, hydrate them!
              let currentFiles = state.files;
              if (acceptedFiles[state.activeExerciseId]) {
                const acceptedMap = acceptedFiles[state.activeExerciseId];
                currentFiles = currentFiles.map((f) => ({
                  ...f,
                  content: acceptedMap[f.path] || f.content,
                }));
              } else if (cloudDrafts[state.activeExerciseId]) {
                // If not completed yet, but learner has a cloud draft from mobile/desktop, hydrate it!
                const draftMap = cloudDrafts[state.activeExerciseId];
                currentFiles = currentFiles.map((f) => ({
                  ...f,
                  content: draftMap[f.path] || f.content,
                }));
              }

              try {
                localStorage.setItem(`beamforge_user_${currentUserId}`, JSON.stringify(mergedUser));
                localStorage.setItem('beamforge_progress', JSON.stringify({
                  completedLevelIds: authoritativeUserCompleted,
                  totalXp: canonicalXp,
                  unlockedWorldIds: ['world-1-foundations'],
                  devModeUnlockedAll: false,
                  unlockedSolutionLessonIds: mergedUnlockedSolutions,
                }));
              } catch {}
              return {
                currentUser: mergedUser,
                completedLevelIds: authoritativeUserCompleted,
                completedWithXpLevelIds: authoritativeUserCompleted,
                totalXp: canonicalXp,
                unlockedSolutionLessonIds: mergedUnlockedSolutions,
                files: currentFiles,
                isHydrated: true,
              };
            });
          }
        }
      } catch (err) {
        console.warn('[Hydration] Notice:', err);
      } finally {
        set({ isHydrated: true });
      }
    },

    unlockSolutionForLesson: (lessonId: string) => {
      set((state) => {
        if (state.unlockedSolutionLessonIds.includes(lessonId)) return state;
        const next = [...state.unlockedSolutionLessonIds, lessonId];
        const updatedUser: UserProfile = {
          ...state.currentUser,
          unlockedSolutionLessonIds: next,
        };
        syncUserToStorageAndDb(updatedUser);
        return {
          unlockedSolutionLessonIds: next,
          currentUser: updatedUser,
        };
      });
    },

    toggleDevModeUnlockedAll: () => {
      // Explorer bypass permanently disabled
      set({ devModeUnlockedAll: false });
      if (typeof window !== 'undefined') {
        try {
          localStorage.removeItem('beamforge_dev_tester');
        } catch {}
      }
      get().addTerminalEntry({
        type: 'output',
        text: '[Curriculum Security] Progressive unlocking enforced. Complete each lesson in sequence to advance.',
      });
    },

    loadSolutionForActiveExercise: () => {
      const { activeExerciseId } = get();
      const lesson = getLessonById(activeExerciseId);
      if (lesson) {
        let currentFiles = get().files;
        if (currentFiles.length === 0 && (lesson.starterCode || lesson.solutionCode)) {
          const modMatch = (lesson.starterCode || lesson.solutionCode || '').match(/-module\s*\(\s*([a-zA-Z0-9_]+)\s*\)\s*\./);
          const modName = modMatch ? modMatch[1] : activeExerciseId.replace(/[^a-zA-Z0-9_]/g, '_');
          const fileName = `${modName}.erl`;
          currentFiles = [
            {
              path: `src/${fileName}`,
              name: fileName,
              content: lesson.starterCode || '',
            },
          ];
          set({
            files: currentFiles,
            activeFilePath: currentFiles[0].path,
            openTabPaths: [currentFiles[0].path],
          });
        }
        const solFiles = lesson.solutionFiles || (lesson.solutionCode ? { [currentFiles[0]?.path || 'src/solution.erl']: lesson.solutionCode } : {});
        set((state) => ({
          files: state.files.map((f) => {
            const solContent = solFiles[f.path]
              ?? solFiles[f.path.replace(/^src\//, '')]
              ?? solFiles['src/' + f.path]
              ?? (state.files.length === 1 && lesson.solutionCode ? lesson.solutionCode : undefined);
            if (solContent !== undefined) {
              return { ...f, content: solContent, isModified: true };
            }
            return f;
          }),
        }));
        get().addTerminalEntry({
          type: 'output',
          text: `[BeamForge] Loaded verified reference solution for Lesson ${lesson.id} (${lesson.title}).`,
        });
        if (wsMux.isConnected()) {
          const fileMap: Record<string, string> = {};
          get().files.forEach((f) => {
            fileMap[f.path] = solFiles[f.path] || f.content;
          });
          wsMux.syncFiles(fileMap);
        }
        return;
      }

      const level = getLevelById(activeExerciseId);
      if (level && level.solutionFiles) {
        set((state) => ({
          files: state.files.map((f) => {
            if (level.solutionFiles[f.path]) {
              return { ...f, content: level.solutionFiles[f.path], isModified: true };
            }
            return f;
          }),
        }));
        get().addTerminalEntry({
          type: 'output',
          text: `[BeamForge] Loaded verified reference solution for Level ${level.levelNumber} (${level.title}).`,
        });
        if (wsMux.isConnected()) {
          const fileMap: Record<string, string> = {};
          get().files.forEach((f) => {
            fileMap[f.path] = level.solutionFiles[f.path] || f.content;
          });
          wsMux.syncFiles(fileMap);
        }
      } else {
        get().addTerminalEntry({
          type: 'output',
          text: '[BeamForge] No solution available for this custom workspace.',
        });
      }
    },

    advanceToNextLevel: () => {
      const { activeExerciseId } = get();
      const nextId = getNextLevelId(activeExerciseId);
      if (nextId) {
        get().switchExercise(nextId);
        get().addTerminalEntry({
          type: 'output',
          text: `[BeamForge] Advancing to next level: ${nextId}`,
        });
      } else {
        get().addTerminalEntry({
          type: 'output',
          text: '[BeamForge] Congratulations! You have completed all 10 levels across all 5 Worlds!',
        });
      }
    },

    onLevelCompleted: (levelId: string) => {
      const {
        completedLevelIds,
        completedWithXpLevelIds,
        totalXp,
        unlockedWorldIds,
        devModeUnlockedAll,
        unlockedSolutionLessonIds,
        activeExerciseId,
        currentUser,
      } = get();

      const ch12MilestoneMatch = levelId.match(/^ch12-(?:l0([1-5])|m([1-5]))$/);
      const ch12MilestoneNum = ch12MilestoneMatch ? Number(ch12MilestoneMatch[1] || ch12MilestoneMatch[2]) : null;
      const canonicalLevelId = ch12MilestoneNum ? `ch12-m${ch12MilestoneNum}` : levelId;
      const isCh12SubMilestone = ch12MilestoneNum !== null;

      const level = getLevelById(canonicalLevelId) || getLevelById(levelId);
      const lessonObj = getLessonById(canonicalLevelId) || getLessonById(levelId);
      const isAlreadyCompleted =
        completedLevelIds.includes(canonicalLevelId) || completedLevelIds.includes(levelId);
      const isAlreadyCompletedWithXp =
        (completedWithXpLevelIds || []).includes(canonicalLevelId) ||
        (completedWithXpLevelIds || []).includes(levelId);
      const isCapstoneFinal =
        canonicalLevelId === 'ch12-capstone' || canonicalLevelId === 'ch12-m6' || canonicalLevelId === 'ch12-l06';
      // Opening a solution forfeits only that lesson's (or that milestone's) XP.
      const openedSolutions = (unlockedSolutionLessonIds || []).map(canonicalLessonId);
      const isSolutionUnlocked =
        openedSolutions.includes(canonicalLessonId(canonicalLevelId)) ||
        (!isCapstoneFinal && !isCh12SubMilestone && openedSolutions.includes(canonicalLessonId(activeExerciseId)));
      const isTesterMode = devModeUnlockedAll;

      // Sub-milestones (ch12-m1..ch12-m5) track granular mastery (50 XP each max when clean); ch12-capstone awards the capstone reward.
      const rawReward = lessonXpReward(canonicalLevelId);
      const effectiveXpReward = isTesterMode || isSolutionUnlocked || isAlreadyCompletedWithXp ? 0 : rawReward;

      const finalCompleted = isAlreadyCompleted ? [...completedLevelIds] : [...completedLevelIds, canonicalLevelId];
      if (isCapstoneFinal) {
        for (const mKey of ['ch12-m1', 'ch12-m2', 'ch12-m3', 'ch12-m4', 'ch12-m5', 'ch12-m6']) {
          if (!finalCompleted.includes(mKey)) finalCompleted.push(mKey);
        }
      }
      const finalCompletedWithXp =
        effectiveXpReward > 0 && !isAlreadyCompletedWithXp
          ? [...(completedWithXpLevelIds || []), canonicalLevelId]
          : [...(completedWithXpLevelIds || [])];

      const newXp = totalXp + effectiveXpReward;
      const roleObj = xpToRole(newXp);

      // Snapshot badges BEFORE updating
      const badgesBefore = BADGE_CATALOG.filter((b) => isBadgeUnlocked(b, currentUser, completedLevelIds));

      if (isTesterMode && !isAlreadyCompleted) {
        get().addTerminalEntry({
          type: 'output',
          text: '[Tester Mode] Level verified. XP reward frozen (0 XP added while Tester Mode is active).',
        });
      }

      // Fast-Track Assessment: If completing the final lesson of a chapter, auto-complete all earlier chapter lessons
      if (lessonObj && lessonObj.chapterNumber) {
        const chLessons = ALL_CURRICULUM_CHAPTERS[lessonObj.chapterNumber] || [];
        const isChapterFinal = chLessons.length > 0 && lessonObj.lessonNumber === chLessons.length;
        if (isChapterFinal) {
          const priorMissing: string[] = [];
          for (const l of chLessons) {
            if (!finalCompleted.includes(l.id)) {
              finalCompleted.push(l.id);
              priorMissing.push(l.id);
            }
          }
          if (priorMissing.length > 0) {
            get().addTerminalEntry({
              type: 'output',
              text: `[Fast-Track] Chapter ${lessonObj.chapterNumber} Problem Set mastered! ${priorMissing.length} earlier lessons auto-completed.`,
            });
          }
          get().addTerminalEntry({
            type: 'output',
            text: `[Achievement] Chapter ${lessonObj.chapterNumber} Mastered! New Badge Unlocked in Trophy Shelf.`,
          });
        }
      }

      // Daily Streak Calculation (timezone-aware optimistic update; server reconciles authoritatively)
      const tzOffset = typeof window !== 'undefined' ? -new Date().getTimezoneOffset() : 0;
      const todayStr = toLocalDayKey(new Date(), tzOffset) || new Date().toISOString().slice(0, 10);
      const yesterdayStr = shiftDayKey(todayStr, -1);
      const prevActivity = get().currentUser?.lastActivityDate;
      let newStreak = get().currentUser?.streakDays ?? 0;

      if (prevActivity === todayStr) {
        newStreak = Math.max(1, newStreak);
      } else if (prevActivity === yesterdayStr) {
        newStreak = Math.max(1, newStreak) + 1;
        get().addTerminalEntry({
          type: 'output',
          text: `[Streak Active] Daily streak extended to ${newStreak} days!`,
        });
      } else {
        newStreak = 1;
      }
      const newLongestStreak = Math.max(get().currentUser?.longestStreak ?? 0, newStreak);

      let newUnlockedWorlds = [...unlockedWorldIds];
      if (level) {
        const currentWorld = CURRICULUM_WORLDS.find((w) => w.id === level.worldId);
        if (currentWorld) {
          const worldLevelIds = currentWorld.levels.map((l) => l.id);
          const allWorldLevelsDone = worldLevelIds.every((lid) => finalCompleted.includes(lid));
          if (allWorldLevelsDone) {
            const nextWorldIndex = CURRICULUM_WORLDS.findIndex((w) => w.id === level.worldId) + 1;
            if (nextWorldIndex < CURRICULUM_WORLDS.length) {
              const nextWorld = CURRICULUM_WORLDS[nextWorldIndex];
              if (!newUnlockedWorlds.includes(nextWorld.id)) {
                newUnlockedWorlds.push(nextWorld.id);
                get().addTerminalEntry({
                  type: 'output',
                  text: `[WORLD UNLOCKED] You unlocked World ${nextWorld.worldNumber}: ${nextWorld.title}!`,
                });
              }
            }
          }
        }
      }

      const updatedUser: UserProfile = {
        ...get().currentUser,
        completedLevelIds: finalCompleted,
        totalXp: newXp,
        level: roleObj.level,
        role: roleObj.role,
        lastActiveExercise: levelId,
        streakDays: newStreak,
        longestStreak: newLongestStreak,
        lastActivityDate: todayStr,
      };
      syncUserToStorageAndDb(updatedUser);
      if (typeof window !== 'undefined') {
        try {
          localStorage.setItem(`beamforge_completed_${updatedUser.id}_${levelId}`, 'true');
        } catch {}
      }

      // Snapshot badges AFTER updating
      const badgesAfter = BADGE_CATALOG.filter((b) => isBadgeUnlocked(b, updatedUser, finalCompleted));
      const newlyEarnedBadges = badgesAfter.filter((b) => !badgesBefore.some((prev) => prev.id === b.id));

      const isMilestoneType =
        isCh12SubMilestone ||
        lessonObj?.lessonType === 'problem_set' ||
        lessonObj?.lessonType === 'incident_triage' ||
        lessonObj?.lessonType === 'capstone_studio' ||
        lessonObj?.chapterNumber === 12;

      // Next Lesson calculation for post-submission "Proceed to Next Lesson" toast
      const currIdx = ALL_LESSONS_FLAT.findIndex((l) => l.id === levelId);
      const nextLesson = currIdx >= 0 && currIdx < ALL_LESSONS_FLAT.length - 1 ? ALL_LESSONS_FLAT[currIdx + 1] : null;
      const isFinalCurriculumLesson =
        currIdx === ALL_LESSONS_FLAT.length - 1 ||
        canonicalLevelId === 'ch12-capstone' ||
        canonicalLevelId === 'ch12-m6' ||
        canonicalLevelId === 'ch12-l06';

      let toastPayload: SuccessToastData | null = null;
      if (nextLesson && !isFinalCurriculumLesson && !isCh12SubMilestone) {
        const isNewChapter = nextLesson.chapterNumber !== (lessonObj?.chapterNumber || 1);
        toastPayload = {
          lessonId: levelId,
          lessonTitle: lessonObj?.title || 'Lesson Completed',
          xpAwarded: effectiveXpReward,
          nextLessonId: nextLesson.id,
          nextLessonTitle: nextLesson.title,
          nextChapterNum: nextLesson.chapterNumber,
          nextLessonNum: nextLesson.lessonNumber,
          isNewChapter,
        };
      }

      if (newlyEarnedBadges.length > 0) {
        const primaryBadge = newlyEarnedBadges[0];
        set({
          completedLevelIds: finalCompleted,
          completedWithXpLevelIds: finalCompletedWithXp,
          totalXp: newXp,
          unlockedWorldIds: newUnlockedWorlds,
          currentUser: updatedUser,
          celebrationBadge: primaryBadge,
          isBadgeCelebrationOpen: true,
          isSuccessToastOpen: toastPayload !== null,
          successToastData: toastPayload,
        });
        triggerCelebrationConfetti('milestone');
        get().addTerminalEntry({
          type: 'output',
          text: `==> [Achievement] NEW BADGE UNLOCKED: ${primaryBadge.title}! Opened in Trophy Showcase.`,
        });
      } else {
        set({
          completedLevelIds: finalCompleted,
          completedWithXpLevelIds: finalCompletedWithXp,
          totalXp: newXp,
          unlockedWorldIds: newUnlockedWorlds,
          currentUser: updatedUser,
          isSuccessToastOpen: toastPayload !== null,
          successToastData: toastPayload,
        });
        if (isMilestoneType) {
          triggerCelebrationConfetti('milestone');
        } else {
          triggerCelebrationConfetti('micro');
        }
      }

      get().addTerminalEntry({
        type: 'output',
        text: isTesterMode
          ? `[Tester Mode] Level ${level?.levelNumber || levelId} verified! (+0 XP - Tester mode active). Total XP: ${newXp}`
          : isSolutionUnlocked
          ? `[Mastery] Level ${level?.levelNumber || levelId} passed! (+0 XP - Solution was viewed). Total XP: ${newXp}`
          : isAlreadyCompletedWithXp
          ? `[Mastery] Level ${level?.levelNumber || levelId} re-verified! (+0 XP - Already completed). Total XP: ${newXp}`
          : `[Mastery] Level ${level?.levelNumber || levelId} passed! (+${effectiveXpReward} XP). Total XP: ${newXp} [${roleObj.role}]`,
      });
    },

    wsStatus: wsMux.isConnected() ? 'connected' : 'disconnected',
    setWsStatus: (status) => set({ wsStatus: status }),
    isBackendOnline: true, // Optimistic default so button is never prematurely disabled
    checkBackendHealth: async (force?: boolean) => {
      if (typeof window === 'undefined') return true;
      // If already verified online and not forcing recheck, return cached online state
      if (get().isBackendOnline && !force) return true;
      try {
        const controller = new AbortController();
        const timer = setTimeout(() => controller.abort(), 20000); // 20s timeout accommodates Render cloud cold start
        const res = await fetch(`${getOrchestratorHttpUrl()}/health`, {
          signal: controller.signal,
          cache: 'no-store',
        });
        clearTimeout(timer);
        const online = res.ok;
        if (get().isBackendOnline !== online) {
          set({ isBackendOnline: online });
        }
        if (online) {
          healthRetryCount = 0;
        } else {
          scheduleBackendHealthRetry();
        }
        return online;
      } catch {
        if (get().isBackendOnline) {
          set({ isBackendOnline: false });
        }
        scheduleBackendHealthRetry();
        return false;
      }
    },

    activeExerciseId: defaultLesson ? defaultLesson.id : defaultEx.id,
    exercises: ALL_EXERCISES,
    files: initialFiles,
    activeFilePath: initialFiles[0]?.path || '',
    openTabPaths: initialFiles.slice(0, 2).map((f) => f.path),

    switchExercise: (id: string) => {
      const lesson = getLessonById(id);
      if (lesson) {
        let lessonFiles: WorkspaceFile[] = lesson.files && lesson.files.length > 0 ? [...lesson.files] : [];
        if (lessonFiles.length === 0 && (lesson.starterCode || lesson.solutionCode)) {
          const modMatch = (lesson.starterCode || lesson.solutionCode || '').match(/-module\s*\(\s*([a-zA-Z0-9_]+)\s*\)\s*\./);
          const modName = modMatch ? modMatch[1] : id.replace(/[^a-zA-Z0-9_]/g, '_');
          const fileName = `${modName}.erl`;
          lessonFiles = [
            {
              path: `src/${fileName}`,
              name: fileName,
              content: lesson.starterCode || '',
            },
          ];
        }

        const user = get().currentUser;
        let filesToMount = lessonFiles;
        if (user) {
          const userDraft = loadUserDraft(user.id, id);
          if (userDraft) {
            filesToMount = userDraft;
          } else if (typeof window !== 'undefined') {
            try {
              const acceptedRaw = localStorage.getItem(`beamforge_accepted_${user.id}_${id}`);
              if (acceptedRaw) {
                const acceptedMap = JSON.parse(acceptedRaw);
                filesToMount = lessonFiles.map((f) => ({
                  ...f,
                  content: acceptedMap[f.path] || f.content,
                }));
              }
            } catch {}
          }
        }

        set({
          activeExerciseId: id,
          activeChapter: lesson.chapterNumber,
          activeLesson: lesson.lessonNumber,
          files: filesToMount,
          activeFilePath: filesToMount[0]?.path || '',
          openTabPaths: filesToMount.map((f) => f.path),
          isSolutionVisible: false,
          runResult: null,
          verificationStages: [],
          lessonOutputTab: 'test_results',
          isLessonOutputOpen: false,
          activeSubmissionDetail: null,
          canUndoRestore: false,
          isSuccessToastOpen: false,
          successToastData: null,
        });

        get().fetchSubmissions(id);
        if (typeof window !== 'undefined') {
          try {
            localStorage.setItem('bf_last_active_exercise', id);
          } catch (_) {}
        }
        if (get().currentUser) {
          const updatedUser: UserProfile = {
            ...get().currentUser,
            lastActiveExercise: id,
          };
          syncUserToStorageAndDb(updatedUser);
          set({ currentUser: updatedUser });
        }
        get().addTerminalEntry({
          type: 'output',
          text: `==> Switched workspace to Lesson [${lesson.id}] Ch ${lesson.chapterNumber}.${lesson.lessonNumber}: ${lesson.title}`,
        });
        return;
      }

      const curriculumLevel = getLevelById(id);
      if (curriculumLevel) {
        set({
          activeExerciseId: id,
          files: curriculumLevel.files,
          activeFilePath: curriculumLevel.files[0]?.path || '',
          openTabPaths: curriculumLevel.files.slice(0, 2).map((f) => f.path),
          nodes: curriculumLevel.initialNodes || (id === 'otp-04-ets-heir-resilience' ? ALL_EXERCISES['otp-04-ets-heir-resilience']?.initialNodes : []),
          edges: curriculumLevel.initialEdges || (id === 'otp-04-ets-heir-resilience' ? ALL_EXERCISES['otp-04-ets-heir-resilience']?.initialEdges : []),
          pulses: [],
          selectedNodeId: null,
          verificationStages: curriculumLevel.verificationStages.map((s) => ({
            id: s.id as any,
            title: s.title,
            status: 'pending',
            assertionDetails: s.description,
            hintOnFail: s.hintOnFail,
          })),
          xmppState: curriculumLevel.initialXmppState || 'wait_for_stream',
          lessonOutputTab: 'test_results',
          isLessonOutputOpen: false,
        });
        if (typeof window !== 'undefined') {
          try {
            localStorage.setItem('bf_last_active_exercise', id);
          } catch (_) {}
        }
        if (get().currentUser) {
          const updatedUser: UserProfile = {
            ...get().currentUser,
            lastActiveExercise: id,
          };
          syncUserToStorageAndDb(updatedUser);
          set({ currentUser: updatedUser });
        }
        get().addTerminalEntry({
          type: 'output',
          text: `==> Switched workspace to Level [${curriculumLevel.levelNumber}] ${curriculumLevel.title}`,
        });
        return;
      }

      const ex = ALL_EXERCISES[id];
      if (!ex) return;
      set({
        activeExerciseId: id,
        files: ex.files,
        activeFilePath: ex.files[0].path,
        openTabPaths: [ex.files[0].path, ex.files[1]?.path || ex.files[0].path],
        nodes: ex.initialNodes,
        edges: ex.initialEdges,
        pulses: [],
        selectedNodeId: null,
        verificationStages: INITIAL_STAGES.map((s) => ({ ...s, status: 'pending', timeMs: undefined })),
        xmppState: ex.initialXmppState || 'wait_for_stream',
        lessonOutputTab: 'test_results',
        isLessonOutputOpen: false,
      });
      if (typeof window !== 'undefined') {
        try {
          localStorage.setItem('bf_last_active_exercise', id);
        } catch (_) {}
      }
      get().addTerminalEntry({
        type: 'output',
        text: `==> Switched workspace to exercise: [${ex.id}] ${ex.title}`,
      });
    },

    openFile: (path: string) => {
      const { openTabPaths } = get();
      if (!openTabPaths.includes(path)) {
        set({ openTabPaths: [...openTabPaths, path], activeFilePath: path });
      } else {
        set({ activeFilePath: path });
      }
    },

    closeTab: (path: string) => {
      const { openTabPaths, activeFilePath } = get();
      const nextTabs = openTabPaths.filter((p) => p !== path);
      let nextActive = activeFilePath;
      if (activeFilePath === path) {
        nextActive = nextTabs.length > 0 ? nextTabs[0] : '';
      }
      set({ openTabPaths: nextTabs, activeFilePath: nextActive });
    },

    updateFileContent: (path: string, content: string) => {
      const nextFiles = get().files.map((f) => (f.path === path ? { ...f, content, isModified: true } : f));
      // Invalidate stale test and verification results on code change
      set({
        files: nextFiles,
        runResult: null,
        verificationStages: [],
      });

      const user = get().currentUser;
      const exId = get().activeExerciseId;
      if (user && exId) {
        saveUserDraft(user.id, exId, nextFiles);
      }

      // Sync file change to Go orchestrator debounced so keystrokes never flood the WebSocket
      if (syncFilesTimer) {
        clearTimeout(syncFilesTimer);
      }
      if (wsMux.isConnected()) {
        const fileMap: Record<string, string> = {};
        nextFiles.forEach((f) => {
          fileMap[f.path] = f.content;
        });
        syncFilesTimer = setTimeout(() => {
          syncFilesTimer = null;
          if (wsMux.isConnected()) {
            wsMux.syncFiles(fileMap);
          }
        }, 1200);
      }
    },

    resetWorkspace: () => {
      const { activeExerciseId } = get();
      get().switchExercise(activeExerciseId);
    },

    // Submissions & User-Scoped History Implementation
    submissions: [],
    isLoadingSubmissions: false,
    activeSubmissionDetail: null,
    setActiveSubmissionDetail: (sub: UserSubmissionRecord | null) => set({ activeSubmissionDetail: sub }),
    canUndoRestore: false,

    fetchSubmissions: async (targetExerciseId?: string) => {
      const exerciseId = targetExerciseId || get().activeExerciseId;
      const user = get().currentUser;
      if (!user || !exerciseId) return;

      // Check local cache first for instant UI response
      if (typeof window !== 'undefined') {
        try {
          const cached = localStorage.getItem(`beamforge_submissions_${user.id}_${exerciseId}`);
          if (cached) {
            set({ submissions: JSON.parse(cached) });
          }
        } catch {}
      }

      set({ isLoadingSubmissions: true });
      try {
        const res = await fetch(`/api/user-progress?mode=submissions&userId=${user.id}&exerciseId=${exerciseId}`);
        if (res.ok) {
          const data = await res.json();
          const subs: UserSubmissionRecord[] = data.submissions || [];
          set({ submissions: subs, isLoadingSubmissions: false });
          if (typeof window !== 'undefined') {
            try {
              localStorage.setItem(`beamforge_submissions_${user.id}_${exerciseId}`, JSON.stringify(subs));
            } catch {}
          }
        } else {
          set({ isLoadingSubmissions: false });
        }
      } catch {
        set({ isLoadingSubmissions: false });
      }
    },

    recordSubmission: async (payload: Omit<UserSubmissionRecord, 'id' | 'createdAt'>) => {
      const subId = `sub_${Date.now()}_${Math.random().toString(36).substring(2, 7)}`;
      const createdAt = new Date().toISOString();

      // Sanitize and truncate any massive compiler/syntax output to protect localStorage quota & DB size
      const sanitizedStages = (payload.stagesSummary || []).map((st) => ({
        ...st,
        details: typeof st.details === 'string' && st.details.length > 1500
          ? st.details.slice(0, 1500) + '... [truncated]'
          : st.details,
      }));

      const newRecord: UserSubmissionRecord = {
        ...payload,
        stagesSummary: sanitizedStages,
        id: subId,
        createdAt,
      };

      // Prepend to current submissions list
      set((state) => {
        const next = [newRecord, ...state.submissions.filter((s) => s.id !== subId)];
        if (typeof window !== 'undefined') {
          try {
            // Keep at most latest 10 submissions in localStorage to protect 5MB quota
            localStorage.setItem(
              `beamforge_submissions_${payload.userId}_${payload.exerciseId}`,
              JSON.stringify(next.slice(0, 10))
            );
          } catch {}
        }
        return { submissions: next };
      });

      // If passed, save as latest accepted solution snapshot
      if (payload.status === 'passed' && typeof window !== 'undefined') {
        try {
          localStorage.setItem(
            `beamforge_accepted_${payload.userId}_${payload.exerciseId}`,
            JSON.stringify(payload.files)
          );
        } catch {}
      }

      // Persist to Neon DB with immediate authoritative reconciliation
      try {
        const tzOffsetMinutes = typeof window !== 'undefined' ? -new Date().getTimezoneOffset() : 0;
        const res = await fetch('/api/user-progress', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            action: 'record_submission',
            submission: newRecord,
            tzOffsetMinutes,
          }),
        });
        if (res.ok) {
          const data = await res.json();
          if (data.completedLevelIds && Array.isArray(data.completedLevelIds)) {
            set((state) => ({
              completedLevelIds: Array.from(new Set([...state.completedLevelIds, ...data.completedLevelIds])),
              totalXp: data.totalXp ? Math.max(state.totalXp, data.totalXp) : state.totalXp,
              currentUser: data.user ? { ...state.currentUser, ...data.user } : state.currentUser,
            }));
            data.completedLevelIds.forEach((lid: string) => {
              try { localStorage.setItem(`beamforge_completed_${payload.userId}_${lid}`, 'true'); } catch {}
            });
          }
        }
      } catch (err) {
        console.warn('[Submissions] Neon DB sync notice:', err);
      }
    },

    restoreSubmissionToEditor: (sub: UserSubmissionRecord) => {
      const user = get().currentUser;
      const exId = get().activeExerciseId;
      const currentFiles = get().files;

      // 1. Save pre-restore backup of the current uncommitted files
      if (user && exId && currentFiles.length > 0) {
        saveUserDraftBackup(user.id, exId, currentFiles);
      }

      const fileMap = sub.files || {};
      const fileMapKeys = Object.keys(fileMap);

      const restoredFiles: WorkspaceFile[] = currentFiles.map((f) => {
        // 1. Direct path match
        if (fileMap[f.path]) {
          return { ...f, content: fileMap[f.path], isModified: true };
        }
        // 2. Basename match
        const matchingKey = fileMapKeys.find((k) => k.endsWith(f.name));
        if (matchingKey) {
          return { ...f, content: fileMap[matchingKey], isModified: true };
        }
        // 3. Single-file fallback
        if (currentFiles.length === 1 && fileMapKeys.length === 1) {
          return { ...f, content: fileMap[fileMapKeys[0]], isModified: true };
        }
        return f;
      });

      set({ files: restoredFiles, canUndoRestore: true });
      if (user && exId) {
        saveUserDraft(user.id, exId, restoredFiles);
      }

      get().addTerminalEntry({
        type: 'output',
        text: `[Submission Restored] Editor updated with snapshot from ${new Date(sub.createdAt).toLocaleTimeString()} (${sub.status.toUpperCase()}, Score: ${sub.score}). Click 'Undo' if you want your previous edits back.`,
      });
    },

    undoRestore: () => {
      const user = get().currentUser;
      const exId = get().activeExerciseId;
      if (!user || !exId) return;
      const backup = loadUserDraftBackup(user.id, exId);
      if (backup && backup.length > 0) {
        set({ files: backup, canUndoRestore: false });
        saveUserDraft(user.id, exId, backup);
        clearUserDraftBackup(user.id, exId);
        get().addTerminalEntry({
          type: 'output',
          text: `[Restore Undone] Workspace reverted to your previous uncommitted code.`,
        });
      }
    },

    clearUndoRestore: () => {
      const user = get().currentUser;
      const exId = get().activeExerciseId;
      if (user && exId) {
        clearUserDraftBackup(user.id, exId);
      }
      set({ canUndoRestore: false });
    },

    resetCurrentExerciseToStarter: () => {
      const user = get().currentUser;
      const exId = get().activeExerciseId;
      if (user && exId) {
        clearUserDraft(user.id, exId);
        if (typeof window !== 'undefined') {
          try {
            localStorage.removeItem(`beamforge_accepted_${user.id}_${exId}`);
          } catch {}
        }
      }
      get().resetWorkspace();
      get().addTerminalEntry({
        type: 'output',
        text: `[Template Reset] Workspace reset to starter code for ${exId}.`,
      });
    },

    // UI Layout
    isCommandPaletteOpen: false,
    setCommandPaletteOpen: (open) => set({ isCommandPaletteOpen: open }),

    // Live Graph
    nodes: defaultEx.initialNodes,
    edges: defaultEx.initialEdges,
    pulses: [],
    selectedNodeId: '<0.142.0>',
    setSelectedNodeId: (id) => set({ selectedNodeId: id }),
    updateNodePosition: (id, x, y) => {
      set((state) => ({
        nodes: state.nodes.map((n) => (n.id === id ? { ...n, x, y } : n)),
      }));
    },

    // Terminal
    terminalEntries: INITIAL_TERMINAL,
    addTerminalEntry: (entry) => {
      const now = new Date();
      const timestamp = `${now.getHours().toString().padStart(2, '0')}:${now.getMinutes().toString().padStart(2, '0')}:${now.getSeconds().toString().padStart(2, '0')}`;
      const newEntry: TerminalEntry = {
        ...entry,
        id: `term-${Date.now()}-${Math.random().toString(36).substr(2, 5)}`,
        timestamp,
      };
      set((state) => ({ terminalEntries: [...state.terminalEntries, newEntry] }));
    },

    executeTerminalCommand: (cmd: string) => {
      const trimmed = cmd.trim();
      if (!trimmed) return;
      get().addTerminalEntry({ type: 'input', text: trimmed });

      // Route over WebSocket to live Erlang runtime if connected
      if (wsMux.isConnected()) {
        wsMux.sendTerminalCommand(trimmed);
        return;
      }

      // Offline simulation fallback
      const cleanCmd = trimmed.replace(/\.$/, '');
      if (cleanCmd === 'help') {
        get().addTerminalEntry({
          type: 'output',
          text: `Erlang Shell Helper:
  - session_cache:get_session(<<"user_42">>).
  - session_cache:put_session(<<"user_42">>, #{status => online}).
  - exit(whereis(session_cache), kill).
  - sys:get_state(session_cache).
  - observer_cli:start().
  - clear.`,
        });
      } else if (cleanCmd.includes('get_session')) {
        get().addTerminalEntry({
          type: 'output',
          text: '{ok, #{status => online, role => <<"admin">>, last_seen => 1716542100}}',
        });
      } else if (cleanCmd.includes('put_session')) {
        get().addTerminalEntry({ type: 'output', text: 'ok' });
      } else if (cleanCmd.includes('exit(') && cleanCmd.includes('kill')) {
        get().killProcess('<0.142.0>');
      } else if (cleanCmd.includes('get_state')) {
        const targetNode = get().nodes.find((n) => n.id === '<0.142.0>');
        get().addTerminalEntry({
          type: 'output',
          text: targetNode ? targetNode.stateTerm : '{error, process_not_found}',
        });
      } else if (cleanCmd === 'observer_cli:start') {
        get().addTerminalEntry({
          type: 'output',
          text: '| System: Erlang/OTP 29 | Schedulers: 4/4 | Procs: 142/32768 | Atom: 18241/262144 | Memory: 42.1MB |',
        });
      } else if (cleanCmd === 'clear') {
        set({ terminalEntries: [] });
      } else {
        get().addTerminalEntry({
          type: 'output',
          text: `ok (simulated evaluation of: ${trimmed})`,
        });
      }
    },

    clearTerminal: () => set({ terminalEntries: [] }),

    // Verification Pipeline
    isVerifying: false,
    verificationStages: [],
    runVerificationSuite: async (overrideExerciseId?: string, overrideFiles?: Record<string, string>) => {
      set({
        isVerifying: true,
        runResult: null,
        verificationStages: [],
        lessonOutputTab: 'verification',
        isLessonOutputOpen: true,
        isSuccessToastOpen: false,
        successToastData: null,
      });
      get().addTerminalEntry({
        type: 'output',
        text: '==> [bf_grader] Initializing verification pipeline...',
      });

      const activeId = overrideExerciseId || get().activeExerciseId;
      const lesson = getLessonById(activeId);
      const visibleTestInputs = (lesson?.visibleTestCases || []).map((tc) => ({
        id: tc.id,
        call_str: tc.erlangCall || tc.callStr || '',
        expected: tc.expectedOutput || '',
        title: tc.title || '',
      }));

      const fileMap: Record<string, string> = overrideFiles && Object.keys(overrideFiles).length > 0 ? overrideFiles : {};
      if (Object.keys(fileMap).length === 0) {
        get().files.forEach((f) => {
          fileMap[f.path] = f.content;
        });
      }

      activeVerifyFiles = { ...fileMap };
      const runHttpVerify = async () => {
        activeVerifyMode = 'http';
        activeVerifyWsId = null;
        clearVerifyTimers();
        const verifyController = new AbortController();
        const verifyTimeout = setTimeout(() => verifyController.abort(), 55000);
        try {
          const res = await fetch(`${getOrchestratorHttpUrl()}/api/v1/verify`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            signal: verifyController.signal,
            body: JSON.stringify({
              exercise_id: activeId,
              session_id: createUniqueSessionId(`verify-${activeId}`),
              files: fileMap,
              visible_tests: visibleTestInputs,
            }),
          });
          clearTimeout(verifyTimeout);
          if (res.ok) {
            const report = await res.json();
            activeVerifyMode = 'none';
            applyVerificationReport(report, activeId, fileMap);
            return;
          } else {
            let errText = `HTTP ${res.status}`;
            try {
              const errJson = await res.json();
              if (errJson?.error) errText = String(errJson.error);
            } catch {}
            throw new Error(errText);
          }
        } catch (e: any) {
          clearTimeout(verifyTimeout);
          activeVerifyMode = 'none';
          const isAbort = e?.name === 'AbortError';
          if (!isAbort) {
            scheduleBackendHealthRetry();
          }
          const errMessage = e?.message || 'Unknown connection error';
          set({
            isBackendOnline: isAbort ? get().isBackendOnline : false,
            isVerifying: false,
            verificationStages: [
              {
                id: 'compile_and_typecheck',
                title: isAbort ? 'Verification Timed Out' : '1. Backend Runtime Connection',
                status: 'failed',
                timeMs: 0,
                assertionDetails: isAbort
                  ? 'Verification timed out after 55s while waiting for BEAM grading (cloud worker waking or busy). Please click Submit again.'
                  : `Cannot complete verification with Go Orchestrator (${getOrchestratorHttpUrl()}): ${errMessage}`,
                hintOnFail: 'Wait a few seconds for Render cold start to finish, or ensure the local Go Orchestrator is running.',
              },
            ],
            beamFootprint: null,
          });
          get().addTerminalEntry({
            type: 'error',
            text: isAbort
              ? '==> [bf_grader] Verification timed out after 55s waiting for backend worker. Please retry Submit.'
              : `==> [bf_grader] VERIFICATION ABORTED: ${errMessage}`,
          });
          return;
        }
      };

      // Prefer WebSocket when healthy, but fall back automatically to HTTP /api/v1/verify if no ack arrives within 6s
      if (wsMux.isConnected()) {
        clearVerifyTimers();
        if (syncFilesTimer) {
          clearTimeout(syncFilesTimer);
          syncFilesTimer = null;
        }
        const wsReqId = wsMux.triggerLiveVerification(activeId, fileMap, visibleTestInputs);
        if (wsReqId) {
          activeVerifyMode = 'ws';
          activeVerifyWsId = wsReqId;
          let fallbackTriggered = false;
          const triggerHttpFallback = () => {
            if (fallbackTriggered || activeVerifyMode !== 'ws' || !get().isVerifying) return;
            fallbackTriggered = true;
            clearVerifyTimers();
            activeVerifyMode = 'http';
            activeVerifyWsId = null;
            wsMux.disconnect();
            setTimeout(() => wsMux.connect(), 500);
            void runHttpVerify();
          };
          activeVerifyFallbackFn = triggerHttpFallback;
          verifyAckTimer = setTimeout(triggerHttpFallback, 6000);
          verifyWatchdogTimer = setTimeout(() => {
            verifyWatchdogTimer = null;
            if (activeVerifyMode === 'ws' && get().isVerifying) {
              activeVerifyMode = 'none';
              activeVerifyWsId = null;
              clearVerifyTimers();
              set({
                isVerifying: false,
                verificationStages: [
                  {
                    id: 'compile_and_typecheck',
                    title: 'Verification Request Timed Out',
                    status: 'failed',
                    timeMs: 0,
                    assertionDetails: 'Grading did not finish within 58s over WebSocket (cloud worker may be waking from sleep or overloaded). Please click Submit again.',
                  },
                ],
              });
              get().addTerminalEntry({
                type: 'error',
                text: '==> [bf_grader] Timed out waiting 58s for WebSocket verification response. Please retry Submit.',
              });
            }
          }, 58000);
          return;
        }
      }

      await runHttpVerify();
    },

    // XMPP Inspector
    xmppState: 'wait_for_stream',
    socketMode: '{active, once}',
    xmppStanzas: INITIAL_XMPP_STANZAS,
    setSocketMode: (mode) => set({ socketMode: mode }),

    sendFragmentedXmlPacket: () => {
      if (wsMux.isConnected()) {
        wsMux.triggerLiveXmppHandshake();
        return;
      }

      // Offline Simulation Fallback
      const now = new Date().toISOString().substring(11, 23);
      const fragId = `frag-${Date.now()}`;
      
      const frag1: XmppStanza = {
        id: `${fragId}-1`,
        direction: 'in',
        timestamp: now,
        rawXml: "<stream:st",
        description: 'TCP Packet #1: Fragmented opening tag',
      };
      set((state) => ({
        xmppStanzas: [frag1, ...state.xmppStanzas],
        pulses: [
          ...state.pulses,
          {
            id: `p-${Date.now()}`,
            source: '<0.211.0>',
            target: '<0.212.0>',
            label: 'TCP: <stream:st (10 B)',
            kind: 'xmpp_stanza',
            progress: 0,
          },
        ],
      }));

      setTimeout(() => {
        const now2 = new Date().toISOString().substring(11, 23);
        const frag2: XmppStanza = {
          id: `${fragId}-2`,
          direction: 'in',
          timestamp: now2,
          rawXml: "ream to='localhost' xmlns='jabber:client'>",
          description: 'TCP Packet #2: Coalesced remainder',
        };
        const responseStanza: XmppStanza = {
          id: `${fragId}-3`,
          direction: 'out',
          timestamp: now2,
          rawXml: "<stream:features><mechanisms xmlns='urn:ietf:params:xml:ns:xmpp-sasl'><mechanism>PLAIN</mechanism></mechanisms></stream:features>",
          description: 'C2S gen_statem buffer resolved stream and advertised SASL features',
        };

        set((state) => ({
          xmppState: 'wait_for_features',
          xmppStanzas: [responseStanza, frag2, ...state.xmppStanzas],
          pulses: [
            ...state.pulses,
            {
              id: `p-${Date.now()}-2`,
              source: '<0.212.0>',
              target: '<0.211.0>',
              label: '<stream:features> (SASL)',
              kind: 'xmpp_stanza',
              progress: 0,
            },
          ],
        }));

        get().addTerminalEntry({
          type: 'output',
          text: `[xmpp_c2s_statem] State transition: wait_for_stream -> wait_for_features. Socket {active, once} re-armed.`,
        });
      }, 400);
    },

    // Interactive Chaos Actions
    killProcess: (pid: string) => {
      if (wsMux.isConnected()) {
        wsMux.triggerLiveKillProcess(pid);
      }

      const node = get().nodes.find((n) => n.id === pid);
      if (!node) return;

      const crashPulse: BeamPulse = {
        id: `kill-${Date.now()}`,
        source: '<0.140.0>',
        target: pid,
        label: 'exit(Pid, kill)',
        kind: 'exit_signal',
        progress: 0,
      };

      set((state) => ({
        nodes: state.nodes.map((n) => (n.id === pid ? { ...n, status: 'crashed' } : n)),
        pulses: [...state.pulses, crashPulse],
      }));

      get().addTerminalEntry({
        type: 'otp_report',
        text: `=SUPERVISOR REPORT====
    supervisor: {local,session_sup}
    errorContext: child_terminated
    reason: killed
    offender: [{pid,${pid}},{id,${node.name}},{mfargs,{${node.name},start_link,[]}},{restart_type,permanent}]`,
      });

      const etsNode = get().nodes.find((n) => n.kind === 'ets_table');
      const tableMgr = get().nodes.find((n) => n.name === 'table_manager');

      if (etsNode && tableMgr) {
        setTimeout(() => {
          set((state) => ({
            edges: state.edges.map((e) =>
              e.relation === 'ets_owner' ? { ...e, source: tableMgr.id } : e
            ),
            pulses: [
              ...state.pulses,
              {
                id: `heir-${Date.now()}`,
                source: pid,
                target: tableMgr.id,
                label: "'ETS-TRANSFER' (124 items)",
                kind: 'ets_transfer',
                progress: 0,
              },
            ],
          }));

          get().addTerminalEntry({
            type: 'output',
            text: `==> [table_manager] Received {'ETS-TRANSFER', session_tab, ${pid}, {reclaimed_from, ${pid}}}. Protecting cache entries.`,
          });
        }, 200);
      }

      setTimeout(() => {
        const newPid = `<0.${Math.floor(180 + Math.random() * 40)}.0>`;
        set((state) => ({
          nodes: state.nodes.map((n) =>
            n.id === pid
              ? {
                  ...n,
                  id: newPid,
                  status: 'running',
                  reductions: 120,
                  mailboxLen: 0,
                  stateTerm: `{state, session_tab, <0.141.0>}`,
                }
              : n
          ),
          edges: state.edges.map((e) => {
            if (e.target === pid) return { ...e, target: newPid };
            if (e.source === pid) return { ...e, source: newPid };
            if (e.relation === 'ets_owner') return { ...e, source: newPid };
            return e;
          }),
          pulses: [
            ...state.pulses,
            {
              id: `restart-${Date.now()}`,
              source: '<0.140.0>',
              target: newPid,
              label: `spawn: ${node.name}`,
              kind: 'cast',
              progress: 0,
            },
          ],
        }));

        get().addTerminalEntry({
          type: 'output',
          text: `==> [session_sup] Child ${node.name} restarted with new PID ${newPid}. ETS table #Ref<0.42.1> reclaimed via heir handover.`,
        });
      }, 700);
    },

    sendTestMessage: (targetPid: string, payload: string) => {
      const node = get().nodes.find((n) => n.id === targetPid);
      if (!node) return;

      const pulse: BeamPulse = {
        id: `msg-${Date.now()}`,
        source: '<0.140.0>',
        target: targetPid,
        label: payload,
        kind: 'call',
        progress: 0,
      };

      set((state) => ({
        nodes: state.nodes.map((n) =>
          n.id === targetPid
            ? {
                ...n,
                reductions: n.reductions + 28,
                mailboxLen: Math.max(0, n.mailboxLen + 1),
                heapBytes: n.heapBytes + 64,
              }
            : n
        ),
        pulses: [...state.pulses, pulse],
      }));

      get().addTerminalEntry({
        type: 'output',
        text: `gen_server:call(${targetPid}, ${payload}) -> ok.`,
      });

      setTimeout(() => {
        set((state) => ({
          nodes: state.nodes.map((n) =>
            n.id === targetPid ? { ...n, mailboxLen: Math.max(0, n.mailboxLen - 1) } : n
          ),
          pulses: state.pulses.filter((p) => p.id !== pulse.id),
        }));
      }, 1500);
    },

    injectMailboxFlood: (targetPid: string) => {
      const node = get().nodes.find((n) => n.id === targetPid);
      if (!node) return;

      set((state) => ({
        nodes: state.nodes.map((n) =>
          n.id === targetPid
            ? {
                ...n,
                status: 'warning',
                mailboxLen: 4200,
                heapBytes: n.heapBytes + 148000,
                reductions: n.reductions + 18500,
              }
            : n
        ),
        pulses: [
          ...state.pulses,
          {
            id: `flood-${Date.now()}`,
            source: '<0.211.0>',
            target: targetPid,
            label: 'FLOOD: 4,200 stanzas',
            kind: 'xmpp_stanza',
            progress: 0,
          },
        ],
      }));

      get().addTerminalEntry({
        type: 'error',
        text: `** [bf_tracer] ALERT: Mailbox flood backpressure detected on ${targetPid} (queue_len=4200)! Process at risk of OOM. Socket must use {active, once} flow control.`,
      });
    },
  };
});

if (typeof window !== 'undefined') {
  (window as any).useWorkspaceStore = useWorkspaceStore;

  // Immediate synchronous local progress hydration on client initial load:
  // Guarantees active user's completedLevelIds is populated from local storage synchronously
  // before component mount, eliminating hydration race conditions while isolating to active user.
  try {
    const currentUid = localStorage.getItem('bf_current_user_id') || 'guest';
    const immediateCompleted = getSynchronousCompletedLevelIds([], currentUid);
    if (immediateCompleted.length > 0) {
      useWorkspaceStore.setState({
        completedLevelIds: immediateCompleted,
        completedWithXpLevelIds: immediateCompleted,
      });
    }
  } catch {}

  // Post-mount theme sync: deterministic 'light' on SSR ensures matching hydration.
  // Immediate post-hydration microtask applies stored dark preference if present.
  setTimeout(() => {
    try {
      const stored = localStorage.getItem('bf_theme');
      if (stored === 'dark' && useWorkspaceStore.getState().theme !== 'dark') {
        useWorkspaceStore.getState().setTheme('dark');
      }
      const storedWrap = localStorage.getItem('beamforge_editor_word_wrap');
      if ((storedWrap === 'on' || storedWrap === 'off') && useWorkspaceStore.getState().editorWordWrap !== storedWrap) {
        useWorkspaceStore.getState().setEditorWordWrap(storedWrap as 'on' | 'off');
      }
    } catch {}
  }, 0);

  // Mobile screen wake-up & browser tab focus auto-sync
  let lastAutoSyncTimestamp = 0;
  const triggerAutoSync = () => {
    const now = Date.now();
    // Throttle to at most once every 5 seconds
    if (now - lastAutoSyncTimestamp > 5000) {
      lastAutoSyncTimestamp = now;
      try {
        useWorkspaceStore.getState().hydrateFromStorageAndDb();
      } catch {}
    }
  };

  document.addEventListener('visibilitychange', () => {
    if (document.visibilityState === 'visible') {
      triggerAutoSync();
    }
  });

  window.addEventListener('focus', () => {
    triggerAutoSync();
  });
}
