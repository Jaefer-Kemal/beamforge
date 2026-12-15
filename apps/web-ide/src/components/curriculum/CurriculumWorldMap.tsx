'use client';

import React, { useEffect, useMemo, useState } from 'react';
import { useRouter } from 'next/navigation';
import { Check, ChevronDown, Lock } from 'lucide-react';
import { COURSE_WORLDS } from '../../data/courseWorlds';
import { ALL_CURRICULUM_CHAPTERS } from '../../data/chapters';
import { useWorkspaceStore } from '../../state/useWorkspaceStore';
import { PrerequisiteModal } from '../workspace/PrerequisiteModal';
import { checkLessonAccess, LessonPrerequisiteInfo } from '../../lib/curriculumAccess';
import {
  COURSE_TOTAL,
  chapterProgress,
  completedSet,
  completedTotal,
  courseItem,
  itemLabel,
  nextUnfinished,
  worldProgress,
  type CourseItem,
} from '../../lib/courseStats';
import { lessonXpReward } from '../../lib/xp';

const SHOW_TESTER_TOGGLE = process.env.NODE_ENV !== 'production' || process.env.NEXT_PUBLIC_TESTER_MODE === '1';
const FREE_CHAPTERS = 4;

interface LessonMeta {
  minutes?: number;
  kind: string;
}

/** Plain-text lesson metadata (type and time) keyed by lesson id. */
function buildLessonMeta(): Record<string, LessonMeta> {
  const out: Record<string, LessonMeta> = {};
  for (let ch = 1; ch <= 11; ch++) {
    const list: any[] = (ALL_CURRICULUM_CHAPTERS as any)[ch] || [];
    for (const l of list) {
      const kind =
        l.lessonType === 'incident_triage' ? 'Incident' : l.lessonType === 'problem_set' ? 'Problem set' : l.lessonType === 'guided_demo' ? 'Guided demo' : 'Lesson';
      out[l.id] = { kind, minutes: l.estimatedMinutes };
    }
  }
  return out;
}

export function CurriculumWorldMap() {
  const {
    theme,
    completedLevelIds,
    activeChapter,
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

  const router = useRouter();
  const [mounted, setMounted] = useState(false);
  const [scrolled, setScrolled] = useState(false);
  useEffect(() => setMounted(true), []);

  const isAuthed =
    mounted &&
    ((typeof window !== 'undefined' && localStorage.getItem('bf_is_authenticated') === 'true') ||
      (!currentUser?.isGuest && currentUser?.id !== 'guest'));

  const lessonMeta = useMemo(buildLessonMeta, []);
  const done = useMemo(() => completedSet(completedLevelIds), [completedLevelIds]);
  const doneCount = completedTotal(completedLevelIds);
  const pct = Math.round((doneCount / COURSE_TOTAL) * 100);
  const chapters = useMemo(() => chapterProgress(completedLevelIds), [completedLevelIds]);
  const worlds = useMemo(() => worldProgress(completedLevelIds), [completedLevelIds]);
  const next = nextUnfinished(completedLevelIds);

  // Open the chapter you are working in. The rest stay collapsed so the page reads as a table of contents.
  const [open, setOpen] = useState<Record<number, boolean>>({});
  const [seeded, setSeeded] = useState(false);
  useEffect(() => {
    if (seeded || !isHydrated) return;
    setOpen({ [next?.chapter ?? activeChapter ?? 1]: true });
    setSeeded(true);
  }, [seeded, isHydrated, next, activeChapter]);

  const [prereqModalData, setPrereqModalData] = useState<LessonPrerequisiteInfo | null>(null);
  const [isPrereqModalOpen, setIsPrereqModalOpen] = useState(false);

  const openItem = (item: CourseItem) => {
    const access = checkLessonAccess(item.chapter, item.number, completedLevelIds, devModeUnlockedAll, isAuthed);
    if (isHydrated && !access.isUnlocked && access.prerequisite) {
      setPrereqModalData(access.prerequisite);
      setIsPrereqModalOpen(true);
      return;
    }
    setActiveChapter(item.chapter);
    setActiveLesson(item.number);
    switchExercise(item.id);
    setBootDevView('lesson');
    router.push(`/learn/${item.id}`);
  };

  const chapterLockReason = (num: number): string | null => {
    if (devModeUnlockedAll || num === 1) return null;
    const first = checkLessonAccess(num, 1, completedLevelIds, devModeUnlockedAll, isAuthed);
    if (first.isUnlocked) return null;
    if (num > FREE_CHAPTERS && !isAuthed) {
      const prev = chapters.find((c) => c.num === num - 1);
      return prev && prev.done === prev.total ? 'Needs a free account' : `Finish chapter ${num - 1} first`;
    }
    return `Finish chapter ${num - 1} first`;
  };

  return (
    <div
      className="h-full w-full overflow-y-auto bg-bf-bg pb-24 pt-14 text-bf-ink"
      onScroll={(e) => setScrolled(e.currentTarget.scrollTop > 260)}
    >
      {/* Compact progress strip: sticks to the top while scrolling, mainly useful on phones. */}
      <div className="sticky top-0 z-10 border-b border-bf-rule bg-bf-surface">
        <div className="mx-auto flex max-w-3xl items-center gap-3 px-4 py-2.5 sm:px-6">
          <div className="min-w-0 flex-1">
            <div className="flex items-baseline justify-between gap-3 text-sm tabular-nums">
              <span className="font-medium">
                {doneCount} of {COURSE_TOTAL} complete
              </span>
              <span className="hidden text-bf-muted sm:inline">{totalXp.toLocaleString('en-US')} XP</span>
            </div>
            <div
              className="mt-1.5 h-1.5 rounded-full bg-bf-surface-2"
              role="progressbar"
              aria-label="Course progress"
              aria-valuemin={0}
              aria-valuemax={COURSE_TOTAL}
              aria-valuenow={doneCount}
            >
              <div className="h-full rounded-full bg-bf-accent" style={{ width: `${pct}%` }} />
            </div>
          </div>
          {next && scrolled && (
            <button
              id="syllabus-continue-strip"
              onClick={() => openItem(next)}
              className="h-9 flex-shrink-0 rounded-md bg-bf-accent px-3.5 text-sm font-semibold text-bf-on-accent hover:bg-bf-accent-hover"
            >
              {doneCount === 0 ? 'Start' : 'Continue'}
            </button>
          )}
        </div>
      </div>

      <div className="mx-auto max-w-3xl px-4 sm:px-6">
        <header className="pt-8 pb-6">
          <h1 className="text-2xl font-semibold tracking-tight sm:text-3xl">Erlang/OTP, from pattern matching to a production XMPP server</h1>
          <p className="mt-2 max-w-[65ch] text-bf-ink-2 leading-relaxed">
            Twelve chapters in five parts. Each lesson is graded by a real BEAM, and the last chapter builds a complete XMPP server.
          </p>
        </header>

        {next && (
          <section aria-label="Continue" className="mb-8 rounded-lg border border-bf-rule bg-bf-surface p-5">
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div className="min-w-0">
                <p className="text-sm text-bf-muted">{doneCount === 0 ? 'Start here' : 'Up next'}</p>
                <p className="mt-1 text-lg font-semibold leading-snug">{next.title}</p>
                <p className="text-sm text-bf-muted">{itemLabel(next)}</p>
              </div>
              <button
                onClick={() => openItem(next)}
                className="h-11 rounded-md bg-bf-accent px-5 text-sm font-semibold text-bf-on-accent hover:bg-bf-accent-hover"
              >
                {doneCount === 0 ? 'Start lesson' : 'Continue'}
              </button>
            </div>
          </section>
        )}

        {SHOW_TESTER_TOGGLE && (
          <label className="mb-6 flex cursor-pointer items-center gap-2 text-sm text-bf-muted">
            <input type="checkbox" checked={devModeUnlockedAll} onChange={toggleDevModeUnlockedAll} className="h-4 w-4" />
            Tester mode: unlock every lesson
          </label>
        )}

        <div className="space-y-10">
          {COURSE_WORLDS.map((world) => {
            const wp = worlds.find((w) => w.worldNumber === world.worldNumber)!;
            const guestBoundary = !isAuthed && world.chapterNumbers.includes(FREE_CHAPTERS + 1);
            return (
              <section key={world.id} aria-labelledby={`world-${world.worldNumber}`}>
                <div className="flex items-baseline justify-between gap-4 border-b border-bf-rule-strong pb-2">
                  <h2 id={`world-${world.worldNumber}`} className="text-base font-semibold">
                    Part {world.worldNumber}: {world.title}
                  </h2>
                  <span className="flex-shrink-0 text-sm tabular-nums text-bf-muted">
                    {wp.done}/{wp.total}
                  </span>
                </div>

                <ol>
                  {world.chapterNumbers.map((num) => {
                    const ch = chapters.find((c) => c.num === num)!;
                    const lock = chapterLockReason(num);
                    const isOpen = !!open[num];
                    const complete = ch.done === ch.total;
                    return (
                      <React.Fragment key={num}>
                        {guestBoundary && num === FREE_CHAPTERS + 1 && (
                          <li className="my-3 flex flex-wrap items-center justify-between gap-3 rounded-md border border-bf-rule-strong bg-bf-surface-2 px-4 py-3">
                            <p className="text-sm text-bf-ink-2">Chapters 1 to {FREE_CHAPTERS} are free. Create a free account to continue from chapter {FREE_CHAPTERS + 1}.</p>
                            <button
                              onClick={() => setIsAuthModalOpen(true)}
                              className="h-9 rounded-md border border-bf-rule-strong px-3.5 text-sm font-semibold hover:bg-bf-surface"
                            >
                              Create account
                            </button>
                          </li>
                        )}
                        <li className="border-b border-bf-rule">
                          <button
                            id={`syllabus-chapter-${num}`}
                            onClick={() => setOpen((o) => ({ ...o, [num]: !o[num] }))}
                            aria-expanded={isOpen}
                            aria-controls={`chapter-panel-${num}`}
                            className="grid w-full grid-cols-[2rem_minmax(0,1fr)_auto_1rem] items-center gap-x-3 py-3.5 text-left hover:bg-bf-surface-2/60"
                          >
                            <span className="font-mono text-sm tabular-nums text-bf-muted">{num}</span>
                            <span className="min-w-0">
                              <span className={`block truncate font-medium ${lock ? 'text-bf-ink-2' : ''}`}>{ch.title}</span>
                              {lock && (
                                <span className="mt-0.5 flex items-center gap-1 text-sm text-bf-muted">
                                  <Lock className="h-3.5 w-3.5" aria-hidden />
                                  {lock}
                                </span>
                              )}
                            </span>
                            <span className={`text-sm tabular-nums ${complete ? 'text-bf-pass' : 'text-bf-muted'}`}>
                              {complete ? 'Complete' : `${ch.done}/${ch.total}`}
                            </span>
                            <ChevronDown className={`h-4 w-4 text-bf-muted transition-transform ${isOpen ? 'rotate-180' : ''}`} aria-hidden />
                          </button>

                          {isOpen && (
                            <ul id={`chapter-panel-${num}`} className="pb-3 pl-11">
                              {ch.items.map((item) => {
                                const isDone = done.has(item.id);
                                const isNext = next?.id === item.id;
                                const meta = lessonMeta[item.id];
                                const locked = !isDone && !devModeUnlockedAll && !checkLessonAccess(item.chapter, item.number, completedLevelIds, devModeUnlockedAll, isAuthed).isUnlocked;
                                const sub = item.kind === 'milestone' ? 'Capstone milestone' : [meta?.kind, meta?.minutes ? `${meta.minutes} min` : null].filter(Boolean).join(' · ');
                                return (
                                  <li key={item.id}>
                                    <button
                                      id={`syllabus-lesson-${item.id}`}
                                      onClick={() => openItem(item)}
                                      aria-label={`${item.title}${isDone ? ', complete' : locked ? ', locked' : ''}`}
                                      className={`grid w-full grid-cols-[1.5rem_minmax(0,1fr)_auto] items-center gap-x-3 rounded-md py-2.5 pr-2 text-left hover:bg-bf-surface-2 ${locked ? 'text-bf-muted' : ''}`}
                                    >
                                      <span className="flex justify-center" aria-hidden>
                                        {isDone ? (
                                          <Check className="h-4 w-4 text-bf-pass" />
                                        ) : locked && !lock ? (
                                          <Lock className="h-3.5 w-3.5" />
                                        ) : (
                                          <span className={`h-3.5 w-3.5 rounded-full border-2 ${isNext ? 'border-bf-accent' : lock ? 'border-bf-rule' : 'border-bf-rule-strong'}`} />
                                        )}
                                      </span>
                                      <span className="min-w-0">
                                        <span className={`block text-sm leading-snug ${isNext ? 'font-semibold' : ''}`}>
                                          <span className="mr-2 font-mono tabular-nums text-bf-muted">{item.number}</span>
                                          {item.title}
                                        </span>
                                        {sub && <span className="mt-0.5 block text-xs text-bf-muted">{sub}</span>}
                                      </span>
                                      <span className="text-xs tabular-nums text-bf-muted">{isDone ? '' : `+${lessonXpReward(item.id)} XP`}</span>
                                    </button>
                                  </li>
                                );
                              })}
                            </ul>
                          )}
                        </li>
                      </React.Fragment>
                    );
                  })}
                </ol>
              </section>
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
          isDark={theme === 'dark'}
          onClose={() => setIsPrereqModalOpen(false)}
          onOpenAuthModal={() => {
            setIsPrereqModalOpen(false);
            setIsAuthModalOpen(true);
          }}
          onGoToPrerequisite={(lessonId) => {
            const target = courseItem(lessonId);
            setActiveChapter(target?.chapter ?? prereqModalData.prereqChapterNum);
            setActiveLesson(target?.number ?? (prereqModalData.prereqLessonNum || 1));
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
