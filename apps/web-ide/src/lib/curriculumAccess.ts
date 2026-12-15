import { ALL_CURRICULUM_CHAPTERS, ALL_LESSONS_FLAT, getLessonById } from '../data/curriculumCatalog';
import { CHAPTERS } from '../data/chapterMeta';

export type PrerequisiteType = 'same_chapter' | 'previous_chapter' | 'auth_required';

export interface LessonPrerequisiteInfo {
  type: PrerequisiteType;
  targetChapterNum: number;
  targetChapterTitle: string;
  targetLessonNum: number;
  targetLessonId: string;
  targetLessonTitle: string;
  prereqChapterNum: number;
  prereqLessonId: string;
  prereqLessonTitle: string;
  prereqLessonNum: number;
  message: string;
}

export interface LessonAccessResult {
  isUnlocked: boolean;
  prerequisite?: LessonPrerequisiteInfo;
}

/**
 * Synchronously retrieves completed lesson IDs strictly scoped to the active user
 * across store state and active user-scoped local storage keys.
 * Guarantees zero-latency access evaluation on fresh page reloads before async DB hydration,
 * while preventing cross-profile leakage from other cached user accounts.
 */
export function getSynchronousCompletedLevelIds(storeCompleted: string[] = [], userId?: string): string[] {
  const completed = new Set<string>(storeCompleted || []);
  if (typeof window === 'undefined') return Array.from(completed);
  try {
    const currentUid = userId || localStorage.getItem('bf_current_user_id') || 'guest';
    const userCompletedPrefix = `beamforge_completed_${currentUid}_`;

    // 1. Scan user-scoped completion flags: beamforge_completed_${currentUid}_${lid}
    for (let i = 0; i < localStorage.length; i++) {
      const k = localStorage.key(i);
      if (!k) continue;
      if (k.startsWith(userCompletedPrefix)) {
        const val = localStorage.getItem(k);
        if (val === 'true') {
          const lid = k.slice(userCompletedPrefix.length);
          if (lid) completed.add(lid);
        }
      }
    }

    // 2. Read cached profile specifically for currentUid
    const profileRaw = localStorage.getItem(`beamforge_user_${currentUid}`);
    if (profileRaw) {
      try {
        const u = JSON.parse(profileRaw);
        if (Array.isArray(u.completedLevelIds)) {
          u.completedLevelIds.forEach((id: string) => completed.add(id));
        }
      } catch {}
    }
  } catch {}
  return Array.from(completed);
}

/**
 * Checks whether a specific chapter and lesson are unlocked based on user progress.
 * Enforces sequential pedagogical progression:
 * - Chapter 1 Lesson 1 is always unlocked for everyone.
 * - Chapters 1 through 4 are 100% free for Guest learners.
 * - Chapter 5 through 12 require an authenticated account.
 * - For Chapter N (N > 1), Chapter N-1's final lesson (Problem Set) must be completed.
 * - For Lesson K (K > 1) within an accessible chapter, Lesson K-1 in the SAME chapter must be completed.
 * - Dev/Tester Mode bypasses all locks.
 */
export function checkLessonAccess(
  chapterNum: number,
  lessonNum: number,
  completedLevelIds: string[] = [],
  devModeUnlockedAll = false,
  isAuthenticated?: boolean
): LessonAccessResult {
  // Dev mode or tester mode unlocks everything
  if (devModeUnlockedAll) {
    return { isUnlocked: true };
  }

  // Chapter 1 Lesson 1 is always unlocked
  if (chapterNum <= 1 && lessonNum <= 1) {
    return { isUnlocked: true };
  }

  const chMeta = CHAPTERS.find((c) => c.num === chapterNum);
  const targetChapterTitle = chMeta?.title || `Chapter ${chapterNum}`;
  const currChapterLessons = (ALL_CURRICULUM_CHAPTERS as any)[chapterNum] || [];
  const targetLesson = currChapterLessons[lessonNum - 1];
  const targetLessonId = targetLesson?.id || `ch0${chapterNum}-l0${lessonNum}`;
  const targetLessonTitle = targetLesson?.title || `Lesson ${lessonNum}`;

  // Check authentication status for Chapter 5+
  let authed = isAuthenticated;
  if (authed === undefined && typeof window !== 'undefined') {
    try {
      const isAuthStorage = localStorage.getItem('bf_is_authenticated');
      const uid = localStorage.getItem('bf_current_user_id');
      // If explicitly marked authenticated, or using an authenticated profile
      authed = isAuthStorage === 'true' || (Boolean(uid) && uid !== 'guest' && !uid?.startsWith('guest_'));
    } catch {
      authed = false;
    }
  }

  // Combine passed completedLevelIds with strictly scoped synchronous local storage cache
  const activeUid = (typeof window !== 'undefined' ? localStorage.getItem('bf_current_user_id') : null) || 'guest';
  const effectiveCompleted = getSynchronousCompletedLevelIds(completedLevelIds, activeUid);

  // If target lesson is already completed, it is ALWAYS unlocked
  if (effectiveCompleted.includes(targetLessonId)) {
    return { isUnlocked: true };
  }

  // 1. Chapter-level gating check (for Chapter > 1)
  if (chapterNum > 1) {
    const prevChapterNum = chapterNum - 1;
    const prevChapterLessons = (ALL_CURRICULUM_CHAPTERS as any)[prevChapterNum] || [];
    const prevFinalLesson = prevChapterLessons.length > 0 ? prevChapterLessons[prevChapterLessons.length - 1] : null;

    if (prevFinalLesson && !effectiveCompleted.includes(prevFinalLesson.id)) {
      // Point at the first lesson, in course order, that the learner has not finished.
      // Every lesson before it is complete, so it is always open (or needs sign-in),
      // which avoids sending the learner to another locked page.
      const nextLesson =
        ALL_LESSONS_FLAT.find(
          (l: any) => l.chapterNumber < chapterNum && !effectiveCompleted.includes(l.id),
        ) || prevFinalLesson;
      const nextChapterNum: number = (nextLesson as any).chapterNumber ?? prevChapterNum;
      return {
        isUnlocked: false,
        prerequisite: {
          type: 'previous_chapter',
          targetChapterNum: chapterNum,
          targetChapterTitle,
          targetLessonNum: lessonNum,
          targetLessonId,
          targetLessonTitle,
          prereqChapterNum: nextChapterNum,
          prereqLessonId: nextLesson.id,
          prereqLessonTitle: nextLesson.title,
          prereqLessonNum: nextLesson.lessonNumber,
          message: `Chapter ${chapterNum} opens after you finish Chapter ${prevChapterNum}. Continue with Chapter ${nextChapterNum}, lesson ${nextLesson.lessonNumber}: ${nextLesson.title}.`,
        },
      };
    }
  }

  // Chapter 5+ requires an account once previous chapter prerequisites are satisfied
  if (chapterNum > 4 && !authed) {
    return {
      isUnlocked: false,
      prerequisite: {
        type: 'auth_required',
        targetChapterNum: chapterNum,
        targetChapterTitle,
        targetLessonNum: lessonNum,
        targetLessonId,
        targetLessonTitle,
        prereqChapterNum: 4,
        prereqLessonId: 'ch04-l08',
        prereqLessonTitle: 'Chapter 4 Capstone Problem Set',
        prereqLessonNum: 8,
        message: `You've conquered the foundational chapters! Sign in with Google or Email (Free) to unlock Chapter ${chapterNum} (${targetChapterTitle}) and save your progress to the cloud.`,
      },
    };
  }

  // 2. Intra-chapter lesson gating check (for Lesson > 1)
  // Within an accessible chapter, each lesson requires the immediately preceding lesson
  if (lessonNum > 1) {
    // Find the immediately preceding lesson in this chapter
    const prevLesson = currChapterLessons[lessonNum - 2];
    if (prevLesson && !effectiveCompleted.includes(prevLesson.id)) {
      // Find the first uncompleted lesson in this chapter so the learner is directed to where they left off
      const firstIncomplete = currChapterLessons.find((l: any) => !effectiveCompleted.includes(l.id)) || prevLesson;

      return {
        isUnlocked: false,
        prerequisite: {
          type: 'same_chapter',
          targetChapterNum: chapterNum,
          targetChapterTitle,
          targetLessonNum: lessonNum,
          targetLessonId,
          targetLessonTitle,
          prereqChapterNum: chapterNum,
          prereqLessonId: firstIncomplete.id,
          prereqLessonTitle: firstIncomplete.title,
          prereqLessonNum: firstIncomplete.lessonNumber,
          message: `Lesson ${lessonNum} (${targetLessonTitle}) is locked. Complete Lesson ${firstIncomplete.lessonNumber} (${firstIncomplete.title}) first.`,
        },
      };
    }
  }

  return { isUnlocked: true };
}

/**
 * Checks access by unique lesson string ID (e.g. "ch01-l08")
 */
export function checkLessonAccessById(
  lessonId: string,
  completedLevelIds: string[] = [],
  devModeUnlockedAll = false,
  isAuthenticated?: boolean
): LessonAccessResult {
  if (devModeUnlockedAll) return { isUnlocked: true };
  const currentUid = (typeof window !== 'undefined' ? localStorage.getItem('bf_current_user_id') : null) || 'guest';
  const synchronousCompleted = getSynchronousCompletedLevelIds(completedLevelIds, currentUid);
  if (synchronousCompleted.includes(lessonId)) return { isUnlocked: true };
  if (typeof window !== 'undefined') {
    try {
      if (localStorage.getItem(`beamforge_accepted_${currentUid}_${lessonId}`)) {
        return { isUnlocked: true };
      }
    } catch {}
  }
  const lesson = getLessonById(lessonId);
  if (!lesson) {
    return { isUnlocked: true };
  }
  return checkLessonAccess(lesson.chapterNumber, lesson.lessonNumber, synchronousCompleted, devModeUnlockedAll, isAuthenticated);
}

