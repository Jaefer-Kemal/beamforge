/**
 * Authoritative daily streak computation from passed submission timestamps.
 *
 * - A daily streak counts consecutive calendar days (in the learner's offset or UTC)
 *   with at least one passed submission.
 * - Active yesterday (but not yet today) keeps `currentStreak` pending until day end.
 * - Missing a full calendar day resets `currentStreak` to 0 until the next pass (1).
 * - `longestStreak` tracks the all-time maximum consecutive-day run and never resets.
 */

export interface StreakStats {
  currentStreak: number;
  longestStreak: number;
  lastActivityDate?: string;
}

const DAY_MS = 86_400_000;

export function clampTzOffsetMinutes(v: unknown, fallback = 0): number {
  const n = Math.trunc(Number(v));
  if (!Number.isFinite(n)) return fallback;
  return Math.min(840, Math.max(-720, n));
}

export function toLocalDayKey(input: Date | string, tzOffsetMinutes = 0): string | null {
  const dt = input instanceof Date ? input : new Date(input);
  const ms = dt.getTime();
  if (!Number.isFinite(ms)) return null;
  const offset = clampTzOffsetMinutes(tzOffsetMinutes, 0);
  return new Date(ms + offset * 60_000).toISOString().slice(0, 10);
}

export function shiftDayKey(dayKey: string, deltaDays: number): string {
  const ms = Date.parse(`${dayKey}T00:00:00.000Z`);
  return new Date(ms + deltaDays * DAY_MS).toISOString().slice(0, 10);
}

export function computeStreakFromTimestamps(
  timestamps: ReadonlyArray<Date | string>,
  tzOffsetMinutes = 0,
  now: Date = new Date(),
): StreakStats {
  const daySet = new Set<string>();
  for (const ts of timestamps) {
    const key = toLocalDayKey(ts, tzOffsetMinutes);
    if (key) daySet.add(key);
  }
  if (daySet.size === 0) {
    return { currentStreak: 0, longestStreak: 0, lastActivityDate: undefined };
  }

  const ascDays = Array.from(daySet).sort();
  let longestStreak = 1;
  let run = 1;
  for (let i = 1; i < ascDays.length; i++) {
    if (ascDays[i] === shiftDayKey(ascDays[i - 1], 1)) {
      run += 1;
      if (run > longestStreak) longestStreak = run;
    } else {
      run = 1;
    }
  }

  const lastActivityDate = ascDays[ascDays.length - 1];
  const todayKey = toLocalDayKey(now, tzOffsetMinutes)!;
  const yesterdayKey = shiftDayKey(todayKey, -1);

  if (lastActivityDate !== todayKey && lastActivityDate !== yesterdayKey) {
    return { currentStreak: 0, longestStreak, lastActivityDate };
  }

  let currentStreak = 1;
  let cursor = lastActivityDate;
  for (let i = ascDays.length - 2; i >= 0; i--) {
    const expectedPrev = shiftDayKey(cursor, -1);
    if (ascDays[i] === expectedPrev) {
      currentStreak += 1;
      cursor = ascDays[i];
    } else {
      break;
    }
  }

  return { currentStreak, longestStreak, lastActivityDate };
}
