'use client';

import React, { useState, useRef, useEffect } from 'react';
import Link from 'next/link';
import { useRouter, usePathname } from 'next/navigation';
import {
  Zap,
  BookOpen,
  Compass,
  AlertTriangle,
  Menu,
  X,
  ChevronLeft,
  ChevronRight,
  ChevronDown,
  Sun,
  Moon,
  CheckCircle2,
  Flame,
  RotateCcw,
  Trophy,
  Settings,
  Trash2,
  Lock,
  Award,
  Sparkles,
  User,
  LogOut,
  Check,
} from 'lucide-react';
import { BeamForgeLogo } from './BeamForgeLogo';
import { UserAvatar } from './UserAvatar';
import { useWorkspaceStore } from '../../state/useWorkspaceStore';
import { ALL_CURRICULUM_CHAPTERS, getLessonById } from '../../data/curriculumCatalog';
import { DEFAULT_USERS, UserProfile, xpToRole, GUEST_USER } from '../../types/user';
import { authClient } from '../../lib/auth/client';
import { LeaderboardDrawer } from '../workspace/LeaderboardDrawer';
import { PrerequisiteModal } from '../workspace/PrerequisiteModal';
import { AuthModal } from '../workspace/AuthModal';
import { checkLessonAccess, LessonPrerequisiteInfo } from '../../lib/curriculumAccess';

// ── Chapter metadata for the 12-chapter curriculum ──────────────────────────
export { CHAPTERS } from '../../data/chapterMeta';
import { CHAPTERS } from '../../data/chapterMeta';

// 8 lessons in Ch. 1, expandable across curriculum
export const LESSONS_PER_CHAPTER: Record<number, string[]> = {
  1: [
    'Welcome to Erlang, The BEAM VM & Expression Syntax',
    "Numbers, Booleans & Erlang's Comparison Operators",
    'Variables, Single Assignment & The = Pattern Match Operator',
    'Atoms & Tuples: Modeling Structured Telecom Events',
    'Lists, Cons Cells [H | T] & Character Codepoints',
    'Modules, Exports, Function Arity & Compile-Time Macros',
    'Multi-Clause Functions & The Punctuation Triad (, ; .)',
    'Problem Set: Telecom CDR Packet Classifier & Billing Engine',
  ],
  2: [
    'Deep Pattern Matching & Simultaneous Aliasing',
    'Guard Clauses (when) & Silent Guard Failure',
    'Branching Inside Bodies: case...of vs if...end',
    'Thinking Recursively (Part 1): Searching Lists of Tuples',
    'Body Recursion vs Tail-Call Optimization (TCO)',
    'The List Accumulator Pattern & lists:reverse/1',
    'Thinking Recursively (Part 2): Updating Tuples & Dual Accumulators',
    'Problem Set: Real-World Inventory Order Processor',
  ],
  3: [
    'First-Class Functions: Anonymous Closures & Captures',
    'Transforming & Filtering Collections (lists:map, filter, filtermap)',
    'Boolean Predicates & Single-Pass Partitioning (lists:all, any, partition)',
    'Folding & State Aggregation (lists:foldl vs lists:foldr)',
    'Keyed Tuple Lists (lists:keyfind, keystore) & proplists',
    'List Comprehensions, Pattern Filtering & Joins',
    'Problem Set: Refactoring Inventory Analytics & SLA Log Aggregator',
  ],
  4: [
    'Maps (#{}): Association (=>), Exact Matching (:=) & Internal Engines',
    'The maps Standard Library (get/3, find/2, update_with/4, merge/2, fold/3)',
    'Records (-record): Compile-Time Tuple Sugar & #rec.field Indices',
    'Binaries (<<...>>) vs CharLists, UTF-8 & Zero-Copy IOLists',
    'Bit Syntax (<<Val:Size/Specs>>): Protocol Packing & Endianness',
    'Binary Scanning (binary:split, match) & Binary Comprehensions',
    'Under the Hood: ProcBin Binaries & Sub-Binary Memory Safety (binary:copy)',
    'Problem Set: Binary Network Packet & TLV Frame Parser',
  ],
  5: [
    'Lightweight BEAM Processes vs OS Threads',
    'Spawning, PIDs & Asynchronous Send (!)',
    'Selective receive & Mailbox Timeouts',
    'Maintaining State with Actor Loops',
    'Process Registry & make_ref() Correlation',
    'Assignment: Concurrent Bank Ledger & Order Actor',
    'Incident #101: Unbounded Mailbox Memory Leak',
  ],
  6: [
    'Sequential Exceptions: throw, error, exit & Pattern Matching try...catch',
    'Safe Operations & Return Values ({ok, Val} | {error, Reason}) vs. Exceptions',
    'Guaranteed Resource Cleanup with try...of...catch...after & Boundary Deserialization',
    'Bidirectional Process Links (link/1, spawn_link/1) & Normal vs. Abnormal Exit Signals',
    'Trapping Exits (process_flag(trap_exit, true)), The Exit Signal Truth Table & Untrappable kill',
    'Unidirectional Monitors (erlang:monitor/2, spawn_monitor/1), \'DOWN\' Messages & The noproc Invariant',
    'Race Conditions & Mailbox Hygiene: Why demonitor(Ref, [flush]) is Mandatory',
    'Architectural Decision Lab (Links vs. Monitors) & Building my_gen_server:call/3',
    'Incident #102: Hanging Client Calls When Worker Crashes Mid-Request',
    'Chapter 6 Mini-Capstone: The Resilient Payment Gateway, Watcher & Idempotent Store',
  ],
  7: [
    'From my_gen_server to OTP gen_server & sys:get_state/1 Introspection',
    'gen_server Essentials: start_link, Synchronous call & Async cast',
    'Non-Blocking Init with handle_continue & Periodic handle_info Timers',
    'Async Worker Offloading with gen_server:reply/2 & Process Hibernation',
    'gen_statem: Protocol & Circuit Breaker State Machines',
    'gen_event: Decoupled Event Buses & Security Audit Loggers',
    'Incident #103: Slow gen_server:init/1 Blocking Supervisor Startup',
    'Chapter 7 Problem Set: API Gateway Token-Bucket Rate Limiter',
  ],
  8: [
    'Supervisor Flags & Restart Strategies',
    'Child Specifications & Restart Types',
    'Restart Intensity Blizzards & Escalation',
    'Dynamic Worker Supervision (simple_one_for_one)',
    'OTP Applications & Runtime Config',
    'Incident #104: Broken Supervision Strategy',
    'Assignment: Fault-Isolated Checkout Tree',
  ],
  9: [
    'ETS Fundamentals: Table Types, keypos & Atomic Counters',
    'ETS Pattern Matching, Match Specs & protected Reads',
    'Surviving Worker Crashes: The ETS Heir Handshake',
    'Distributed Erlang Core: Nodes, Magic Cookies, rpc:call & pg Groups',
    'Mnesia Distributed DBMS: Tables, ACID Transactions & Rollback',
    'Production QA: EUnit Test Generators & Dialyzer Specs',
    'Incident #105: ETS Session Wipeout When Cache Worker Crashes',
    'Chapter 9 Problem Set: Fault-Tolerant ETS Session Store with Heir Failover',
  ],
  10: [
    'Guided Demo: Inside gen_tcp:listen/accept & Live Telemetry',
    'Socket Options & Built-In C Framing ({packet, 4 | line})',
    'TCP Flow Control: {active, once} Backpressure',
    'Stream Framing: Fragmented & Coalesced Packets',
    'Concurrent Acceptor Pool & Socket Handoff',
    'Incident #106: TCP Server OOM Mailbox Flood & Dropped Partial Lines',
    'Mini-Capstone: High-Throughput TCP KV Server',
  ],
  11: [
    'Guided Demo: Live XMPP Wire Protocol Session',
    'XMPP Addressing: RFC 7622 JID Parser & Validator',
    'XMPP Stanza Codec: RFC 6120 XML Elements',
    'RFC 6120 Errors & RFC 6121 Roster Subscription FSM',
    'Incremental XML Stream Framing Over Raw TCP',
    'RFC 6120 C2S Handshake State Machine',
    'Incident #107: Pre-Auth Stanza Injection & XML Escaping',
    'Capstone Foundation: Presence Registry & Priority Router',
  ],
  12: [
    'Milestone 1: Root rest_for_one Supervisor (xmpp_sup)',
    'Milestone 2: XML Stream Framer & Memory Safety (xmpp_stream_parser)',
    'Milestone 3: ETS Session Registry & Monitors (xmpp_session_registry)',
    'Milestone 4: C2S State Machine & Flow Control (xmpp_c2s_statem)',
    'Milestone 5: Stanza Router & Offline Queue (xmpp_router)',
    'Final Capstone: 5-Module Integration & Chaos Monkey Resilience',
  ],
};


/**
 * Reusable segmented control for Editor Word Wrap shared across desktop popover and mobile drawer.
 */
export function BootDevTopBar() {
  const {
    theme,
    setTheme,
    toggleTheme,
    bootDevView,
    setBootDevView,
    activeChapter,
    setActiveChapter,
    activeLesson,
    setActiveLesson,
    goToPrevLesson,
    goToNextLesson,
    totalXp,
    currentUser,
    switchUser,
    resetUserProgress,
    devModeUnlockedAll,
    completedLevelIds,
    activeExerciseId,
    switchExercise,
    isAuthModalOpen,
    setIsAuthModalOpen,
    editorWordWrap,
    setEditorWordWrap,
  } = useWorkspaceStore();

  const [mounted, setMounted] = useState(false);
  const isAuthed = mounted && ((typeof window !== 'undefined' && localStorage.getItem('bf_is_authenticated') === 'true') || (!currentUser?.isGuest && currentUser?.id !== 'guest'));

  const router = useRouter();
  const pathname = usePathname();

  // Robust route-level resolution of current chapter and lesson when on /learn/[lessonId]
  const routeLessonId = (pathname && pathname.startsWith('/learn/')) ? pathname.replace('/learn/', '').split('/')[0] : null;
  const routeLesson = routeLessonId ? getLessonById(routeLessonId) : null;

  const currentChapterNum = routeLesson ? routeLesson.chapterNumber : activeChapter;
  const currentLessonNum = routeLesson ? routeLesson.lessonNumber : activeLesson;
  const [chapterOpen, setChapterOpen] = useState(false);
  const [lessonOpen, setLessonOpen] = useState(false);
  const [previewChapter, setPreviewChapter] = useState<number>(1);
  const [pickerStep, setPickerStep] = useState<'chapters' | 'lessons'>('lessons');
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const [settingsOpen, setSettingsOpen] = useState(false);
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [isLeaderboardOpen, setIsLeaderboardOpen] = useState(false);
  const [drawerTab, setDrawerTab] = useState<'rankings' | 'badges'>('rankings');

  const [prereqModalData, setPrereqModalData] = useState<LessonPrerequisiteInfo | null>(null);
  const [isPrereqModalOpen, setIsPrereqModalOpen] = useState(false);

  const handleSignOut = async () => {
    try {
      await authClient.signOut();
    } catch {}
    if (typeof window !== 'undefined') {
      try {
        localStorage.removeItem('bf_is_authenticated');
        localStorage.setItem('bf_current_user_id', 'guest');
      } catch {}
    }
    useWorkspaceStore.setState({ currentUser: GUEST_USER });
    setUserMenuOpen(false);
    setMobileMenuOpen(false);
  };

  const chapterRef = useRef<HTMLDivElement>(null);
  const lessonRef = useRef<HTMLDivElement>(null);
  const userMenuRef = useRef<HTMLDivElement>(null);
  const settingsRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    setMounted(true);
  }, []);

  // Close dropdowns on outside click
  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (chapterRef.current && !chapterRef.current.contains(e.target as Node)) setChapterOpen(false);
      if (lessonRef.current && !lessonRef.current.contains(e.target as Node)) setLessonOpen(false);
      if (userMenuRef.current && !userMenuRef.current.contains(e.target as Node)) setUserMenuOpen(false);
      if (settingsRef.current && !settingsRef.current.contains(e.target as Node)) setSettingsOpen(false);
    };
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') { setChapterOpen(false); setUserMenuOpen(false); }
    };
    document.addEventListener('mousedown', handler);
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('mousedown', handler);
      document.removeEventListener('keydown', onKey);
    };
  }, []);

  const { level, role } = xpToRole(totalXp);
  const chapterLessons = ALL_CURRICULUM_CHAPTERS[currentChapterNum]
    ? ALL_CURRICULUM_CHAPTERS[currentChapterNum].map((l) => l.title)
    : (LESSONS_PER_CHAPTER[currentChapterNum] || []);
  const currentChapter = CHAPTERS.find((c) => c.num === currentChapterNum) || CHAPTERS[0];

  const isDark = theme === 'dark';

  // Fast-path helper checking both in-memory store and immediate user-scoped local storage keys
  const isLessonDone = (lid: string) => {
    if (!lid) return false;
    if (completedLevelIds.includes(lid)) return true;
    if (typeof window !== 'undefined') {
      try {
        const uid = currentUser?.id || localStorage.getItem('bf_current_user_id') || 'user_alpha';
        if (localStorage.getItem(`beamforge_completed_${uid}_${lid}`) === 'true') return true;
        if (localStorage.getItem(`beamforge_accepted_${uid}_${lid}`)) return true;
      } catch {}
    }
    return false;
  };

  // Check access using centralized curriculum access engine
  const handleSelectChapter = (chNum: number) => {
    const targetLessons = (ALL_CURRICULUM_CHAPTERS as any)[chNum] || [];
    if (targetLessons.length === 0) return;

    const access = checkLessonAccess(chNum, 1, completedLevelIds, devModeUnlockedAll, isAuthed);
    // Find learner's first incomplete lesson in this chapter, or default to lesson 1
    let targetLesson = targetLessons[0];
    for (const l of targetLessons) {
      if (!isLessonDone(l.id)) {
        targetLesson = l;
        break;
      }
    }
    const targetNum = targetLesson?.lessonNumber || 1;
    const hasCompletedInChapter = targetLessons.some((l: any) => isLessonDone(l.id));

    if (access.isUnlocked || hasCompletedInChapter) {
      setActiveChapter(chNum);
      setActiveLesson(targetNum);
      switchExercise(targetLesson.id);
      router.push(`/learn/${targetLesson.id}`);
      if (bootDevView !== 'lesson') setBootDevView('lesson');
      setChapterOpen(false);
    } else if (access.prerequisite) {
      setPrereqModalData(access.prerequisite);
      setIsPrereqModalOpen(true);
      setChapterOpen(false);
    }
  };

  const handleSelectLesson = (lessonNum: number) => {
    const targetLessons = (ALL_CURRICULUM_CHAPTERS as any)[currentChapterNum] || [];
    const targetLesson = targetLessons[lessonNum - 1];
    if (!targetLesson) return;

    const isCompleted = isLessonDone(targetLesson.id);
    const access = checkLessonAccess(currentChapterNum, lessonNum, completedLevelIds, devModeUnlockedAll, isAuthed);
    if (access.isUnlocked || isCompleted) {
      setActiveChapter(currentChapterNum);
      setActiveLesson(lessonNum);
      switchExercise(targetLesson.id);
      router.push(`/learn/${targetLesson.id}`);
      if (bootDevView !== 'lesson') setBootDevView('lesson');
      setLessonOpen(false);
    } else if (access.prerequisite) {
      setPrereqModalData(access.prerequisite);
      setIsPrereqModalOpen(true);
      setLessonOpen(false);
    }
  };

  const handlePrevLesson = () => {
    if (currentLessonNum > 1) {
      handleSelectLesson(currentLessonNum - 1);
    } else if (currentChapterNum > 1) {
      const prevChNum = currentChapterNum - 1;
      const prevLessons = (ALL_CURRICULUM_CHAPTERS as any)[prevChNum] || [];
      const lastLessonNum = prevLessons.length || 8;
      const prevTarget = prevLessons[lastLessonNum - 1];
      if (prevTarget) {
        setActiveChapter(prevChNum);
        setActiveLesson(lastLessonNum);
        switchExercise(prevTarget.id);
        router.push(`/learn/${prevTarget.id}`);
      }
      if (bootDevView !== 'lesson') setBootDevView('lesson');
    }
  };

  const handleNextLesson = () => {
    const currChapterLessons = (ALL_CURRICULUM_CHAPTERS as any)[currentChapterNum] || [];
    const maxLesson = currChapterLessons.length || 6;
    if (currentLessonNum < maxLesson) {
      handleSelectLesson(currentLessonNum + 1);
    } else if (currentChapterNum < 12) {
      const nextChNum = currentChapterNum + 1;
      const nextLessons = (ALL_CURRICULUM_CHAPTERS as any)[nextChNum] || [];
      if (nextLessons[0]) {
        const isNextCompleted = isLessonDone(nextLessons[0].id);
        const access = checkLessonAccess(nextChNum, 1, completedLevelIds, devModeUnlockedAll, isAuthed);
        if (access.isUnlocked || isNextCompleted) {
          handleSelectChapter(nextChNum);
        } else if (access.prerequisite) {
          setPrereqModalData(access.prerequisite);
          setIsPrereqModalOpen(true);
        }
      }
    }
  };

  // Next target calculation for UI lock state
  const nextTarget = currentLessonNum < (chapterLessons.length || 6)
    ? { ch: currentChapterNum, l: currentLessonNum + 1 }
    : currentChapterNum < 12
    ? { ch: currentChapterNum + 1, l: 1 }
    : null;
  const isNextLessonUnlocked = nextTarget
    ? (
        isLessonDone(
          ((ALL_CURRICULUM_CHAPTERS as any)[nextTarget.ch] || [])[nextTarget.l - 1]?.id || ''
        ) ||
        checkLessonAccess(nextTarget.ch, nextTarget.l, completedLevelIds, devModeUnlockedAll, isAuthed).isUnlocked
      )
    : false;

  const isCapstone = currentChapterNum === 12;
  const lessonLabel = isCapstone ? `Milestone ${currentLessonNum}` : `Lesson ${currentLessonNum}`;
  const chapterLabel = isCapstone ? 'Capstone' : `Chapter ${currentChapterNum}`;
  const doneInChapter = chapterLessons.filter((_, i) => {
    const l = (ALL_CURRICULUM_CHAPTERS as any)[currentChapterNum]?.[i];
    return l ? isLessonDone(l.id) : false;
  }).length;
  const totalInChapter = chapterLessons.length;
  const streak = mounted ? (currentUser?.streakDays ?? 0) : 0;
  const bestStreak = mounted ? Math.max(currentUser?.longestStreak ?? 0, streak) : 0;
  const showDevProfiles = process.env.NODE_ENV !== 'production';

  const openPicker = () => {
    setPreviewChapter(currentChapterNum);
    setPickerStep('lessons');
    setChapterOpen((o) => !o);
    setUserMenuOpen(false);
  };
  const openAccount = () => {
    setUserMenuOpen((o) => !o);
    setChapterOpen(false);
  };

  // Go to any lesson, honouring the same access rules as the old dropdowns.
  const goToLesson = (chNum: number, lessonNum: number) => {
    const lessons = (ALL_CURRICULUM_CHAPTERS as any)[chNum] || [];
    const target = lessons[lessonNum - 1];
    if (!target) return;
    const done = isLessonDone(target.id);
    const access = checkLessonAccess(chNum, lessonNum, completedLevelIds, devModeUnlockedAll, isAuthed);
    setChapterOpen(false);
    if (access.isUnlocked || done) {
      setActiveChapter(chNum);
      setActiveLesson(lessonNum);
      switchExercise(target.id);
      if (bootDevView !== 'lesson') setBootDevView('lesson');
      router.push(`/learn/${target.id}`);
    } else if (access.prerequisite) {
      setPrereqModalData(access.prerequisite);
      setIsPrereqModalOpen(true);
    }
  };

  const viewActive = (k: 'lesson' | 'syllabus') =>
    k === 'syllabus' ? !!pathname?.startsWith('/syllabus') : !!pathname?.startsWith('/learn');

  const goToView = (key: 'lesson' | 'syllabus') => {
    setBootDevView(key);
    setUserMenuOpen(false);
    router.push(key === 'syllabus' ? '/syllabus' : `/learn/${activeExerciseId || 'ch01-l01'}`);
  };

  // ── Shared class names (tokens come from globals.css / tailwind.config.ts) ──
  const iconBtn =
    'inline-flex items-center justify-center h-9 w-9 rounded-md border border-bf-rule bg-bf-surface text-bf-ink hover:bg-bf-surface-2 disabled:opacity-40 disabled:cursor-not-allowed';
  const panelBase =
    'z-50 bg-bf-surface border border-bf-rule-strong shadow-glass-popover flex flex-col overflow-hidden';
  const sheetPos =
    'fixed inset-x-0 bottom-0 top-14 md:top-auto md:bottom-auto md:inset-x-auto md:absolute md:mt-2 md:rounded-lg';

  const previewLessons: any[] = (ALL_CURRICULUM_CHAPTERS as any)[previewChapter] || [];

  const NavTab = ({ k, label, icon: Icon }: { k: 'lesson' | 'syllabus'; label: string; icon: any }) => {
    const active = viewActive(k);
    return (
      <button
        id={`view-switcher-${k}`}
        onClick={() => goToView(k)}
        aria-current={active ? 'page' : undefined}
        className={`relative inline-flex items-center gap-1.5 h-14 px-3 text-sm font-medium ${
          active ? 'text-bf-ink' : 'text-bf-muted hover:text-bf-ink'
        }`}
      >
        <Icon className="w-4 h-4" />
        {label}
        {active && <span className="absolute inset-x-3 bottom-0 h-0.5 bg-bf-accent" />}
      </button>
    );
  };

  return (
    <>
      <header
        id="beamforge-topbar"
        className="fixed top-0 inset-x-0 z-50 h-14 border-b border-bf-rule bg-bf-surface select-none"
      >
        <div className="h-full flex items-center gap-2 px-3 sm:px-4">
          {/* Brand */}
          <Link href="/" className="flex items-center gap-2 mr-1 h-9 shrink-0" aria-label="BeamForge home">
            <BeamForgeLogo size={24} />
            <span className="hidden sm:block font-semibold text-[15px] tracking-tight text-bf-ink">BeamForge</span>
          </Link>

          {/* Primary views (desktop); on small screens they live in the account sheet */}
          <nav className="hidden lg:flex items-center ml-2" aria-label="Primary">
            <NavTab k="lesson" label="Lesson" icon={BookOpen} />
            <NavTab k="syllabus" label="Syllabus" icon={Compass} />
          </nav>

          <div className="flex-1 min-w-0" />

          {/* Where am I: previous, one picker, next */}
          <div className="flex items-center gap-1.5 min-w-0">
            <button id="prev-lesson-btn" onClick={handlePrevLesson} title="Previous lesson" aria-label="Previous lesson"
              disabled={currentChapterNum === 1 && currentLessonNum === 1} className={`${iconBtn} hidden sm:inline-flex`}>
              <ChevronLeft className="w-4 h-4" />
            </button>

            <div ref={chapterRef} className="relative min-w-0">
              <button
                id="lesson-picker-btn"
                onClick={openPicker}
                aria-haspopup="dialog"
                aria-expanded={chapterOpen}
                className="inline-flex items-center gap-2 h-9 px-3 max-w-full rounded-md border border-bf-rule bg-bf-surface text-sm font-medium text-bf-ink hover:bg-bf-surface-2"
              >
                <span className="truncate">
                  {chapterLabel}
                  <span className="text-bf-muted"> · </span>
                  {lessonLabel}
                </span>
                <span className="hidden xl:inline text-xs font-normal text-bf-muted tabular-nums">
                  {doneInChapter}/{totalInChapter}
                </span>
                <ChevronDown className={`w-4 h-4 text-bf-muted shrink-0 transition-transform ${chapterOpen ? 'rotate-180' : ''}`} />
              </button>

              {chapterOpen && (
                <>
                  <div className="fixed inset-0 top-14 bg-black/40 md:hidden" onClick={() => setChapterOpen(false)} />
                  <div
                    id="lesson-picker-panel"
                    role="dialog"
                    aria-label="Choose a lesson"
                    className={`${panelBase} ${sheetPos} md:right-0 md:w-[44rem] md:max-h-[min(40rem,calc(100vh-5rem))]`}
                  >
                    <div className="flex flex-1 min-h-0">
                      {/* Chapters */}
                      <div
                        className={`${pickerStep === 'lessons' ? 'hidden' : 'flex'} md:flex flex-col w-full md:w-64 md:border-r border-bf-rule overflow-y-auto`}
                      >
                        <div className="px-3 py-2 text-xs font-medium text-bf-muted border-b border-bf-rule flex items-center justify-between">
                          <span>Chapters</span>
                          {devModeUnlockedAll && <span className="text-bf-warn">Tester mode: all unlocked</span>}
                        </div>
                        {CHAPTERS.map((ch) => {
                          const lessons: any[] = (ALL_CURRICULUM_CHAPTERS as any)[ch.num] || [];
                          const done = lessons.filter((l) => isLessonDone(l.id)).length;
                          const unlocked =
                            done > 0 ||
                            checkLessonAccess(ch.num, 1, completedLevelIds, devModeUnlockedAll, isAuthed).isUnlocked;
                          const selected = previewChapter === ch.num;
                          return (
                            <button
                              key={ch.num}
                              id={`chapter-option-${ch.num}`}
                              onClick={() => { setPreviewChapter(ch.num); setPickerStep('lessons'); }}
                              aria-current={ch.num === currentChapterNum ? 'true' : undefined}
                              className={`flex items-center gap-3 px-3 py-2.5 min-h-11 text-left text-sm border-b border-bf-rule/60 ${
                                selected ? 'bg-bf-surface-2' : 'hover:bg-bf-surface-2'
                              }`}
                            >
                              <span className="w-5 font-mono text-xs text-bf-muted tabular-nums shrink-0">{ch.num}</span>
                              <span className={`flex-1 min-w-0 ${unlocked ? 'text-bf-ink' : 'text-bf-muted'}`}>{ch.title}</span>
                              {unlocked ? (
                                <span className="text-xs text-bf-muted tabular-nums shrink-0">{done}/{lessons.length}</span>
                              ) : (
                                <Lock className="w-3.5 h-3.5 text-bf-muted shrink-0" aria-label="Locked" />
                              )}
                            </button>
                          );
                        })}
                      </div>

                      {/* Lessons of the selected chapter */}
                      <div className={`${pickerStep === 'chapters' ? 'hidden' : 'flex'} md:flex flex-1 flex-col min-w-0 overflow-y-auto`}>
                        <div className="px-3 py-2 text-xs font-medium text-bf-muted border-b border-bf-rule flex items-center gap-2">
                          <button onClick={() => setPickerStep('chapters')} className="md:hidden inline-flex items-center gap-1 text-bf-ink">
                            <ChevronLeft className="w-4 h-4" /> Chapters
                          </button>
                          <span className="truncate">
                            {previewChapter === 12 ? 'Capstone' : `Chapter ${previewChapter}`}:{' '}
                            {(CHAPTERS.find((c) => c.num === previewChapter) || CHAPTERS[0]).title}
                          </span>
                        </div>
                        {previewLessons.map((l, i) => {
                          const n = i + 1;
                          const done = isLessonDone(l.id);
                          const unlocked =
                            done || checkLessonAccess(previewChapter, n, completedLevelIds, devModeUnlockedAll, isAuthed).isUnlocked;
                          const current = previewChapter === currentChapterNum && n === currentLessonNum;
                          return (
                            <button
                              key={l.id}
                              id={`lesson-option-${previewChapter}-${n}`}
                              onClick={() => goToLesson(previewChapter, n)}
                              aria-current={current ? 'true' : undefined}
                              className={`flex items-start gap-3 px-3 py-2.5 min-h-11 text-left text-sm border-b border-bf-rule/60 ${
                                current ? 'bg-bf-surface-2' : 'hover:bg-bf-surface-2'
                              }`}
                            >
                              <span className="w-5 pt-0.5 shrink-0 flex justify-center">
                                {done ? (
                                  <Check className="w-4 h-4 text-bf-pass" aria-label="Completed" />
                                ) : !unlocked ? (
                                  <Lock className="w-3.5 h-3.5 text-bf-muted mt-0.5" aria-label="Locked" />
                                ) : (
                                  <span className="font-mono text-xs text-bf-muted tabular-nums">{n}</span>
                                )}
                              </span>
                              <span className={`flex-1 min-w-0 line-clamp-2 ${unlocked ? 'text-bf-ink' : 'text-bf-muted'}`}>{l.title}</span>
                              {current && <span className="text-xs font-medium text-bf-accent shrink-0">Current</span>}
                            </button>
                          );
                        })}
                      </div>
                    </div>
                  </div>
                </>
              )}
            </div>

            <button id="next-lesson-btn" onClick={handleNextLesson} aria-label="Next lesson"
              title={isNextLessonUnlocked || !nextTarget ? 'Next lesson' : 'Next lesson is locked'}
              disabled={!nextTarget} className={`${iconBtn} hidden sm:inline-flex`}>
              <ChevronRight className="w-4 h-4" />
            </button>
          </div>

          {/* XP: one quiet figure */}
          <button
            id="xp-badge"
            onClick={() => { setDrawerTab('rankings'); setIsLeaderboardOpen(true); }}
            title="Leaderboard and badges"
            suppressHydrationWarning
            className="hidden sm:inline-flex items-center gap-1.5 h-9 px-3 rounded-md border border-bf-rule text-sm font-medium text-bf-ink hover:bg-bf-surface-2 tabular-nums"
          >
            <Zap className="w-4 h-4 text-bf-accent" />
            <span suppressHydrationWarning>{mounted ? totalXp.toLocaleString() : '0'} XP</span>
          </button>

          {/* Guests get one clear call to action */}
          {mounted && !isAuthed && (
            <button
              id="topbar-signin-btn"
              onClick={() => setIsAuthModalOpen(true)}
              className="hidden md:inline-flex items-center h-9 px-3 rounded-md bg-bf-accent text-bf-on-accent text-sm font-semibold hover:bg-bf-accent-hover"
            >
              Sign in
            </button>
          )}

          {/* Account */}
          <div ref={userMenuRef} className="relative shrink-0">
            <button
              id="user-switcher-btn"
              onClick={openAccount}
              aria-haspopup="dialog"
              aria-expanded={userMenuOpen}
              aria-label="Account and settings"
              className="inline-flex items-center gap-2 h-9 pl-1.5 pr-2 rounded-md border border-bf-rule bg-bf-surface hover:bg-bf-surface-2"
            >
              <UserAvatar user={isAuthed ? currentUser : null} size="sm" />
              <span className="hidden xl:block max-w-[8rem] truncate text-sm font-medium text-bf-ink">
                {isAuthed ? currentUser?.name : 'Guest'}
              </span>
              <Menu className="w-4 h-4 text-bf-muted lg:hidden" />
              <ChevronDown className="hidden lg:block w-4 h-4 text-bf-muted" />
            </button>

            {userMenuOpen && (
              <>
                <div className="fixed inset-0 top-14 bg-black/40 md:hidden" onClick={() => setUserMenuOpen(false)} />
                <div
                  id="account-panel"
                  role="dialog"
                  aria-label="Account and settings"
                  className={`${panelBase} ${sheetPos} md:right-0 md:w-80 md:max-h-[calc(100vh-5rem)] overflow-y-auto`}
                >
                  {/* Identity */}
                  <div className="flex items-center gap-3 p-4 border-b border-bf-rule">
                    <UserAvatar user={isAuthed ? currentUser : null} size="md" />
                    <div className="min-w-0 flex-1">
                      <div className="text-sm font-semibold text-bf-ink truncate">{isAuthed ? currentUser?.name : 'Guest'}</div>
                      <div className="text-xs text-bf-muted">
                        {isAuthed ? currentUser?.email || 'Signed in' : 'Progress is saved in this browser only'}
                      </div>
                    </div>
                  </div>

                  <dl className="grid grid-cols-3 text-center border-b border-bf-rule">
                    {[
                      ['XP', mounted ? totalXp.toLocaleString() : '0'],
                      ['Level', String(mounted ? level : 1)],
                      ['Streak', bestStreak > streak ? `${streak}d (best ${bestStreak}d)` : `${streak}d`],
                    ].map(([k, v]) => (
                      <div key={k} className="py-3">
                        <dd className="text-sm font-semibold text-bf-ink tabular-nums">{v}</dd>
                        <dt className="text-xs text-bf-muted">{k}</dt>
                      </div>
                    ))}
                  </dl>

                  {/* Views on small screens */}
                  <div className="lg:hidden border-b border-bf-rule p-2 grid grid-cols-2 gap-2">
                    <button onClick={() => goToView('lesson')} className={`h-10 rounded-md border text-sm font-medium ${viewActive('lesson') ? 'border-bf-accent text-bf-ink' : 'border-bf-rule text-bf-muted'}`}>Lesson</button>
                    <button onClick={() => goToView('syllabus')} className={`h-10 rounded-md border text-sm font-medium ${viewActive('syllabus') ? 'border-bf-accent text-bf-ink' : 'border-bf-rule text-bf-muted'}`}>Syllabus</button>
                  </div>

                  <div className="p-2 border-b border-bf-rule">
                    <button
                      id="leaderboard-btn"
                      onClick={() => { setDrawerTab('rankings'); setIsLeaderboardOpen(true); setUserMenuOpen(false); }}
                      className="w-full flex items-center gap-3 px-2 h-10 rounded-md text-sm text-bf-ink hover:bg-bf-surface-2"
                    >
                      <Trophy className="w-4 h-4 text-bf-muted" /> Leaderboard
                    </button>
                    <button
                      id="role-badge"
                      onClick={() => { setDrawerTab('badges'); setIsLeaderboardOpen(true); setUserMenuOpen(false); }}
                      className="w-full flex items-center gap-3 px-2 h-10 rounded-md text-sm text-bf-ink hover:bg-bf-surface-2"
                    >
                      <Award className="w-4 h-4 text-bf-muted" /> Badges
                    </button>
                    {isAuthed && (
                      <Link
                        href="/profile"
                        onClick={() => setUserMenuOpen(false)}
                        className="w-full flex items-center gap-3 px-2 h-10 rounded-md text-sm text-bf-ink hover:bg-bf-surface-2"
                      >
                        <User className="w-4 h-4 text-bf-muted" /> Profile and progress
                      </Link>
                    )}
                  </div>

                  {/* Preferences */}
                  <div className="p-4 space-y-4 border-b border-bf-rule">
                    <div>
                      <div className="text-xs font-medium text-bf-muted mb-2">Theme</div>
                      <div role="radiogroup" aria-label="Theme" className="grid grid-cols-2 gap-2">
                        {(['light', 'dark'] as const).map((t) => (
                          <button
                            key={t}
                            id={t === 'light' ? 'theme-daylight-btn' : 'theme-midnight-btn'}
                            role="radio"
                            aria-checked={theme === t}
                            onClick={() => setTheme(t)}
                            className={`inline-flex items-center justify-center gap-2 h-9 rounded-md border text-sm font-medium ${
                              theme === t ? 'border-bf-accent text-bf-ink' : 'border-bf-rule text-bf-muted hover:text-bf-ink'
                            }`}
                          >
                            {t === 'light' ? <Sun className="w-4 h-4" /> : <Moon className="w-4 h-4" />}
                            {t === 'light' ? 'Light' : 'Dark'}
                          </button>
                        ))}
                      </div>
                    </div>
                    <label className="flex items-center justify-between gap-3 text-sm text-bf-ink cursor-pointer">
                      <span>Wrap long lines in the editor</span>
                      <input
                        id="wrap-on-btn"
                        type="checkbox"
                        role="switch"
                        checked={editorWordWrap === 'on'}
                        onChange={(e) => setEditorWordWrap(e.target.checked ? 'on' : 'off')}
                        className="h-4 w-4 accent-[var(--bf-accent)]"
                      />
                    </label>
                  </div>

                  {/* Account actions */}
                  <div className="p-3">
                    {isAuthed ? (
                      <button
                        onClick={handleSignOut}
                        className="w-full inline-flex items-center justify-center gap-2 h-10 rounded-md border border-bf-rule text-sm font-medium text-bf-ink hover:bg-bf-surface-2"
                      >
                        <LogOut className="w-4 h-4" /> Sign out
                      </button>
                    ) : (
                      <button
                        onClick={() => { setUserMenuOpen(false); setIsAuthModalOpen(true); }}
                        className="w-full h-10 rounded-md bg-bf-accent text-bf-on-accent text-sm font-semibold hover:bg-bf-accent-hover"
                      >
                        Sign in to save your progress
                      </button>
                    )}
                  </div>

                  {showDevProfiles && (
                    <div className="p-3 border-t border-bf-rule">
                      <div className="text-xs font-medium text-bf-muted mb-1">Local test profiles (development only)</div>
                      {Object.values(DEFAULT_USERS).map((u) => (
                        <button
                          key={u.id}
                          onClick={() => { switchUser(u.id); setUserMenuOpen(false); }}
                          className="w-full flex items-center justify-between gap-2 px-2 h-9 rounded-md text-sm text-bf-ink hover:bg-bf-surface-2"
                        >
                          <span className="truncate">{u.name}</span>
                          <span className="text-xs text-bf-muted tabular-nums">{u.totalXp} XP</span>
                        </button>
                      ))}
                    </div>
                  )}
                </div>
              </>
            )}
          </div>
        </div>
      </header>

      {/* ── Modals and drawers ─────────────────────────────────────────────── */}
      <LeaderboardDrawer
        isOpen={isLeaderboardOpen}
        currentUserId={currentUser?.id || 'user_alpha'}
        isDark={isDark}
        initialTab={drawerTab}
        onClose={() => setIsLeaderboardOpen(false)}
      />

      {prereqModalData && (
        <PrerequisiteModal
          isOpen={isPrereqModalOpen}
          type={prereqModalData.type}
          targetChapterNum={prereqModalData.targetChapterNum}
          targetChapterTitle={prereqModalData.targetChapterTitle}
          targetLessonNum={prereqModalData.targetLessonNum}
          targetLessonTitle={prereqModalData.targetLessonTitle}
          prerequisiteChapterNum={prereqModalData.prereqChapterNum}
          prerequisiteLessonId={prereqModalData.prereqLessonId}
          prerequisiteLessonTitle={prereqModalData.prereqLessonTitle}
          prerequisiteLessonNum={prereqModalData.prereqLessonNum}
          message={prereqModalData.message}
          isDark={isDark}
          onClose={() => setIsPrereqModalOpen(false)}
          onOpenAuthModal={() => {
            setIsPrereqModalOpen(false);
            setIsAuthModalOpen(true);
          }}
          onGoToPrerequisite={(lessonId) => {
            const targetChNum = prereqModalData.prereqChapterNum;
            const targetLessons = (ALL_CURRICULUM_CHAPTERS as any)[targetChNum] || [];
            const targetLesson = targetLessons.find((l: any) => l.id === lessonId);
            setActiveChapter(targetChNum);
            setActiveLesson(targetLesson ? targetLesson.lessonNumber : (prereqModalData.prereqLessonNum || 1));
            switchExercise(lessonId);
            setBootDevView('lesson');
            setIsPrereqModalOpen(false);
            router.push(`/learn/${lessonId}`);
          }}
        />
      )}

      <AuthModal isOpen={isAuthModalOpen} onClose={() => setIsAuthModalOpen(false)} />
    </>
  );
}
