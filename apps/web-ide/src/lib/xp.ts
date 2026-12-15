import { ALL_LESSONS_FLAT } from '../data/chapters';

/**
 * The single XP rule shared by the browser (on completion) and the API
 * (when it recomputes a user's total from passed submissions).
 *
 * - A lesson is worth its own `xpReward` from the chapter data (100 if unset).
 * - Capstone milestones M1–M5 are worth 50 each; the final milestone (M6,
 *   stored as either `ch12-m6` or `ch12-capstone`) is worth the capstone's
 *   own reward (750).
 * - A lesson whose reference solution was opened is worth 0. Opening one
 *   milestone's solution forfeits only that milestone.
 */

export const DEFAULT_LESSON_XP = 100;
export const CAPSTONE_MILESTONE_XP = 50;

const CAPSTONE_FINAL_ID = 'ch12-m6';

const XP_BY_ID: ReadonlyMap<string, number> = new Map(
  ALL_LESSONS_FLAT.map((l) => [l.id, typeof l.xpReward === 'number' ? l.xpReward : DEFAULT_LESSON_XP]),
);

/** Maps the aliases used across the app onto one ID per gradable item. */
export function canonicalLessonId(id: string): string {
  if (id === 'ch12-capstone') return CAPSTONE_FINAL_ID;
  const m = id.match(/^ch12-(?:m|l0?)([1-6])$/);
  if (m) return `ch12-m${m[1]}`;
  return id;
}

export function lessonXpReward(id: string): number {
  const cid = canonicalLessonId(id);
  if (cid === CAPSTONE_FINAL_ID) return XP_BY_ID.get('ch12-capstone') ?? 750;
  if (/^ch12-m[1-5]$/.test(cid)) return CAPSTONE_MILESTONE_XP;
  return XP_BY_ID.get(cid) ?? DEFAULT_LESSON_XP;
}

/** Total XP for a set of completed lessons, skipping those whose solution was opened. */
export function computeTotalXp(completedIds: readonly string[], solutionOpenedIds: readonly string[]): number {
  const opened = new Set(solutionOpenedIds.map(canonicalLessonId));
  const done = new Set(completedIds.map(canonicalLessonId));
  let total = 0;
  for (const id of Array.from(done)) {
    if (!opened.has(id)) total += lessonXpReward(id);
  }
  return total;
}
