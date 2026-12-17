import { createHash } from 'crypto';
import { NextRequest, NextResponse } from 'next/server';
import { getNeonDb } from '../../../lib/db';
import { resolveIdentity, Identity } from '../../../lib/auth/identity';
import { DEFAULT_USERS, UserProfile, xpToRole } from '../../../types/user';
import { computeTotalXp } from '../../../lib/xp';
import { computeStreakFromTimestamps, clampTzOffsetMinutes } from '../../../lib/streak';
import { mayRecordPass } from '../../../lib/verdict';

/* ------------------------------------------------------------------------- *
 * Security model (see docs/SECURITY_AUDIT_2026-12.md, F1–F3):
 *  - The acting user ID comes from the Neon Auth session (resolveIdentity),
 *    never from the request. Client-supplied IDs are ignored.
 *  - Anonymous (guest) requests get an offline-shaped response, so the client
 *    keeps progress in localStorage until the learner signs in.
 *  - XP is always computed on the server from passed submissions.
 *  - Every ID and payload is validated and size-capped.
 *  - A submission counts as passed only with a verdict token signed by the
 *    orchestrator for this exercise and these exact files (lib/verdict.ts).
 * ------------------------------------------------------------------------- */

const LESSON_ID_RE = /^ch(0[1-9]|1[0-2])-(l\d{2}|m\d|capstone)$/;
const FILE_PATH_RE = /^(src\/|include\/)?[A-Za-z][A-Za-z0-9_]{0,63}\.(erl|hrl)$/;
const SUBMISSION_ID_RE = /^sub_[A-Za-z0-9_]{1,64}$/;
const AVATAR_ID_RE = /^[A-Za-z0-9_-]{1,64}$/;
const EMAIL_RE = /^[^\s@]{1,64}@[^\s@]{1,190}\.[^\s@]{2,}$/;
const MAX_FILES = 20;
const MAX_FILE_BYTES = 64 * 1024;
const MAX_TOTAL_BYTES = 256 * 1024;
const MAX_MIGRATION_ENTRIES = 120;
const VALID_STATUSES = new Set(['passed', 'failed', 'error']);

/* ----------------------------- helpers ---------------------------------- */

const isLessonId = (v: unknown): v is string => typeof v === 'string' && LESSON_ID_RE.test(v);

function sanitizeFiles(input: unknown): Record<string, string> | null {
  if (!input || typeof input !== 'object' || Array.isArray(input)) return null;
  const out: Record<string, string> = {};
  let total = 0;
  const entries = Object.entries(input as Record<string, unknown>);
  if (entries.length === 0 || entries.length > MAX_FILES) return null;
  for (const [path, content] of entries) {
    if (!FILE_PATH_RE.test(path) || typeof content !== 'string') return null;
    const size = Buffer.byteLength(content, 'utf8');
    if (size > MAX_FILE_BYTES) return null;
    total += size;
    if (total > MAX_TOTAL_BYTES) return null;
    out[path] = content;
  }
  return out;
}

function parseIdArray(v: unknown): string[] {
  let arr = v;
  if (typeof arr === 'string') {
    try { arr = JSON.parse(arr); } catch { return []; }
  }
  return Array.isArray(arr) ? arr.filter(isLessonId) : [];
}

function clampInt(v: unknown, min: number, max: number, fallback: number): number {
  const n = Math.trunc(Number(v));
  return Number.isFinite(n) ? Math.min(max, Math.max(min, n)) : fallback;
}

function cleanText(v: unknown, max: number): string | null {
  if (typeof v !== 'string') return null;
  const t = v.replace(/[\u0000-\u001f\u007f]/g, '').trim();
  return t.length > 0 ? t.slice(0, max) : null;
}

function cleanHttpsUrl(v: unknown): string | null {
  if (typeof v !== 'string' || v.length > 512) return null;
  try {
    const u = new URL(v);
    return u.protocol === 'https:' ? u.toString() : null;
  } catch {
    return null;
  }
}

function computeXp(completed: string[], unlockedSolutions: string[]): number {
  return computeTotalXp(completed, unlockedSolutions);
}

function opaqueId(id: string): string {
  const salt = process.env.NEON_AUTH_COOKIE_SECRET || 'beamforge-leaderboard';
  return 'lb_' + createHash('sha256').update(salt + ':' + id).digest('hex').slice(0, 16);
}

const actingUserId = (id: Identity): string | null => (id.kind === 'anonymous' ? null : id.userId);
const isDemoPreset = (userId: string, passedCount: number) =>
  (userId === 'user_beta' || userId === 'user_master') && passedCount === 0;

const unauthenticated = (extra: Record<string, unknown> = {}) =>
  NextResponse.json({ source: 'unauthenticated', dbConnected: false, ...extra });

const internalError = (status: 'offline' | 'error' = 'error') =>
  NextResponse.json({ status, source: 'error_fallback', dbConnected: false, error: 'internal_error' });

/* --------------------------- schema bootstrap ---------------------------- */
// These statements belong in scripts/neon_schema.sql migrations. Until they
// move there, they run once per server instance instead of on every request.

let tablesReady: Promise<void> | null = null;

function ensureTables(sql: any): Promise<void> {
  if (!tablesReady) {
    tablesReady = createTables(sql).catch((err) => {
      tablesReady = null;
      throw err;
    });
  }
  return tablesReady;
}

async function createTables(sql: any) {
  await sql`
    CREATE TABLE IF NOT EXISTS beamforge_users (
      id VARCHAR(64) PRIMARY KEY,
      name VARCHAR(128) NOT NULL,
      role VARCHAR(128) NOT NULL,
      level INT DEFAULT 1,
      total_xp INT DEFAULT 0,
      completed_level_ids JSONB DEFAULT '[]'::jsonb,
      unlocked_solution_lesson_ids JSONB DEFAULT '[]'::jsonb,
      last_active_exercise VARCHAR(128) DEFAULT 'ch01-l01',
      streak_days INT DEFAULT 1,
      last_activity_date VARCHAR(32),
      updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
    );
  `;
  await sql`ALTER TABLE beamforge_users ADD COLUMN IF NOT EXISTS email VARCHAR(256);`;
  await sql`ALTER TABLE beamforge_users ADD COLUMN IF NOT EXISTS avatar_url TEXT;`;
  await sql`ALTER TABLE beamforge_users ADD COLUMN IF NOT EXISTS custom_avatar_id VARCHAR(64);`;
  await sql`ALTER TABLE beamforge_users ADD COLUMN IF NOT EXISTS bio TEXT DEFAULT 'Exploring Erlang & OTP on the interactive BEAM platform.';`;
  await sql`ALTER TABLE beamforge_users ADD COLUMN IF NOT EXISTS longest_streak INT DEFAULT 0;`;
  await sql`ALTER TABLE beamforge_users ADD COLUMN IF NOT EXISTS tz_offset_min INT DEFAULT 0;`;
  await sql`
    CREATE TABLE IF NOT EXISTS beamforge_submissions (
      id VARCHAR(64) PRIMARY KEY,
      user_id VARCHAR(64) NOT NULL,
      exercise_id VARCHAR(128) NOT NULL,
      status VARCHAR(32) NOT NULL,
      score INT DEFAULT 0,
      files JSONB NOT NULL,
      stages_summary JSONB DEFAULT '[]'::jsonb,
      duration_ms INT DEFAULT 0,
      created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
    );
  `;
  await sql`
    CREATE TABLE IF NOT EXISTS beamforge_drafts (
      user_id VARCHAR(64) NOT NULL,
      exercise_id VARCHAR(128) NOT NULL,
      files JSONB NOT NULL,
      updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
      PRIMARY KEY (user_id, exercise_id)
    );
  `;
  await sql`CREATE INDEX IF NOT EXISTS idx_submissions_user_exercise ON beamforge_submissions(user_id, exercise_id, created_at DESC);`;
  await sql`CREATE INDEX IF NOT EXISTS idx_submissions_user_status_ex ON beamforge_submissions(user_id, status, exercise_id, created_at DESC);`;
}

async function passedLessonIds(sql: any, userId: string): Promise<string[]> {
  const rows = await sql`
    SELECT DISTINCT exercise_id FROM beamforge_submissions
    WHERE user_id = ${userId} AND status = 'passed'
  `;
  return (rows || []).map((r: any) => r.exercise_id).filter(isLessonId);
}

/** Recompute and persist completed IDs, XP, level, role, and daily/longest streaks from passed submissions. */
async function reconcileUser(sql: any, userId: string, tzOffsetOverride?: number) {
  const passed = await passedLessonIds(sql, userId);
  const rows = await sql`
    SELECT unlocked_solution_lesson_ids, total_xp, streak_days, longest_streak, tz_offset_min
    FROM beamforge_users WHERE id = ${userId} LIMIT 1
  `;
  const unlocked = parseIdArray(rows?.[0]?.unlocked_solution_lesson_ids);
  const demo = isDemoPreset(userId, passed.length);
  const xp = demo ? Number(rows?.[0]?.total_xp || 0) : computeXp(passed, unlocked);
  const { level, role } = xpToRole(xp);

  const tzOffset =
    tzOffsetOverride !== undefined
      ? clampTzOffsetMinutes(tzOffsetOverride, 0)
      : clampTzOffsetMinutes(rows?.[0]?.tz_offset_min, 0);

  let streakDays = Number(rows?.[0]?.streak_days || 0);
  let longestStreak = Number(rows?.[0]?.longest_streak || 0);
  let lastActivityDate: string | undefined;

  if (!demo) {
    const tsRows = await sql`
      SELECT created_at FROM beamforge_submissions
      WHERE user_id = ${userId} AND status = 'passed'
      ORDER BY created_at DESC
    `;
    const stats = computeStreakFromTimestamps(
      (tsRows || []).map((r: any) => r.created_at),
      tzOffset,
    );
    streakDays = stats.currentStreak;
    longestStreak = stats.longestStreak;
    lastActivityDate = stats.lastActivityDate;
  }

  if (!demo && rows?.length) {
    await sql`
      UPDATE beamforge_users
      SET completed_level_ids = ${JSON.stringify(passed)}, total_xp = ${xp}, level = ${level}, role = ${role},
          streak_days = ${streakDays}, longest_streak = ${longestStreak},
          last_activity_date = ${lastActivityDate ?? null}, tz_offset_min = ${tzOffset}, updated_at = NOW()
      WHERE id = ${userId}
    `;
  }
  return { passed, unlocked, xp, level, role, streakDays, longestStreak, lastActivityDate };
}

/* --------------------------------- GET ----------------------------------- */

export async function GET(req: NextRequest) {
  const { searchParams } = new URL(req.url);
  const mode = searchParams.get('mode');
  const identity = await resolveIdentity(searchParams.get('userId'));
  const userId = actingUserId(identity);
  const sql = getNeonDb();

  if (mode === 'leaderboard') {
    if (!sql) {
      const fallbackList = Object.values(DEFAULT_USERS)
        .map((u) => ({
          id: u.id,
          name: u.name,
          role: u.role,
          level: u.level,
          totalXp: u.totalXp,
          streakDays: u.streakDays || 1,
          completedCount: u.completedLevelIds.length,
        }))
        .sort((a, b) => b.totalXp - a.totalXp);
      return NextResponse.json({ source: 'local_preset', leaderboard: fallbackList, dbConnected: false });
    }
    try {
      await ensureTables(sql);
      const rows = await sql`
        SELECT id, name, total_xp, streak_days, jsonb_array_length(completed_level_ids) AS completed_count
        FROM beamforge_users
        WHERE id <> 'guest'
        ORDER BY total_xp DESC, streak_days DESC
        LIMIT 20
      `;
      return NextResponse.json({
        source: 'neon_leaderboard',
        leaderboard: rows.map((r: any) => {
          const xp = Number(r.total_xp || 0);
          const derived = xpToRole(xp);
          return {
            // Only the viewer's own row keeps its real ID (used for the "you" highlight).
            id: r.id === userId ? r.id : opaqueId(String(r.id)),
            name: r.name,
            role: derived.role,
            level: derived.level,
            totalXp: xp,
            streakDays: Number(r.streak_days || 1),
            completedCount: Number(r.completed_count || 0),
          };
        }),
        dbConnected: true,
      });
    } catch (err) {
      console.error('[Neon DB] Leaderboard query error:', err);
      return NextResponse.json({ source: 'error_fallback', leaderboard: [], dbConnected: false });
    }
  }

  if (mode === 'submissions') {
    if (!sql) return NextResponse.json({ source: 'offline', submissions: [], dbConnected: false });
    if (!userId) return unauthenticated({ submissions: [] });
    const exerciseId = searchParams.get('exerciseId');
    if (exerciseId && !isLessonId(exerciseId)) {
      return NextResponse.json({ error: 'invalid_exercise_id' }, { status: 400 });
    }
    try {
      await ensureTables(sql);
      const rows = exerciseId
        ? await sql`
            SELECT id, user_id AS "userId", exercise_id AS "exerciseId", status, score, files, stages_summary AS "stagesSummary", duration_ms AS "durationMs", created_at AS "createdAt"
            FROM beamforge_submissions
            WHERE user_id = ${userId} AND exercise_id = ${exerciseId}
            ORDER BY created_at DESC
            LIMIT 50
          `
        // Account-wide listing: summaries only (no source files), newest first.
        : await sql`
            SELECT id, user_id AS "userId", exercise_id AS "exerciseId", status, score, duration_ms AS "durationMs", created_at AS "createdAt"
            FROM beamforge_submissions
            WHERE user_id = ${userId}
            ORDER BY created_at DESC
            LIMIT 30
          `;
      return NextResponse.json({ source: 'neon_submissions', submissions: rows || [], dbConnected: true });
    } catch (err) {
      console.error('[Neon DB] Submissions query error:', err);
      return NextResponse.json({ source: 'error_fallback', submissions: [], dbConnected: false, error: 'internal_error' });
    }
  }

  // Profile mode
  if (!sql) {
    const preset = identity.kind === 'demo' ? DEFAULT_USERS[identity.userId] : undefined;
    return NextResponse.json({ source: 'local_preset', ...(preset ? { user: preset } : {}), dbConnected: false });
  }
  if (!userId) return unauthenticated();

  const preset: UserProfile | undefined = DEFAULT_USERS[userId];

  try {
    await ensureTables(sql);

    const passedSubmissions = await sql`
      SELECT DISTINCT ON (exercise_id) exercise_id, files
      FROM beamforge_submissions
      WHERE user_id = ${userId} AND status = 'passed'
      ORDER BY exercise_id, created_at DESC
    `;
    const dbPassedIds: string[] = [];
    const acceptedFiles: Record<string, Record<string, string>> = {};
    for (const s of passedSubmissions || []) {
      if (!isLessonId(s.exercise_id)) continue;
      dbPassedIds.push(s.exercise_id);
      if (s.files && typeof s.files === 'object') acceptedFiles[s.exercise_id] = s.files;
    }

    const draftRows = await sql`SELECT exercise_id, files FROM beamforge_drafts WHERE user_id = ${userId}`;
    const cloudDrafts: Record<string, Record<string, string>> = {};
    for (const d of draftRows || []) {
      if (d.files && typeof d.files === 'object') cloudDrafts[d.exercise_id] = d.files;
    }

    const rows = await sql`
      SELECT id, name, email, avatar_url, custom_avatar_id, bio, total_xp, completed_level_ids, unlocked_solution_lesson_ids, last_active_exercise, streak_days, longest_streak, last_activity_date, tz_offset_min
      FROM beamforge_users
      WHERE id = ${userId}
      LIMIT 1
    `;

    const tzParam = searchParams.get('tzOffset');
    const tzOverride = tzParam !== null ? clampTzOffsetMinutes(tzParam, 0) : undefined;
    const demo = isDemoPreset(userId, dbPassedIds.length);
    const authoritativeCompleted = demo && preset ? preset.completedLevelIds : dbPassedIds;

    if (rows && rows.length > 0) {
      const r = rows[0];
      const storedCompleted = parseIdArray(r.completed_level_ids);
      const unlockedSolutionLessonIds = parseIdArray(r.unlocked_solution_lesson_ids);
      const canonicalXp = demo ? Number(r.total_xp || 0) : computeXp(authoritativeCompleted, unlockedSolutionLessonIds);
      const derived = xpToRole(canonicalXp);
      const tzOffset = tzOverride !== undefined ? tzOverride : clampTzOffsetMinutes(r.tz_offset_min, 0);

      let streakDays = Number(r.streak_days ?? 0);
      let longestStreak = Number(r.longest_streak ?? 0);
      let lastActivityDate: string | undefined = r.last_activity_date || undefined;

      if (!demo) {
        const tsRows = await sql`
          SELECT created_at FROM beamforge_submissions
          WHERE user_id = ${userId} AND status = 'passed'
          ORDER BY created_at DESC
        `;
        const stats = computeStreakFromTimestamps(
          (tsRows || []).map((t: any) => t.created_at),
          tzOffset,
        );
        streakDays = stats.currentStreak;
        longestStreak = stats.longestStreak;
        lastActivityDate = stats.lastActivityDate;
      }

      const drift =
        JSON.stringify([...storedCompleted].sort()) !== JSON.stringify([...authoritativeCompleted].sort()) ||
        Number(r.total_xp) !== canonicalXp ||
        Number(r.streak_days ?? -1) !== streakDays ||
        Number(r.longest_streak ?? -1) !== longestStreak ||
        (r.last_activity_date || undefined) !== lastActivityDate ||
        Number(r.tz_offset_min ?? 0) !== tzOffset;
      if (drift && !demo) {
        await sql`
          UPDATE beamforge_users
          SET completed_level_ids = ${JSON.stringify(authoritativeCompleted)}, total_xp = ${canonicalXp},
              level = ${derived.level}, role = ${derived.role},
              streak_days = ${streakDays}, longest_streak = ${longestStreak},
              last_activity_date = ${lastActivityDate ?? null}, tz_offset_min = ${tzOffset}, updated_at = NOW()
          WHERE id = ${userId}
        `;
      }

      const rawDbName = r.name;
      const cleanName =
        rawDbName && rawDbName !== 'BEAM Engineer' && rawDbName !== 'Alpha Tester' && rawDbName !== 'Guest Learner'
          ? rawDbName
          : 'BEAM Explorer';

      const user: UserProfile = {
        id: r.id,
        name: cleanName,
        email: r.email || undefined,
        avatarUrl: r.avatar_url || undefined,
        customAvatarId: r.custom_avatar_id || undefined,
        role: derived.role,
        level: derived.level,
        avatarColor: preset?.avatarColor || '#3B82F6',
        bio: r.bio || preset?.bio || 'Exploring Erlang & OTP on the interactive BEAM platform.',
        totalXp: canonicalXp,
        completedLevelIds: authoritativeCompleted,
        unlockedSolutionLessonIds,
        lastActiveExercise: r.last_active_exercise || 'ch01-l01',
        streakDays,
        longestStreak,
        lastActivityDate,
      };
      return NextResponse.json({
        source: 'neon',
        user,
        completedLevelIds: authoritativeCompleted,
        acceptedFiles,
        drafts: cloudDrafts,
        dbConnected: true,
      });
    }

    // First visit for this account: create the row from server-known data only.
    const initialXp = demo && preset ? preset.totalXp : computeXp(authoritativeCompleted, []);
    const initialDerived = xpToRole(initialXp);
    const initialName =
      (identity.kind === 'session' && cleanText(identity.name, 64)) || preset?.name || 'BEAM Explorer';
    const initialEmail = identity.kind === 'session' ? identity.email ?? null : null;
    await sql`
      INSERT INTO beamforge_users (
        id, name, email, role, level, total_xp, completed_level_ids, unlocked_solution_lesson_ids, last_active_exercise, streak_days
      ) VALUES (
        ${userId}, ${initialName}, ${initialEmail}, ${initialDerived.role}, ${initialDerived.level}, ${initialXp},
        ${JSON.stringify(authoritativeCompleted)}, ${JSON.stringify(preset?.unlockedSolutionLessonIds || [])},
        ${preset?.lastActiveExercise || 'ch01-l01'}, ${preset?.streakDays || 1}
      )
      ON CONFLICT (id) DO NOTHING
    `;

    const seededUser: UserProfile = {
      ...(preset || {
        id: userId,
        name: initialName,
        avatarColor: '#3B82F6',
        bio: 'Exploring Erlang & OTP on the interactive BEAM platform.',
        unlockedSolutionLessonIds: [],
        lastActiveExercise: 'ch01-l01',
        streakDays: 1,
      }),
      id: userId,
      name: initialName,
      email: initialEmail || undefined,
      role: initialDerived.role,
      level: initialDerived.level,
      totalXp: initialXp,
      completedLevelIds: authoritativeCompleted,
    } as UserProfile;

    return NextResponse.json({
      source: 'neon_seeded',
      user: seededUser,
      completedLevelIds: authoritativeCompleted,
      acceptedFiles,
      drafts: cloudDrafts,
      dbConnected: true,
    });
  } catch (error) {
    console.error('[Neon DB] GET user error:', error);
    return NextResponse.json({ source: 'fallback_error', dbConnected: false, error: 'internal_error' });
  }
}

/* --------------------------------- POST ---------------------------------- */

export async function POST(req: NextRequest) {
  let body: any;
  try {
    body = await req.json();
  } catch {
    return NextResponse.json({ error: 'invalid_json' }, { status: 400 });
  }
  if (!body || typeof body !== 'object') {
    return NextResponse.json({ error: 'invalid_body' }, { status: 400 });
  }

  const sql = getNeonDb();
  const requestedId =
    body.userId ?? body.targetUserId ?? body.submission?.userId ?? body.user?.id ?? null;
  const identity = await resolveIdentity(typeof requestedId === 'string' ? requestedId : null);
  const userId = actingUserId(identity);

  try {
    /* ---- record_submission ---- */
    if (body.action === 'record_submission') {
      const sub = body.submission;
      if (!sub || !isLessonId(sub.exerciseId)) {
        return NextResponse.json({ error: 'invalid_submission' }, { status: 400 });
      }
      if (!sql) return NextResponse.json({ status: 'ok', source: 'offline', dbConnected: false });
      if (!userId) return unauthenticated({ status: 'ok' });

      const files = sanitizeFiles(sub.files);
      if (!files) return NextResponse.json({ error: 'invalid_files' }, { status: 400 });

      await ensureTables(sql);
      let status = VALID_STATUSES.has(sub.status) ? sub.status : 'failed';
      let unverified = false;
      if (status === 'passed') {
        const check = mayRecordPass(sub.verdictToken, sub.exerciseId, files);
        if (!check.ok) {
          status = 'failed';
          unverified = true;
          console.warn(`[Progress] Pass not recorded for ${sub.exerciseId}: ${check.reason}`);
        }
      }
      const subId =
        typeof sub.id === 'string' && SUBMISSION_ID_RE.test(sub.id)
          ? sub.id
          : `sub_${Date.now()}_${Math.random().toString(36).substring(2, 9)}`;
      const stages = Array.isArray(sub.stagesSummary) ? sub.stagesSummary.slice(0, 20) : [];

      await sql`
        INSERT INTO beamforge_submissions (id, user_id, exercise_id, status, score, files, stages_summary, duration_ms, created_at)
        VALUES (
          ${subId}, ${userId}, ${sub.exerciseId}, ${status}, ${clampInt(sub.score, 0, 100, 0)},
          ${JSON.stringify(files)}, ${JSON.stringify(stages)}, ${clampInt(sub.durationMs, 0, 600000, 0)}, NOW()
        )
        ON CONFLICT (id) DO NOTHING
      `;

      if (status !== 'passed') {
        return NextResponse.json({
          status: 'ok', submissionId: subId, isPassed: false, completedLevelIds: [], totalXp: 0, user: null, dbConnected: true,
          ...(unverified ? { reason: 'unverified' } : {}),
        });
      }

      await sql`UPDATE beamforge_users SET last_active_exercise = ${sub.exerciseId}, updated_at = NOW() WHERE id = ${userId}`;
      const tzOverride = body.tzOffsetMinutes !== undefined ? clampTzOffsetMinutes(body.tzOffsetMinutes, 0) : undefined;
      const { passed, unlocked, xp, level, role, streakDays, longestStreak, lastActivityDate } = await reconcileUser(sql, userId, tzOverride);
      const userRows = await sql`SELECT id, name FROM beamforge_users WHERE id = ${userId} LIMIT 1`;
      const u = userRows?.[0];
      const updatedUser: UserProfile | null = u
        ? {
            id: u.id,
            name: u.name,
            role,
            level,
            avatarColor: '#3B82F6',
            bio: '',
            totalXp: xp,
            completedLevelIds: passed,
            unlockedSolutionLessonIds: unlocked,
            lastActiveExercise: sub.exerciseId,
            streakDays,
            longestStreak,
            lastActivityDate,
          }
        : null;

      return NextResponse.json({
        status: 'ok',
        submissionId: subId,
        isPassed: true,
        completedLevelIds: passed,
        totalXp: xp,
        user: updatedUser,
        dbConnected: true,
      });
    }

    /* ---- migrate_guest: browser-held guest progress -> the signed-in account ---- */
    if (body.action === 'migrate_guest') {
      if (!sql) return NextResponse.json({ status: 'ok', source: 'offline', migrated: true });
      if (identity.kind !== 'session') {
        return NextResponse.json({ error: 'sign_in_required' }, { status: 401 });
      }
      await ensureTables(sql);
      const guestData = body.guestData && typeof body.guestData === 'object' ? body.guestData : {};
      const acceptedEntries = Object.entries(guestData.acceptedFiles || {}).slice(0, MAX_MIGRATION_ENTRIES);
      const draftEntries = Object.entries(guestData.drafts || {}).slice(0, MAX_MIGRATION_ENTRIES);

      // Ensure the user row exists before reconciling.
      const name = cleanText(identity.name, 64) || cleanText(body.name, 64) || 'BEAM Explorer';
      await sql`
        INSERT INTO beamforge_users (id, name, email, avatar_url, role, level, total_xp, completed_level_ids, unlocked_solution_lesson_ids, last_active_exercise, streak_days)
        VALUES (${identity.userId}, ${name}, ${identity.email ?? null}, ${cleanHttpsUrl(identity.image)}, 'BEAM Newcomer', 1, 0, '[]'::jsonb, '[]'::jsonb, 'ch01-l01', 1)
        ON CONFLICT (id) DO UPDATE SET
          name = CASE WHEN beamforge_users.name IN ('BEAM Engineer', 'Guest Learner') THEN EXCLUDED.name ELSE beamforge_users.name END,
          email = COALESCE(EXCLUDED.email, beamforge_users.email),
          avatar_url = COALESCE(beamforge_users.avatar_url, EXCLUDED.avatar_url),
          updated_at = NOW()
      `;

      for (const [exId, rawFiles] of acceptedEntries) {
        const files = sanitizeFiles(rawFiles);
        if (!isLessonId(exId) || !files) continue;
        await sql`
          INSERT INTO beamforge_submissions (id, user_id, exercise_id, status, score, files, stages_summary, duration_ms, created_at)
          VALUES (
            ${`sub_mig_${createHash('sha256').update(identity.userId + ':' + exId).digest('hex').slice(0, 24)}`},
            ${identity.userId}, ${exId}, 'passed', 100, ${JSON.stringify(files)},
            '[{"title":"Guest Auto-Migration","status":"passed","durationMs":0}]'::jsonb, 0, NOW()
          )
          ON CONFLICT (id) DO NOTHING
        `;
      }

      for (const [exId, rawFiles] of draftEntries) {
        const files = sanitizeFiles(Array.isArray(rawFiles) ? Object.fromEntries((rawFiles as any[]).map((f) => [f?.path, f?.content])) : rawFiles);
        if (!isLessonId(exId) || !files) continue;
        await sql`
          INSERT INTO beamforge_drafts (user_id, exercise_id, files, updated_at)
          VALUES (${identity.userId}, ${exId}, ${JSON.stringify(files)}, NOW())
          ON CONFLICT (user_id, exercise_id) DO NOTHING
        `;
      }

      const guestStreak = clampInt(guestData.streakDays, 1, 3650, 1);
      await sql`UPDATE beamforge_users SET streak_days = GREATEST(streak_days, ${guestStreak}) WHERE id = ${identity.userId}`;
      const { passed, xp } = await reconcileUser(sql, identity.userId);
      return NextResponse.json({ status: 'ok', migrated: true, completedLevelIds: passed, totalXp: xp });
    }

    /* ---- update_profile ---- */
    if (body.action === 'update_profile') {
      if (!sql) return NextResponse.json({ status: 'ok', source: 'offline', dbConnected: false });
      if (!userId) return NextResponse.json({ error: 'sign_in_required' }, { status: 401 });
      await ensureTables(sql);

      const name = cleanText(body.name, 64);
      const bio = cleanText(body.bio, 280);
      const email = typeof body.email === 'string' && EMAIL_RE.test(body.email.trim()) ? body.email.trim() : null;
      const avatarUrl = cleanHttpsUrl(body.avatarUrl);
      const avatarIdProvided = body.customAvatarId !== undefined;
      const avatarId =
        typeof body.customAvatarId === 'string' && AVATAR_ID_RE.test(body.customAvatarId) ? body.customAvatarId : null;

      await sql`
        UPDATE beamforge_users
        SET
          name = CASE
            WHEN ${name}::text IS NOT NULL AND ${name}::text <> 'BEAM Engineer' THEN ${name}::text
            WHEN name = 'BEAM Engineer' THEN 'BEAM Explorer'
            ELSE name
          END,
          email = COALESCE(${email}::text, email),
          bio = COALESCE(${bio}::text, bio),
          custom_avatar_id = CASE WHEN ${avatarIdProvided} THEN ${avatarId}::text ELSE custom_avatar_id END,
          avatar_url = COALESCE(${avatarUrl}::text, avatar_url),
          updated_at = NOW()
        WHERE id = ${userId}
      `;
      return NextResponse.json({ status: 'ok', updated: true });
    }

    /* ---- reset_user_progress ---- */
    if (body.action === 'reset_user_progress') {
      if (!sql) return NextResponse.json({ status: 'ok', source: 'offline', dbConnected: false });
      if (!userId) return NextResponse.json({ error: 'sign_in_required' }, { status: 401 });
      await ensureTables(sql);
      await sql`DELETE FROM beamforge_submissions WHERE user_id = ${userId}`;
      await sql`DELETE FROM beamforge_drafts WHERE user_id = ${userId}`;
      await sql`
        UPDATE beamforge_users
        SET completed_level_ids = '[]'::jsonb, total_xp = 0, level = 1, role = 'BEAM Newcomer', streak_days = 1,
            unlocked_solution_lesson_ids = '[]'::jsonb, last_active_exercise = 'ch01-l01', updated_at = NOW()
        WHERE id = ${userId}
      `;
      return NextResponse.json({ status: 'ok', reset: true });
    }

    /* ---- save_draft ---- */
    if (body.action === 'save_draft') {
      if (!sql) return NextResponse.json({ status: 'ok', source: 'offline', dbConnected: false });
      if (!isLessonId(body.exerciseId)) return NextResponse.json({ error: 'invalid_exercise_id' }, { status: 400 });
      const files = sanitizeFiles(body.files);
      if (!files) return NextResponse.json({ error: 'invalid_files' }, { status: 400 });
      if (!userId) return unauthenticated({ status: 'ok' });
      await ensureTables(sql);
      await sql`
        INSERT INTO beamforge_drafts (user_id, exercise_id, files, updated_at)
        VALUES (${userId}, ${body.exerciseId}, ${JSON.stringify(files)}, NOW())
        ON CONFLICT (user_id, exercise_id) DO UPDATE SET files = EXCLUDED.files, updated_at = NOW()
      `;
      return NextResponse.json({ status: 'ok', saved: true, dbConnected: true });
    }

    /* ---- reset_submissions / reset_drafts ---- */
    if (body.action === 'reset_submissions' || body.action === 'reset_drafts') {
      if (!sql) return NextResponse.json({ status: 'ok', source: 'offline', dbConnected: false });
      if (!userId) return NextResponse.json({ error: 'sign_in_required' }, { status: 401 });
      await ensureTables(sql);
      if (body.action === 'reset_submissions') {
        await sql`DELETE FROM beamforge_submissions WHERE user_id = ${userId}`;
      }
      await sql`DELETE FROM beamforge_drafts WHERE user_id = ${userId}`;
      return NextResponse.json({ status: 'ok', dbConnected: true });
    }

    /* ---- default: profile sync ---- */
    const user: Partial<UserProfile> | undefined = body.user;
    if (!user || typeof user !== 'object') {
      return NextResponse.json({ error: 'missing_user_payload' }, { status: 400 });
    }
    if (!sql) return NextResponse.json({ status: 'ok', source: 'offline', dbConnected: false });
    if (!userId) return unauthenticated({ status: 'ok' });

    await ensureTables(sql);

    // Unlocked solutions only ever grow: a client cannot drop entries to regain XP.
    const existing = await sql`SELECT unlocked_solution_lesson_ids FROM beamforge_users WHERE id = ${userId} LIMIT 1`;
    const unlocked = Array.from(
      new Set([...parseIdArray(existing?.[0]?.unlocked_solution_lesson_ids), ...parseIdArray(user.unlockedSolutionLessonIds)]),
    );
    const lastActive = isLessonId(user.lastActiveExercise) ? user.lastActiveExercise : 'ch01-l01';
    const tzOverride = body.tzOffsetMinutes !== undefined ? clampTzOffsetMinutes(body.tzOffsetMinutes, 0) : undefined;
    const name = cleanText(user.name, 64) || 'BEAM Explorer';

    await sql`
      INSERT INTO beamforge_users (id, name, role, level, total_xp, completed_level_ids, unlocked_solution_lesson_ids, last_active_exercise, streak_days, longest_streak, tz_offset_min, updated_at)
      VALUES (${userId}, ${name}, 'BEAM Newcomer', 1, 0, '[]'::jsonb, ${JSON.stringify(unlocked)}, ${lastActive}, 0, 0, ${tzOverride ?? 0}, NOW())
      ON CONFLICT (id) DO UPDATE SET
        unlocked_solution_lesson_ids = EXCLUDED.unlocked_solution_lesson_ids,
        last_active_exercise = EXCLUDED.last_active_exercise,
        tz_offset_min = COALESCE(${tzOverride ?? null}::int, beamforge_users.tz_offset_min),
        updated_at = NOW()
    `;

    const { passed, xp, streakDays, longestStreak, lastActivityDate } = await reconcileUser(sql, userId, tzOverride);
    const demoCompleted = isDemoPreset(userId, passed.length) ? DEFAULT_USERS[userId]?.completedLevelIds || [] : null;

    return NextResponse.json({
      status: 'ok',
      source: 'neon',
      completedLevelIds: demoCompleted ?? passed,
      totalXp: demoCompleted ? DEFAULT_USERS[userId]?.totalXp || 0 : xp,
      streakDays: demoCompleted ? DEFAULT_USERS[userId]?.streakDays || 0 : streakDays,
      longestStreak: demoCompleted ? DEFAULT_USERS[userId]?.longestStreak || 0 : longestStreak,
      lastActivityDate,
      dbConnected: true,
    });
  } catch (error) {
    console.warn('[Neon DB] POST error (client keeps local progress):', (error as any)?.message || error);
    return internalError('offline');
  }
}
