'use client';

import React, { useEffect, useMemo } from 'react';
import { useParams, useRouter } from 'next/navigation';
import { Lock, ArrowRight } from 'lucide-react';
import { BootDevTopBar } from '../../../components/navigation/BootDevTopBar';
import { checkLessonAccessById } from '../../../lib/curriculumAccess';
import { LessonSplitView } from '../../../components/workspace/LessonSplitView';
import { CapstoneStudioView } from '../../../components/workspace/CapstoneStudioView';
import { CurriculumWorldMap } from '../../../components/curriculum/CurriculumWorldMap';
import { ReferencesVaultView } from '../../../components/references/ReferencesVaultView';
import { GlassWorkspace } from '../../../components/workspace/GlassWorkspace';
import { CommandPalette } from '../../../components/workspace/CommandPalette';
import { BadgeCelebrationModal } from '../../../components/workspace/BadgeCelebrationModal';
import { LessonSuccessToast } from '../../../components/workspace/LessonSuccessToast';
import { useWorkspaceStore } from '../../../state/useWorkspaceStore';
import { wsMux } from '../../../lib/ws-multiplexer';
import { getLessonByChapterAndNum, getLessonById } from '../../../data/curriculumCatalog';

export default function LessonPage() {
  const params = useParams();
  const router = useRouter();
  const rawLessonId = params?.lessonId as string | undefined;

  const {
    activeView,
    setActiveView,
    runVerificationSuite,
    bootDevView,
    setBootDevView,
    activeChapter,
    activeLesson,
    activeExerciseId,
    switchExercise,
    theme,
    currentUser,
    completedLevelIds,
    devModeUnlockedAll,
    celebrationBadge,
    isBadgeCelebrationOpen,
    closeBadgeCelebration,
    isAuthModalOpen,
    setIsAuthModalOpen,
    isHydrated,
    hydrateFromStorageAndDb,
  } = useWorkspaceStore();

  const isDark = theme === 'dark';

  // Client-side hydration of user progress from localStorage & Neon DB
  useEffect(() => {
    hydrateFromStorageAndDb();
  }, [hydrateFromStorageAndDb]);

  const isAuthed = (typeof window !== 'undefined' && localStorage.getItem('bf_is_authenticated') === 'true') || (!currentUser?.isGuest && currentUser?.id !== 'guest');

  // Check if current route lesson is unlocked
  const currentAccess = useMemo(() => {
    if (!rawLessonId) return { isUnlocked: true };
    return checkLessonAccessById(rawLessonId, completedLevelIds, devModeUnlockedAll, isAuthed);
  }, [rawLessonId, completedLevelIds, devModeUnlockedAll, isAuthed]);

  // Sync route params with store state (responds strictly to URL changes, preventing bounce loops)
  useEffect(() => {
    if (rawLessonId) {
      switchExercise(rawLessonId);
      setBootDevView('lesson');
      try {
        localStorage.setItem('beamforge_active_exercise', rawLessonId);
      } catch {}
    }
  }, [rawLessonId, switchExercise, setBootDevView]);

  // Connect WebSocket & keyboard shortcuts
  useEffect(() => {
    wsMux.connect();

    const handleKeyDown = (e: KeyboardEvent) => {
      // Cmd+Enter / Ctrl+Enter → Submit
      if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
        e.preventDefault();
        runVerificationSuite(rawLessonId);
      }
      // Cmd+M / Ctrl+M → Jump to Syllabus
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'm') {
        e.preventDefault();
        router.push('/syllabus');
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [runVerificationSuite, router]);

  // Lookup active lesson from catalog
  const currentLesson = useMemo(() => {
    if (rawLessonId) {
      const fromId = getLessonById(rawLessonId);
      if (fromId) return fromId;
    }
    return (
      getLessonByChapterAndNum(activeChapter, activeLesson) ||
      getLessonById(activeExerciseId) ||
      getLessonById('ch01-l01')!
    );
  }, [rawLessonId, activeChapter, activeLesson, activeExerciseId]);

  // Render content based on active view and chapter
  const renderContent = () => {
    if (activeView === 'curriculum_map' || bootDevView === 'syllabus') {
      return <CurriculumWorldMap />;
    }
    if (activeView === 'references') {
      return <ReferencesVaultView />;
    }
    if (activeChapter === 12 || rawLessonId?.startsWith('ch12-')) {
      return <CapstoneStudioView key={currentLesson.id} />;
    }
    return <LessonSplitView key={currentLesson.id} lesson={currentLesson} />;
  };

  return (
    <main className="flex flex-col h-screen h-dvh w-screen overflow-hidden relative bg-[#eceee8] dark:bg-[#121915] text-[#18212b] dark:text-[#F0F4FC] transition-colors duration-300">
      {/* Top Floating Glass Bar */}
      <BootDevTopBar />

      {/* Lock notice for capstone studio only; lessons show it inside the guide pane. */}
      {!currentAccess.isUnlocked && currentAccess.prerequisite && (activeChapter === 12 || rawLessonId?.startsWith('ch12-')) && (
        <div
          id="locked-lesson-banner"
          role="status"
          className="fixed bottom-4 left-4 z-40 flex w-[min(34rem,calc(100vw-2rem))] flex-col items-start justify-between gap-3 rounded-md border border-bf-rule-strong bg-bf-surface p-3.5 shadow-glass-popover"
        >
          <div className="flex min-w-0 items-start gap-2.5">
            <Lock className="mt-0.5 h-4 w-4 flex-shrink-0 text-bf-muted" aria-hidden />
            <p className="break-words text-sm leading-snug text-bf-ink-2">
              <strong className="font-semibold text-bf-ink">This milestone is locked. </strong>
              {currentAccess.prerequisite.message}
            </p>
          </div>
          {currentAccess.prerequisite.type === 'auth_required' ? (
            <button
              onClick={() => setIsAuthModalOpen(true)}
              className="inline-flex h-9 flex-shrink-0 cursor-pointer items-center rounded-md bg-bf-accent px-3.5 text-sm font-semibold text-bf-on-accent hover:bg-bf-accent-hover"
            >
              Sign in
            </button>
          ) : (
            <button
              onClick={() => router.push(`/learn/${currentAccess.prerequisite!.prereqLessonId}`)}
              className="inline-flex h-9 flex-shrink-0 cursor-pointer items-center gap-1.5 rounded-md bg-bf-accent px-3.5 text-sm font-semibold text-bf-on-accent hover:bg-bf-accent-hover"
            >
              <span>Go to prerequisite</span>
              <ArrowRight className="h-3.5 w-3.5" aria-hidden />
            </button>
          )}
        </div>
      )}

      {/* Main Workspace Layout */}
      <div className="flex-1 h-full w-full overflow-hidden">
        {renderContent()}
      </div>

      {/* Legacy Inspector Workspace if opened */}
      {activeView === 'inspector' && (
        <div className="absolute inset-0 z-20 pt-14">
          <GlassWorkspace />
        </div>
      )}

      {/* Command Palette */}
      <CommandPalette />

      {/* Lesson Success Floating Toast */}
      <LessonSuccessToast />

      {/* Badge Celebration Modal */}
      {isBadgeCelebrationOpen && celebrationBadge && (
        <BadgeCelebrationModal
          badge={celebrationBadge}
          isUnlocked={true}
          userName={currentUser?.name || 'Explorer'}
          userRole={currentUser?.role || 'BEAM Newcomer'}
          userLevel={currentUser?.level || 1}
          isDark={theme === 'dark'}
          onClose={closeBadgeCelebration}
        />
      )}
    </main>
  );
}
