import { ALL_CURRICULUM_CHAPTERS } from '../data/curriculumCatalog';
import { CH12_CAPSTONE_MILESTONES } from '../data/chapters/ch12';
import { CHAPTERS } from '../data/chapterMeta';
import { COURSE_WORLDS } from '../data/courseWorlds';
import { canonicalLessonId } from './xp';

/**
 * The one place that knows how big the course is.
 * Chapters 1-11 are lessons from the catalog; chapter 12 is the six capstone milestones.
 */

export interface CourseItem {
  id: string;
  chapter: number;
  /** 1-based position inside its chapter. */
  number: number;
  title: string;
  kind: 'lesson' | 'milestone';
}

const items: CourseItem[] = [];
for (let ch = 1; ch <= 11; ch++) {
  const lessons: any[] = (ALL_CURRICULUM_CHAPTERS as any)[ch] || [];
  lessons.forEach((l, i) => items.push({ id: l.id, chapter: ch, number: i + 1, title: l.title, kind: 'lesson' }));
}
CH12_CAPSTONE_MILESTONES.forEach((m) =>
  items.push({ id: `ch12-m${m.number}`, chapter: 12, number: m.number, title: m.title, kind: 'milestone' }),
);

export const COURSE_ITEMS: readonly CourseItem[] = items;
export const COURSE_TOTAL = items.length;
export const LESSON_COUNT = items.filter((i) => i.kind === 'lesson').length;
export const MILESTONE_COUNT = items.filter((i) => i.kind === 'milestone').length;

const byId = new Map(items.map((i) => [i.id, i]));

export function courseItem(id: string): CourseItem | undefined {
  return byId.get(canonicalLessonId(id)) || byId.get(id);
}

/** Completed IDs as a set of course item IDs (capstone aliases folded in). */
export function completedSet(completedIds: readonly string[]): Set<string> {
  const out = new Set<string>();
  for (const id of completedIds) {
    const c = canonicalLessonId(id);
    if (byId.has(c)) out.add(c);
  }
  return out;
}

export function completedTotal(completedIds: readonly string[]): number {
  return completedSet(completedIds).size;
}

export interface ChapterProgress {
  num: number;
  title: string;
  done: number;
  total: number;
  items: CourseItem[];
}

export function chapterProgress(completedIds: readonly string[]): ChapterProgress[] {
  const done = completedSet(completedIds);
  return CHAPTERS.map((c) => {
    const list = items.filter((i) => i.chapter === c.num);
    return { num: c.num, title: c.title, done: list.filter((i) => done.has(i.id)).length, total: list.length, items: list };
  });
}

export interface WorldProgress {
  worldNumber: number;
  title: string;
  done: number;
  total: number;
}

export function worldProgress(completedIds: readonly string[]): WorldProgress[] {
  const chapters = chapterProgress(completedIds);
  return COURSE_WORLDS.map((w) => {
    const mine = chapters.filter((c) => w.chapterNumbers.includes(c.num));
    return {
      worldNumber: w.worldNumber,
      title: w.title,
      done: mine.reduce((a, c) => a + c.done, 0),
      total: mine.reduce((a, c) => a + c.total, 0),
    };
  });
}

/** First item, in course order, that is not complete; null when everything is done. */
export function nextUnfinished(completedIds: readonly string[]): CourseItem | null {
  const done = completedSet(completedIds);
  return items.find((i) => !done.has(i.id)) || null;
}

export function itemLabel(i: CourseItem): string {
  return i.kind === 'milestone' ? `Capstone, milestone ${i.number}` : `Chapter ${i.chapter}, lesson ${i.number}`;
}
