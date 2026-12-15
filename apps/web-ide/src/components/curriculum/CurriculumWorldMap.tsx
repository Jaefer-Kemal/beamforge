'use client';

import React, { useState } from 'react';
import { useRouter } from 'next/navigation';
import { motion, AnimatePresence } from 'framer-motion';
import { 
  Binary, 
  GitFork, 
  ShieldCheck, 
  Radio, 
  Globe, 
  CheckCircle2, 
  PlayCircle, 
  Clock, 
  Sparkles, 
  ArrowRight,
  Award,
  ChevronDown,
  Trophy,
  Target,
  BookOpen,
  Zap,
  AlertTriangle,
  Lock,
  Network,
} from 'lucide-react';
import { COURSE_WORLDS } from '../../data/courseWorlds';
import { ALL_CURRICULUM_CHAPTERS } from '../../data/chapters';
import { CHAPTERS } from '../../data/chapterMeta';
import { useWorkspaceStore } from '../../state/useWorkspaceStore';
import { PrerequisiteModal } from '../workspace/PrerequisiteModal';
import { checkLessonAccess, LessonPrerequisiteInfo } from '../../lib/curriculumAccess';

// Icon map for the 5 Thematic Worlds
const WORLD_ICON_MAP: Record<string, React.ElementType> = {
  Binary,
  GitFork,
  ShieldCheck,
  Radio,
  Globe,
};

// High-contrast styling for the 5 Thematic World logos in Daylight & Midnight modes
const WORLD_ICON_STYLES: Record<
  number,
  { lightBg: string; darkBg: string; border: string; glow: string; color: string }
> = {
  1: {
    lightBg: '#2f7d4f',
    darkBg: 'rgba(47, 125, 79,0.35)',
    border: 'rgba(47, 125, 79,0.45)',
    glow: 'rgba(47, 125, 79,0.35)',
    color: '#62c08a',
  },
  2: {
    lightBg: '#66716a',
    darkBg: 'rgba(102, 113, 106,0.35)',
    border: 'rgba(102, 113, 106,0.45)',
    glow: 'rgba(102, 113, 106,0.35)',
    color: '#9aa59d',
  },
  3: {
    lightBg: '#66716a',
    darkBg: 'rgba(102, 113, 106,0.35)',
    border: 'rgba(102, 113, 106,0.45)',
    glow: 'rgba(102, 113, 106,0.35)',
    color: '#9aa59d',
  },
  4: {
    lightBg: '#3a433e',
    darkBg: 'rgba(58, 67, 62,0.35)',
    border: 'rgba(58, 67, 62,0.45)',
    glow: 'rgba(58, 67, 62,0.35)',
    color: '#9aa59d',
  },
  5: {
    lightBg: '#a90533',
    darkBg: 'rgba(169, 5, 51,0.35)',
    border: 'rgba(169, 5, 51,0.45)',
    glow: 'rgba(169, 5, 51,0.35)',
    color: '#e2557a',
  },
};

// Chapter 12 Capstone Milestones definition
const CAPSTONE_MILESTONES = [
  {
    id: 'ms-1',
    chapterNumber: 12,
    lessonNumber: 1,
    title: 'Milestone 1: XML Stream Parser',
    lessonType: 'guided_demo' as const,
    difficulty: 'Advanced' as const,
    estimatedMinutes: 30,
    xpReward: 200,
    conceptMarkdown: 'Incremental XML stream parser handling TCP packet fragmentation.',
  },
  {
    id: 'ms-2',
    chapterNumber: 12,
    lessonNumber: 2,
    title: 'Milestone 2: C2S gen_statem State Machine',
    lessonType: 'problem_set' as const,
    difficulty: 'Advanced' as const,
    estimatedMinutes: 45,
    xpReward: 250,
    conceptMarkdown: '5-state connection machine with SASL handshake and socket flow control.',
  },
  {
    id: 'ms-3',
    chapterNumber: 12,
    lessonNumber: 3,
    title: 'Milestone 3: Session ETS Registry',
    lessonType: 'problem_set' as const,
    difficulty: 'Advanced' as const,
    estimatedMinutes: 35,
    xpReward: 200,
    conceptMarkdown: 'Crash-resilient session table surviving process kills via ETS heir transfer.',
  },
  {
    id: 'ms-4',
    chapterNumber: 12,
    lessonNumber: 4,
    title: 'Milestone 4: Presence & Message Router',
    lessonType: 'problem_set' as const,
    difficulty: 'Production' as const,
    estimatedMinutes: 40,
    xpReward: 250,
    conceptMarkdown: 'Multi-device routing engine dispatching messages and presence stanzas.',
  },
  {
    id: 'ms-5',
    chapterNumber: 12,
    lessonNumber: 5,
    title: 'Milestone 5: Supervision Tree & System Release',
    lessonType: 'problem_set' as const,
    difficulty: 'Production' as const,
    estimatedMinutes: 50,
    xpReward: 300,
    conceptMarkdown: 'Fault-tolerant supervision hierarchy and production OTP release package.',
  },
];

// Difficulty Badge Pill
function DifficultyBadge({ difficulty, isDark }: { difficulty: string; isDark: boolean }) {
  const styles: Record<string, { bg: string; text: string; border: string }> = {
    Beginner: {
      bg: isDark ? 'rgba(47, 125, 79,0.15)' : 'rgba(47, 125, 79,0.10)',
      text: isDark ? '#62c08a' : '#276b43',
      border: isDark ? 'rgba(47, 125, 79,0.30)' : 'rgba(47, 125, 79,0.25)',
    },
    Intermediate: {
      bg: isDark ? 'rgba(58, 67, 62,0.15)' : 'rgba(58, 67, 62,0.10)',
      text: isDark ? '#9aa59d' : '#3a433e',
      border: isDark ? 'rgba(58, 67, 62,0.30)' : 'rgba(58, 67, 62,0.25)',
    },
    Advanced: {
      bg: isDark ? 'rgba(102, 113, 106,0.18)' : 'rgba(102, 113, 106,0.12)',
      text: isDark ? '#c6ccc2' : '#515b55',
      border: isDark ? 'rgba(102, 113, 106,0.30)' : 'rgba(102, 113, 106,0.25)',
    },
    Production: {
      bg: isDark ? 'rgba(196, 50, 31,0.15)' : 'rgba(196, 50, 31,0.10)',
      text: isDark ? '#f4a294' : '#b42318',
      border: isDark ? 'rgba(196, 50, 31,0.30)' : 'rgba(196, 50, 31,0.25)',
    },
  };

  const current = styles[difficulty] || styles.Beginner;

  return (
    <span
      className="px-2 py-0.5 rounded-full text-[10px] font-bold border"
      style={{
        background: current.bg,
        color: current.text,
        borderColor: current.border,
      }}
    >
      {difficulty}
    </span>
  );
}

// Lesson Type Pill
function LessonTypeBadge({ type, isDark }: { type: string; isDark: boolean }) {
  if (type === 'incident_triage') {
    return (
      <span
        className="px-2 py-0.5 rounded-md text-[10px] font-bold flex items-center gap-1"
        style={{
          background: isDark ? 'rgba(196, 50, 31,0.18)' : 'rgba(196, 50, 31,0.12)',
          color: isDark ? '#f4a294' : '#912018',
          border: isDark ? '1px solid rgba(196, 50, 31,0.30)' : '1px solid rgba(196, 50, 31,0.25)',
        }}
      >
        <AlertTriangle className="w-3 h-3 text-rose-500 animate-pulse" />
        <span>Incident</span>
      </span>
    );
  }
  if (type === 'problem_set') {
    return (
      <span
        className="px-2 py-0.5 rounded-md text-[10px] font-bold flex items-center gap-1"
        style={{
          background: isDark ? 'rgba(169, 5, 51,0.18)' : 'rgba(169, 5, 51,0.12)',
          color: isDark ? '#ee9bb1' : '#8a0429',
          border: isDark ? '1px solid rgba(169, 5, 51,0.30)' : '1px solid rgba(169, 5, 51,0.25)',
        }}
      >
        <Trophy className="w-3 h-3 text-amber-500" />
        <span>Assignment</span>
      </span>
    );
  }
  if (type === 'guided_demo') {
    return (
      <span
        className="px-2 py-0.5 rounded-md text-[10px] font-bold flex items-center gap-1"
        style={{
          background: isDark ? 'rgba(58, 67, 62,0.15)' : 'rgba(58, 67, 62,0.10)',
          color: isDark ? '#c6ccc2' : '#515b55',
          border: isDark ? '1px solid rgba(58, 67, 62,0.30)' : '1px solid rgba(58, 67, 62,0.25)',
        }}
      >
        <Target className="w-3 h-3 text-blue-500" />
        <span>Demo</span>
      </span>
    );
  }
  return (
    <span
      className="px-2 py-0.5 rounded-md text-[10px] font-bold flex items-center gap-1"
      style={{
        background: isDark ? 'rgba(47, 125, 79,0.15)' : 'rgba(47, 125, 79,0.10)',
        color: isDark ? '#8dd3a9' : '#276b43',
        border: isDark ? '1px solid rgba(47, 125, 79,0.30)' : '1px solid rgba(47, 125, 79,0.25)',
      }}
    >
      <BookOpen className="w-3 h-3 text-emerald-500" />
      <span>Concept</span>
    </span>
  );
}

export function CurriculumWorldMap() {
  const {
    theme,
    completedLevelIds,
    activeChapter,
    activeLesson,
    setActiveChapter,
    setActiveLesson,
    switchExercise,
    setBootDevView,
    totalXp,
    devModeUnlockedAll,
    toggleDevModeUnlockedAll,
    isHydrated,
    currentUser,
    setIsAuthModalOpen,
  } = useWorkspaceStore();

  const isAuthed = (typeof window !== 'undefined' && localStorage.getItem('bf_is_authenticated') === 'true') || (!currentUser?.isGuest && currentUser?.id !== 'guest');

  const router = useRouter();
  const isDark = theme === 'dark';

  // Build a lookup map of lessons per chapter
  const allLessonsByChapter: Record<number, any[]> = { ...ALL_CURRICULUM_CHAPTERS };
  allLessonsByChapter[12] = CAPSTONE_MILESTONES;

  // Flatten all available lessons across the 12 chapters
  const allLessonsList: any[] = [];
  for (let ch = 1; ch <= 12; ch++) {
    if (allLessonsByChapter[ch]) {
      allLessonsList.push(...allLessonsByChapter[ch]);
    }
  }

  const totalLessons = allLessonsList.length; // 68 total lessons & milestones
  const completedCount = allLessonsList.filter((l) => completedLevelIds.includes(l.id)).length;
  const progressPercent = totalLessons > 0 ? Math.round((completedCount / totalLessons) * 100) : 0;

  // Track expanded state for each of the 5 Worlds
  const [expandedWorlds, setExpandedWorlds] = useState<Record<string, boolean>>(() => {
    const initial: Record<string, boolean> = {};
    COURSE_WORLDS.forEach((world) => {
      // Default expand all, or expand the world containing the active chapter
      initial[world.id] = true;
    });
    return initial;
  });

  const toggleWorld = (worldId: string) => {
    setExpandedWorlds((prev) => ({
      ...prev,
      [worldId]: !prev[worldId],
    }));
  };

  // Dynamic Engineer Rank
  let currentRank = 'BEAM Apprentice';
  if (completedCount >= 55) currentRank = 'Principal OTP Systems Architect';
  else if (completedCount >= 40) currentRank = 'Senior Distributed Systems Engineer';
  else if (completedCount >= 25) currentRank = 'Production OTP Engineer';
  else if (completedCount >= 10) currentRank = 'Concurrent BEAM Practitioner';
  else if (completedCount >= 3) currentRank = 'Functional Craftsman';

  const [prereqModalData, setPrereqModalData] = useState<LessonPrerequisiteInfo | null>(null);
  const [isPrereqModalOpen, setIsPrereqModalOpen] = useState(false);

  // Navigate directly to selected lesson
  const handleSelectLesson = (chNum: number, lessonNum: number, lessonId: string) => {
    const access = checkLessonAccess(chNum, lessonNum, completedLevelIds, devModeUnlockedAll, isAuthed);
    if (isHydrated && !access.isUnlocked && access.prerequisite) {
      setPrereqModalData(access.prerequisite);
      setIsPrereqModalOpen(true);
      return;
    }

    setActiveChapter(chNum);
    setActiveLesson(lessonNum);
    switchExercise(lessonId);
    setBootDevView('lesson');
    router.push(`/learn/${lessonId}`);
  };

  return (
    <div
      className="w-full h-full overflow-y-auto px-4 md:px-8 lg:px-14 pb-24"
      style={{
        paddingTop: '5rem',
        background: isDark
          ? 'rgba(18, 25, 21,0.25)'
          : 'rgba(246, 247, 243,0.70)',
      }}
    >
      <div className="max-w-6xl mx-auto space-y-8">
        {/* ── Top Hero Banner & Mastery Progress Card ── */}
        <motion.div
          initial={{ opacity: 0, y: 15 }}
          animate={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.32 }}
          className="glass-panel p-6 md:p-8 flex flex-col md:flex-row items-start md:items-center justify-between gap-6 relative overflow-hidden"
          style={{
            background: isDark
              ? 'rgba(26, 36, 32,0.80)'
              : 'rgba(255,255,255,0.88)',
          }}
        >
          {/* Prismatic shimmer strip — top-right corner accent */}
          <div
            aria-hidden
            style={{
              position: 'absolute',
              top: 0, right: 0,
              width: '45%',
              height: '100%',
              background: isDark
                ? 'rgba(102, 113, 106,0.14)'
                : 'rgba(102, 113, 106,0.10)',
              pointerEvents: 'none',
            }}
          />
          {/* Left: Branding & Course Title */}
          <div className="flex flex-col sm:flex-row sm:items-center gap-4 sm:gap-5 z-10">
            <div
              className="w-14 h-14 sm:w-16 sm:h-16 rounded-2xl p-0.5 shadow-md flex items-center justify-center flex-shrink-0"
              style={{
                background: '#3a433e',
              }}
            >
              <div
                className="w-full h-full rounded-[14px] flex items-center justify-center shadow-inner"
                style={{ background: isDark ? '#121915' : '#FFFFFF' }}
              >
                <Network className="w-7 h-7 sm:w-8 sm:h-8 text-indigo-500 stroke-[2.2]" />
              </div>
            </div>
            <div>
              <div className="flex items-center gap-2 mb-1.5 flex-wrap">
                <span
                  className="text-xs font-bold uppercase tracking-wider px-2.5 py-0.5 rounded-full flex items-center gap-1"
                  style={{
                    background: 'rgba(58, 67, 62,0.15)',
                    color: '#3a433e',
                  }}
                >
                  <Zap className="w-3.5 h-3.5 text-blue-500 fill-blue-500" />
                  <span>5 BEAM Worlds · 12 Chapters</span>
                </span>
                <span
                  className="text-xs font-semibold px-2 py-0.5 rounded-full"
                  style={{
                    background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.05)',
                    color: isDark ? '#9aa59d' : '#66716a',
                  }}
                >
                  Erlang/OTP
                </span>
              </div>
              <h1
                className="text-2xl md:text-3xl font-black tracking-tight"
                style={{ color: isDark ? '#f6f7f3' : '#121915' }}
              >
                Mastering Erlang/OTP &amp; XMPP Systems
              </h1>
              <p
                className="text-xs md:text-sm mt-1 font-medium leading-relaxed max-w-2xl"
                style={{ color: isDark ? '#9aa59d' : '#66716a' }}
              >
                Progressive engineering curriculum modeled after Boot.dev: from functional term anatomy to actor loops, supervision trees, and distributed real-time protocol engines.
              </p>
            </div>
          </div>

          {/* Right: Progress Bar & Rank */}
          <div
            className="w-full md:w-80 flex flex-col gap-2.5 p-4 rounded-2xl border flex-shrink-0 z-10"
            style={{
              background: isDark ? 'rgba(0,0,0,0.35)' : 'rgba(236, 238, 232,0.70)',
              borderColor: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.06)',
            }}
          >
            <div className="flex items-center justify-between text-xs font-semibold">
              <span style={{ color: isDark ? '#eceee8' : '#1a2420' }}>{currentRank}</span>
              <span className="font-mono text-blue-500 font-bold">
                {completedCount}/{totalLessons} ({progressPercent}%)
              </span>
            </div>

            {/* Glowing Progress Track */}
            <div
              className="w-full h-3 rounded-full overflow-hidden p-0.5"
              style={{
                background: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.08)',
              }}
            >
              <motion.div
                className="h-full rounded-full"
                style={{
                  background: '#3a433e',
                  boxShadow: 'none',
                }}
                initial={{ width: 0 }}
                animate={{ width: `${progressPercent}%` }}
                transition={{ duration: 0.6, ease: 'easeOut' }}
              />
            </div>

            <div
              className="flex items-center justify-between text-[11px] font-medium"
              style={{ color: isDark ? '#66716a' : '#9aa59d' }}
            >
              <span>5 Thematic Worlds</span>
              <span className="font-mono font-bold text-amber-500 flex items-center gap-1">
                <Zap className="w-3.5 h-3.5 text-amber-500 fill-amber-500" />
                <span>{totalXp.toLocaleString()} XP Earned</span>
              </span>
            </div>
          </div>
        </motion.div>

        {/* ── The 5 Thematic Worlds ── */}
        <div className="space-y-10">
          {COURSE_WORLDS.map((world, worldIdx) => {
            const WorldIcon = WORLD_ICON_MAP[world.iconName] || Binary;
            const isExpanded = !!expandedWorlds[world.id];

            // Compute lessons in this world
            const worldLessons: any[] = [];
            world.chapterNumbers.forEach((chNum) => {
              if (allLessonsByChapter[chNum]) {
                worldLessons.push(...allLessonsByChapter[chNum]);
              }
            });

            const worldTotal = worldLessons.length;
            const worldCompleted = worldLessons.filter((l) => completedLevelIds.includes(l.id)).length;
            const isWorldComplete = worldTotal > 0 && worldCompleted === worldTotal;
            const isWorldActive = world.chapterNumbers.includes(activeChapter);

            return (
              <motion.section
                key={world.id}
                initial={{ opacity: 0, y: 24 }}
                animate={{ opacity: 1, y: 0 }}
                transition={{ duration: 0.38, delay: worldIdx * 0.07 }}
                className="world-section border"
                style={{
                  background: isDark
                    ? `rgba(26, 36, 32,0.68)`
                    : `rgba(255,255,255,0.78)`,
                  borderColor: isWorldActive
                    ? (isDark ? `${WORLD_ICON_STYLES[world.worldNumber]?.border || 'rgba(58, 67, 62,0.45)'}` : `${WORLD_ICON_STYLES[world.worldNumber]?.border || 'rgba(58, 67, 62,0.35)'}`)
                    : (isDark ? 'rgba(255,255,255,0.09)' : 'rgba(255,255,255,0.90)'),
                  boxShadow: isWorldActive
                    ? (isDark
                      ? `0 24px 60px rgba(0,0,0,0.60), inset 0 1px 0 rgba(255,255,255,0.20), 0 0 0 1px ${WORLD_ICON_STYLES[world.worldNumber]?.border || 'rgba(58, 67, 62,0.25)'}, 0 0 40px ${WORLD_ICON_STYLES[world.worldNumber]?.glow || 'rgba(58, 67, 62,0.15)'}`
                      : `0 20px 52px rgba(26, 36, 32,0.08), inset 0 1px 0 rgba(255,255,255,1), 0 0 0 1px ${WORLD_ICON_STYLES[world.worldNumber]?.border || 'rgba(58, 67, 62,0.25)'}`)
                    : (isDark
                      ? '0 20px 50px rgba(0,0,0,0.50), inset 0 1px 0 rgba(255,255,255,0.16)'
                      : '0 16px 48px rgba(26, 36, 32,0.06), inset 0 1px 0 rgba(255,255,255,1)'),
                }}
              >
                {/* ── World Banner Header ── */}
                <div
                  onClick={() => toggleWorld(world.id)}
                  className="p-5 md:p-6 flex items-center justify-between gap-4 cursor-pointer select-none transition-colors"
                  style={{
                    background: isDark
                      ? (isWorldActive ? 'rgba(58, 67, 62,0.08)' : 'rgba(255,255,255,0.02)')
                      : (isWorldActive ? 'rgba(58, 67, 62,0.05)' : 'rgba(236, 238, 232,0.50)'),
                    borderBottom: isExpanded
                      ? (isDark ? '1px solid rgba(255,255,255,0.08)' : '1px solid rgba(26, 36, 32,0.06)')
                      : 'none',
                  }}
                >
                  <div className="flex items-center gap-4 min-w-0">
                    {(() => {
                      const worldStyle = WORLD_ICON_STYLES[world.worldNumber] || WORLD_ICON_STYLES[1];
                      return (
                        <div
                          className="w-12 h-12 rounded-2xl flex items-center justify-center shadow-lg flex-shrink-0 transition-transform group-hover:scale-105"
                          style={{
                            background: isDark ? worldStyle.darkBg : worldStyle.lightBg,
                            border: isDark ? `1.5px solid ${worldStyle.border}` : '1.5px solid rgba(255,255,255,0.40)',
                            boxShadow: isDark
                              ? `0 0 20px ${worldStyle.glow}`
                              : `0 6px 18px ${worldStyle.glow}, 0 2px 4px rgba(0,0,0,0.10)`,
                            color: isDark ? worldStyle.color : '#FFFFFF',
                          }}
                        >
                          <WorldIcon
                            className="w-6 h-6 stroke-[2.2]"
                            style={{ filter: isDark ? 'none' : 'drop-shadow(0 1px 2px rgba(0,0,0,0.25))' }}
                          />
                        </div>
                      );
                    })()}
                    <div className="min-w-0">
                      <div className="flex items-center gap-2 mb-1 flex-wrap">
                        <span
                          className="text-xs font-bold font-mono tracking-wider uppercase px-2 py-0.5 rounded-md"
                          style={{
                            background: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.06)',
                            color: world.accentColor,
                          }}
                        >
                          World {world.worldNumber}
                        </span>
                        {isWorldComplete && (
                          <span className="flex items-center gap-1 text-[11px] font-bold text-emerald-500 bg-emerald-500/10 px-2 py-0.5 rounded-full border border-emerald-500/20">
                            <CheckCircle2 className="w-3 h-3" />
                            <span>Mastered</span>
                          </span>
                        )}
                        {isWorldActive && !isWorldComplete && (
                          <span className="flex items-center gap-1 text-[11px] font-bold text-blue-500 bg-blue-500/10 px-2 py-0.5 rounded-full border border-blue-500/20">
                            <PlayCircle className="w-3 h-3" />
                            <span>In Progress</span>
                          </span>
                        )}
                        <span
                          className="text-xs font-medium"
                          style={{ color: isDark ? '#66716a' : '#9aa59d' }}
                        >
                          Trophy: {world.rankReward}
                        </span>
                      </div>
                      <h2
                        className="text-base sm:text-lg md:text-xl font-bold tracking-tight break-words leading-snug"
                        style={{ color: isDark ? '#f6f7f3' : '#121915' }}
                      >
                        {world.title}
                      </h2>
                      <p
                        className="text-xs mt-1 font-medium break-words leading-relaxed"
                        style={{ color: isDark ? '#9aa59d' : '#66716a' }}
                      >
                        {world.subtitle}
                      </p>
                    </div>
                  </div>

                  {/* Progress & Accordion Toggle */}
                  <div className="flex items-center gap-4 flex-shrink-0">
                    <div className="text-right hidden sm:block">
                      <div
                        className="text-xs font-mono font-bold"
                        style={{ color: isDark ? '#c6ccc2' : '#3a433e' }}
                      >
                        {worldCompleted}/{worldTotal} Lessons
                      </div>
                      <div
                        className="text-[11px] font-medium"
                        style={{ color: isDark ? '#66716a' : '#9aa59d' }}
                      >
                        {world.chapterNumbers.length} Chapter{world.chapterNumbers.length > 1 ? 's' : ''}
                      </div>
                    </div>
                    <button
                      className="w-8 h-8 rounded-full flex items-center justify-center transition-transform duration-200"
                      style={{
                        background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)',
                        color: isDark ? '#c6ccc2' : '#515b55',
                        transform: isExpanded ? 'rotate(180deg)' : 'rotate(0deg)',
                      }}
                    >
                      <ChevronDown className="w-4 h-4" />
                    </button>
                  </div>
                </div>

                {/* ── Chapters & Lessons Grid ── */}
                <AnimatePresence>
                  {isExpanded && (
                    <motion.div
                      initial={{ height: 0, opacity: 0 }}
                      animate={{ height: 'auto', opacity: 1 }}
                      exit={{ height: 0, opacity: 0 }}
                      transition={{ duration: 0.25 }}
                      className="p-5 md:p-6 space-y-8"
                    >
                      {world.chapterNumbers.map((chNum) => {
                        const chapterInfo = CHAPTERS.find((c) => c.num === chNum);
                        const lessons = allLessonsByChapter[chNum] || [];
                        const isCurrentChapter = activeChapter === chNum;

                        const prevChapterLessons = (ALL_CURRICULUM_CHAPTERS as any)[chNum - 1] || [];
                        const prevFinalLesson = prevChapterLessons.length > 0 ? prevChapterLessons[prevChapterLessons.length - 1] : null;
                        const isPrevChapterDone = prevFinalLesson ? completedLevelIds.includes(prevFinalLesson.id) : true;

                        const isChapterUnlocked = (() => {
                          if (devModeUnlockedAll || chNum === 1) return true;
                          if (!isPrevChapterDone) return false;
                          if (chNum > 4 && !isAuthed) return false;
                          return true;
                        })();

                        return (
                          <div key={chNum} className="space-y-3.5">
                            {/* Chapter Header Line — Fully responsive, no height constraint clipping */}
                            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 pb-2.5 border-b border-slate-200/60 dark:border-white/10">
                              <div className="flex items-center gap-2 flex-wrap min-w-0">
                                <span
                                  className="text-xs font-extrabold px-2 py-0.5 rounded-md shrink-0"
                                  style={{
                                    background: isDark ? 'rgba(102, 113, 106,0.20)' : 'rgba(81, 91, 85,0.12)',
                                    color: isDark ? '#c6ccc2' : '#515b55',
                                  }}
                                >
                                  CH{chNum}
                                </span>
                                <h3
                                  className="text-sm font-bold tracking-tight"
                                  style={{ color: isDark ? '#eceee8' : '#1a2420' }}
                                >
                                  {chapterInfo?.title || `Chapter ${chNum}`}
                                </h3>
                                {!isChapterUnlocked && !devModeUnlockedAll && (
                                  <span className="flex items-center gap-1 text-[10px] font-semibold px-2 py-0.5 rounded-full border shrink-0"
                                    style={{
                                      background: chNum > 4 && !isAuthed && isPrevChapterDone
                                        ? (isDark ? 'rgba(169, 5, 51,0.15)' : 'rgba(169, 5, 51,0.10)')
                                        : (isDark ? 'rgba(255,255,255,0.05)' : 'rgba(26, 36, 32,0.04)'),
                                      borderColor: chNum > 4 && !isAuthed && isPrevChapterDone
                                        ? (isDark ? 'rgba(169, 5, 51,0.30)' : 'rgba(169, 5, 51,0.25)')
                                        : (isDark ? 'rgba(255,255,255,0.10)' : 'rgba(26, 36, 32,0.10)'),
                                      color: chNum > 4 && !isAuthed && isPrevChapterDone
                                        ? (isDark ? '#e2557a' : '#8a0429')
                                        : (isDark ? '#9aa59d' : '#66716a'),
                                    }}
                                  >
                                    <Lock className="w-2.5 h-2.5" />
                                    <span>{chNum > 4 && !isAuthed && isPrevChapterDone ? 'Sign In to Unlock' : `Prerequisite: CH${chNum - 1}`}</span>
                                  </span>
                                )}
                                {isCurrentChapter && (
                                  <span className="text-[10px] font-bold px-1.5 py-0.5 rounded-full bg-blue-500/10 text-blue-500 border border-blue-500/20 shrink-0">
                                    Current Chapter
                                  </span>
                                )}
                              </div>
                              <span
                                className="text-xs font-mono font-medium self-end sm:self-auto shrink-0"
                                style={{ color: isDark ? '#66716a' : '#9aa59d' }}
                              >
                                {lessons.filter((l: any) => completedLevelIds.includes(l.id)).length}/{lessons.length} Passed
                              </span>
                            </div>

                            {/* Lesson Cards Grid */}
                            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
                              {lessons.map((lesson: any) => {
                                const isCompleted = completedLevelIds.includes(lesson.id);
                                const isCurrent = activeChapter === chNum && activeLesson === lesson.lessonNumber;
                                const access = checkLessonAccess(chNum, lesson.lessonNumber, completedLevelIds, devModeUnlockedAll, isAuthed);
                                const isAccessible = !isHydrated || access.isUnlocked || isCompleted || isCurrent;

                                return (
                                  <div
                                    key={lesson.id}
                                    id={`syllabus-lesson-${lesson.id}`}
                                    data-world={String(world.worldNumber)}
                                    onClick={() => handleSelectLesson(chNum, lesson.lessonNumber, lesson.id)}
                                    className={`lesson-card flex flex-col justify-between border ${
                                      isCurrent ? 'lesson-card-active' : ''
                                    }`}
                                    style={{
                                      padding: '14px',
                                      background: isCurrent
                                        ? (isDark ? 'rgba(58, 67, 62,0.12)' : 'rgba(58, 67, 62,0.06)')
                                        : isCompleted
                                        ? (isDark ? 'rgba(47, 125, 79,0.06)' : 'rgba(47, 125, 79,0.04)')
                                        : !isAccessible
                                        ? (isDark ? 'rgba(26, 36, 32,0.40)' : 'rgba(236, 238, 232,0.60)')
                                        : (isDark ? 'rgba(255,255,255,0.03)' : 'rgba(255,255,255,0.68)'),
                                      borderColor: isCurrent
                                        ? 'rgba(58, 67, 62,0.40)'
                                        : isCompleted
                                        ? (isDark ? 'rgba(47, 125, 79,0.22)' : 'rgba(47, 125, 79,0.18)')
                                        : !isAccessible
                                        ? (isDark ? 'rgba(255,255,255,0.05)' : 'rgba(26, 36, 32,0.06)')
                                        : (isDark ? 'rgba(255,255,255,0.07)' : 'rgba(255,255,255,0.90)'),
                                      boxShadow: isCurrent
                                        ? undefined /* handled by lesson-card-active class */
                                        : isDark
                                        ? 'inset 0 1px 0 rgba(255,255,255,0.12), 0 2px 8px rgba(0,0,0,0.30)'
                                        : 'inset 0 1px 0 rgba(255,255,255,1), 0 2px 8px rgba(26, 36, 32,0.04)',
                                      opacity: !isAccessible && !isCurrent ? 0.78 : 1,
                                    }}
                                  >
                                    <div>
                                      {/* Top Row: Lesson Number, Type, & Difficulty */}
                                      <div className="flex items-center justify-between mb-2.5">
                                        <div className="flex items-center gap-1.5 flex-wrap">
                                          <span
                                            className="px-1.5 py-0.5 rounded text-[10px] font-mono font-extrabold"
                                            style={{
                                              background: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.06)',
                                              color: isDark ? '#dde1d9' : '#26302b',
                                            }}
                                          >
                                            L{lesson.lessonNumber}
                                          </span>
                                          <LessonTypeBadge type={lesson.lessonType} isDark={isDark} />
                                          <DifficultyBadge difficulty={lesson.difficulty} isDark={isDark} />
                                        </div>

                                        {/* Status Indicator */}
                                        <div>
                                          {!isHydrated ? (
                                            <span className="flex items-center gap-1 text-[10px] font-medium text-slate-400 bg-slate-400/10 px-2 py-0.5 rounded-full border border-slate-400/20 animate-pulse">
                                              <span className="w-1.5 h-1.5 rounded-full bg-slate-400" />
                                              <span>Syncing...</span>
                                            </span>
                                          ) : isCompleted ? (
                                            <span className="flex items-center gap-1 text-[10px] font-bold text-emerald-500 bg-emerald-500/10 px-2 py-0.5 rounded-full border border-emerald-500/20">
                                              <CheckCircle2 className="w-3 h-3" />
                                              <span>Passed</span>
                                            </span>
                                          ) : isCurrent ? (
                                            <span className="flex items-center gap-1 text-[10px] font-bold text-blue-500 bg-blue-500/10 px-2 py-0.5 rounded-full border border-blue-500/20">
                                              <PlayCircle className="w-3 h-3" />
                                              <span>Active</span>
                                            </span>
                                          ) : !isAccessible ? (
                                            <span
                                              title="Recommended: Complete earlier lessons first. Click to jump in anyway."
                                              className="flex items-center gap-1 text-[10px] font-semibold px-2 py-0.5 rounded-full border opacity-75"
                                              style={{
                                                background: isDark ? 'rgba(255,255,255,0.05)' : 'rgba(26, 36, 32,0.04)',
                                                borderColor: isDark ? 'rgba(255,255,255,0.10)' : 'rgba(26, 36, 32,0.10)',
                                                color: isDark ? '#9aa59d' : '#66716a',
                                              }}
                                            >
                                              <Lock className="w-2.5 h-2.5 opacity-70" />
                                              <span>Locked</span>
                                            </span>
                                          ) : (
                                            <span
                                              className="text-[10px] font-bold flex items-center gap-0.5 group-hover:text-blue-500 transition-colors"
                                              style={{ color: isDark ? '#66716a' : '#9aa59d' }}
                                            >
                                              <span>Open</span>
                                              <ArrowRight className="w-3 h-3 group-hover:translate-x-0.5 transition-transform" />
                                            </span>
                                          )}
                                        </div>
                                      </div>

                                      {/* Lesson Title */}
                                      <h4
                                        className="text-xs font-bold group-hover:text-blue-500 transition-colors leading-snug mb-1.5 flex items-start gap-1.5 break-words"
                                        style={{ color: isDark ? '#f6f7f3' : '#121915' }}
                                      >
                                        {lesson.lessonType === 'incident_triage' && (
                                          <AlertTriangle className="w-3.5 h-3.5 text-rose-500 flex-shrink-0 mt-0.5" />
                                        )}
                                        <span>{lesson.title}</span>
                                      </h4>
                                    </div>

                                    {/* Footer: Time + XP */}
                                    <div
                                      className="pt-2.5 mt-2 border-t flex items-center justify-between text-[11px]"
                                      style={{ borderColor: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.05)' }}
                                    >
                                      <div
                                        className="flex items-center gap-1 font-medium"
                                        style={{ color: isDark ? '#66716a' : '#9aa59d' }}
                                      >
                                        <Clock className="w-3 h-3" />
                                        <span>{lesson.estimatedMinutes || 15} min</span>
                                      </div>

                                      <div className="flex items-center gap-1 font-mono font-bold text-amber-500">
                                        <Sparkles className="w-3 h-3 fill-amber-500/20" />
                                        <span>+{lesson.xpReward || 100} XP</span>
                                      </div>
                                    </div>
                                  </div>
                                );
                              })}
                            </div>
                          </div>
                        );
                      })}
                    </motion.div>
                  )}
                </AnimatePresence>
              </motion.section>
            );
          })}
        </div>
      </div>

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
    </div>
  );
}
