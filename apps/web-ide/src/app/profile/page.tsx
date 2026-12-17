'use client';

import React, { useEffect, useRef, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useWorkspaceStore } from '../../state/useWorkspaceStore';
import { authClient } from '../../lib/auth/client';
import { GUEST_USER, xpToRole } from '../../types/user';
import { UserAvatar, PRESET_BEAM_AVATARS } from '../../components/navigation/UserAvatar';
import { BootDevTopBar } from '../../components/navigation/BootDevTopBar';
import { LeaderboardDrawer } from '../../components/workspace/LeaderboardDrawer';
import { getUserBadgesSummary } from '../../types/badges';
import {
  chapterProgress,
  completedTotal,
  courseItem,
  itemLabel,
  nextUnfinished,
  COURSE_TOTAL,
} from '../../lib/courseStats';

interface SubmissionItem {
  id: string;
  exerciseId: string;
  status: string;
  score: number;
  durationMs: number;
  createdAt: string;
}

const MAX_BIO = 280;

function timeAgo(iso: string): string {
  const t = new Date(iso).getTime();
  if (!Number.isFinite(t)) return '';
  const s = Math.max(0, (Date.now() - t) / 1000);
  if (s < 60) return 'just now';
  if (s < 3600) return `${Math.floor(s / 60)} min ago`;
  if (s < 86400) return `${Math.floor(s / 3600)} h ago`;
  if (s < 86400 * 14) return `${Math.floor(s / 86400)} d ago`;
  return new Date(t).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' });
}

/** Small accessible dialog used for the avatar picker and the reset confirmation. */
function Dialog({ title, onClose, children }: { title: string; onClose: () => void; children: React.ReactNode }) {
  const ref = useRef<HTMLDivElement>(null);
  useEffect(() => {
    ref.current?.querySelector<HTMLElement>('button, input')?.focus();
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [onClose]);
  return (
    <div
      className="fixed inset-0 z-[90] flex items-center justify-center bg-black/50 p-4 animate-fade-in"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div
        ref={ref}
        role="dialog"
        aria-modal="true"
        aria-label={title}
        className="w-full max-w-md rounded-lg border border-bf-rule-strong bg-bf-surface p-6 shadow-glass-popover"
      >
        <h2 className="text-base font-semibold text-bf-ink">{title}</h2>
        {children}
      </div>
    </div>
  );
}

export default function ProfilePage() {
  const router = useRouter();
  const {
    currentUser,
    completedLevelIds,
    totalXp,
    hydrateFromStorageAndDb,
    setIsAuthModalOpen,
    switchExercise,
    setBootDevView,
  } = useWorkspaceStore();

  const [mounted, setMounted] = useState(false);
  const [submissions, setSubmissions] = useState<SubmissionItem[]>([]);
  const [subsState, setSubsState] = useState<'idle' | 'loading' | 'ready' | 'unavailable'>('idle');
  const [avatarOpen, setAvatarOpen] = useState(false);
  const [selectedAvatarId, setSelectedAvatarId] = useState<string>(currentUser?.customAvatarId || '');
  const [bio, setBio] = useState(currentUser?.bio || '');
  const [savingBio, setSavingBio] = useState(false);
  const [bioSaved, setBioSaved] = useState(false);
  const [resetOpen, setResetOpen] = useState(false);
  const [resetInput, setResetInput] = useState('');
  const [resetting, setResetting] = useState(false);
  const [achievementsOpen, setAchievementsOpen] = useState(false);

  const isAuthed =
    mounted &&
    ((typeof window !== 'undefined' && localStorage.getItem('bf_is_authenticated') === 'true') ||
      (!currentUser?.isGuest && currentUser?.id !== 'guest'));

  useEffect(() => {
    setMounted(true);
    hydrateFromStorageAndDb();
  }, [hydrateFromStorageAndDb]);

  useEffect(() => {
    setBio(currentUser?.bio || '');
    setSelectedAvatarId(currentUser?.customAvatarId || '');
  }, [currentUser?.bio, currentUser?.customAvatarId]);

  useEffect(() => {
    if (!isAuthed || !currentUser?.id || currentUser.id === 'guest') return;
    let cancelled = false;
    setSubsState('loading');
    fetch(`/api/user-progress?userId=${encodeURIComponent(currentUser.id)}&mode=submissions`)
      .then((r) => (r.ok ? r.json() : null))
      .then((data) => {
        if (cancelled) return;
        if (data && Array.isArray(data.submissions) && data.dbConnected !== false) {
          setSubmissions(data.submissions.slice(0, 8));
          setSubsState('ready');
        } else {
          setSubsState('unavailable');
        }
      })
      .catch(() => !cancelled && setSubsState('unavailable'));
    return () => {
      cancelled = true;
    };
  }, [currentUser?.id, isAuthed]);

  const postProfile = async (patch: Record<string, unknown>) => {
    if (!currentUser?.id || currentUser.id === 'guest') return false;
    try {
      const res = await fetch('/api/user-progress', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'update_profile', userId: currentUser.id, ...patch }),
      });
      return res.ok;
    } catch {
      return false;
    }
  };

  const persistLocalUser = (updated: typeof currentUser) => {
    useWorkspaceStore.setState({ currentUser: updated });
    try {
      localStorage.setItem(`beamforge_user_${updated!.id}`, JSON.stringify(updated));
    } catch {}
  };

  const handleSelectAvatar = async (avatarId: string) => {
    const effective = avatarId === 'google' ? '' : avatarId;
    setSelectedAvatarId(avatarId === 'google' ? '' : avatarId);
    setAvatarOpen(false);
    if (!currentUser) return;
    await postProfile({ customAvatarId: effective });
    persistLocalUser({ ...currentUser, customAvatarId: effective || undefined });
  };

  const handleSaveBio = async () => {
    if (!currentUser) return;
    setSavingBio(true);
    const ok = await postProfile({ bio });
    setSavingBio(false);
    if (ok) {
      persistLocalUser({ ...currentUser, bio });
      setBioSaved(true);
      setTimeout(() => setBioSaved(false), 2000);
    }
  };

  const handleSignOut = async () => {
    try {
      await authClient.signOut();
    } catch {}
    try {
      localStorage.removeItem('bf_is_authenticated');
      localStorage.setItem('bf_current_user_id', 'guest');
    } catch {}
    useWorkspaceStore.setState({ currentUser: GUEST_USER });
    router.push('/');
  };

  const handleReset = async () => {
    if (resetInput.trim().toUpperCase() !== 'RESET' || !currentUser?.id || currentUser.id === 'guest') return;
    setResetting(true);
    try {
      await fetch('/api/user-progress', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ action: 'reset_user_progress', userId: currentUser.id }),
      });
      for (let i = localStorage.length - 1; i >= 0; i--) {
        const key = localStorage.key(i);
        if (
          key &&
          (key.startsWith(`beamforge_completed_${currentUser.id}_`) ||
            key.startsWith(`beamforge_draft_${currentUser.id}_`) ||
            key.startsWith(`beamforge_accepted_${currentUser.id}_`))
        ) {
          localStorage.removeItem(key);
        }
      }
      useWorkspaceStore.setState({
        completedLevelIds: [],
        completedWithXpLevelIds: [],
        totalXp: 0,
        unlockedSolutionLessonIds: [],
      });
      setResetOpen(false);
      router.push('/learn/ch01-l01');
    } catch (err) {
      console.warn('Reset error:', err);
    } finally {
      setResetting(false);
    }
  };

  const goTo = (id: string) => {
    switchExercise(id);
    setBootDevView('lesson');
    router.push(`/learn/${id}`);
  };

  /* ------------------------------- derived ------------------------------- */
  const { level } = xpToRole(totalXp);
  const done = completedTotal(completedLevelIds);
  const pct = Math.round((done / COURSE_TOTAL) * 100);
  const next = nextUnfinished(completedLevelIds);
  const chapters = chapterProgress(completedLevelIds);
  const badges = currentUser ? getUserBadgesSummary(currentUser, completedLevelIds) : null;
  const streak = currentUser?.streakDays ?? 0;
  const bestStreak = Math.max(currentUser?.longestStreak ?? 0, streak);
  const bioChanged = bio !== (currentUser?.bio || '');

  const shell = (children: React.ReactNode) => (
    <div className="min-h-screen bg-bf-bg text-bf-ink">
      <BootDevTopBar />
      <main className="pt-14">{children}</main>
    </div>
  );

  if (!mounted) return shell(<div className="mx-auto max-w-5xl px-4 py-10 text-sm text-bf-muted">Loading profile…</div>);

  if (!isAuthed) {
    return shell(
      <div className="mx-auto flex min-h-[calc(100vh-3.5rem)] max-w-md flex-col justify-center px-4 py-10">
        <h1 className="text-2xl font-semibold tracking-tight">Sign in to see your profile</h1>
        <p className="mt-3 text-bf-ink-2 leading-relaxed">
          Your progress, submission history and achievements are saved to your account. Without one, progress stays in this browser only.
        </p>
        <div className="mt-6 flex flex-wrap gap-3">
          <button
            onClick={() => setIsAuthModalOpen(true)}
            className="h-11 rounded-md bg-bf-accent px-5 text-sm font-semibold text-bf-on-accent hover:bg-bf-accent-hover"
          >
            Sign in
          </button>
          <Link
            href="/learn/ch01-l01"
            className="inline-flex h-11 items-center rounded-md border border-bf-rule px-5 text-sm font-medium hover:bg-bf-surface-2"
          >
            Back to lessons
          </Link>
        </div>
      </div>,
    );
  }

  return shell(
    <div className="mx-auto max-w-5xl px-4 py-8 sm:px-6 sm:py-10">
      {/* Identity */}
      <header className="flex items-center gap-4 sm:gap-5">
        <button
          onClick={() => setAvatarOpen(true)}
          aria-label="Change avatar"
          className="shrink-0 rounded-lg focus-visible:outline-offset-4"
        >
          <UserAvatar user={currentUser} size="xl" shape="rounded" />
        </button>
        <div className="min-w-0">
          <h1 className="truncate text-2xl font-semibold tracking-tight sm:text-3xl">{currentUser?.name}</h1>
          <p className="truncate text-sm text-bf-muted">{currentUser?.email || 'Signed in'}</p>
          <p className="mt-1 text-sm text-bf-ink-2 tabular-nums">
            Level {level} · {totalXp.toLocaleString('en-US')} XP · {streak}-day streak{bestStreak > 0 ? ` · Best ${bestStreak}d` : ''}
          </p>
        </div>
      </header>

      <div className="mt-8 grid gap-10 lg:grid-cols-[minmax(0,1fr)_19rem]">
        {/* ---------------------------- main column ---------------------------- */}
        <div className="space-y-10 min-w-0">
          <section aria-labelledby="up-next" className="rounded-lg border border-bf-rule bg-bf-surface p-5">
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div className="min-w-0">
                <h2 id="up-next" className="text-sm text-bf-muted">
                  {next ? 'Up next' : 'Course complete'}
                </h2>
                {next ? (
                  <>
                    <p className="mt-1 text-lg font-semibold leading-snug">{courseItem(next.id)?.title}</p>
                    <p className="text-sm text-bf-muted">{itemLabel(next)}</p>
                  </>
                ) : (
                  <p className="mt-1 text-lg font-semibold">You have finished every lesson and milestone.</p>
                )}
              </div>
              <button
                onClick={() => (next ? goTo(next.id) : router.push('/syllabus'))}
                className="h-11 shrink-0 rounded-md bg-bf-accent px-5 text-sm font-semibold text-bf-on-accent hover:bg-bf-accent-hover"
              >
                {next ? (done === 0 ? 'Start' : 'Continue') : 'View syllabus'}
              </button>
            </div>
            <div className="mt-5">
              <div className="mb-1.5 flex justify-between text-sm tabular-nums">
                <span className="text-bf-ink">
                  {done} of {COURSE_TOTAL} complete
                </span>
                <span className="text-bf-muted">{pct}%</span>
              </div>
              <div
                className="h-2 rounded-full bg-bf-surface-2"
                role="progressbar"
                aria-valuemin={0}
                aria-valuemax={COURSE_TOTAL}
                aria-valuenow={done}
                aria-label="Course progress"
              >
                <div className="h-full rounded-full bg-bf-accent" style={{ width: `${pct}%` }} />
              </div>
            </div>
          </section>

          <section aria-labelledby="by-chapter">
            <h2 id="by-chapter" className="text-base font-semibold">
              Progress by chapter
            </h2>
            <ol className="mt-3 border-t border-bf-rule">
              {chapters.map((c) => (
                <li key={c.num} className="grid grid-cols-[1.75rem_minmax(0,1fr)_auto] items-center gap-x-3 gap-y-1.5 border-b border-bf-rule/70 py-3">
                  <span className="font-mono text-sm tabular-nums text-bf-muted">{c.num}</span>
                  <span className={`truncate text-sm ${c.done === c.total ? 'text-bf-ink' : 'text-bf-ink-2'}`}>{c.title}</span>
                  <span className="text-sm tabular-nums text-bf-muted">
                    {c.done}/{c.total}
                  </span>
                  <span className="col-start-2 col-end-4 h-1 rounded-full bg-bf-surface-2" aria-hidden>
                    <span
                      className={`block h-full rounded-full ${c.done === c.total ? 'bg-bf-pass' : 'bg-bf-accent'}`}
                      style={{ width: `${c.total ? (c.done / c.total) * 100 : 0}%` }}
                    />
                  </span>
                </li>
              ))}
            </ol>
          </section>

          <section aria-labelledby="recent">
            <h2 id="recent" className="text-base font-semibold">
              Recent submissions
            </h2>
            <div className="mt-3 border-t border-bf-rule">
              {subsState === 'loading' && (
                <div aria-hidden>
                  {[0, 1, 2].map((i) => (
                    <div key={i} className="my-3 h-9 animate-pulse rounded bg-bf-surface-2" />
                  ))}
                </div>
              )}
              {subsState === 'unavailable' && (
                <p className="py-4 text-sm text-bf-muted">Submission history is unavailable right now. Your progress is not affected.</p>
              )}
              {subsState === 'ready' && submissions.length === 0 && (
                <p className="py-4 text-sm text-bf-muted">No submissions yet. Submit a lesson and it will appear here.</p>
              )}
              {subsState === 'ready' && submissions.length > 0 && (
                <ul>
                  {submissions.map((s) => {
                    const passed = s.status === 'passed';
                    return (
                      <li key={s.id} className="flex items-center gap-3 border-b border-bf-rule/70 py-3">
                        <div className="min-w-0 flex-1">
                          <div className="truncate text-sm font-medium">{courseItem(s.exerciseId)?.title || s.exerciseId}</div>
                          <div className="text-xs text-bf-muted">{timeAgo(s.createdAt)}</div>
                        </div>
                        <span className={`text-sm font-medium ${passed ? 'text-bf-pass' : 'text-bf-muted'}`}>
                          {passed ? 'Passed' : s.status === 'error' ? 'Error' : 'Not passed'}
                        </span>
                        <span className="w-14 text-right text-sm tabular-nums text-bf-ink-2">{s.score}/100</span>
                      </li>
                    );
                  })}
                </ul>
              )}
            </div>
          </section>
        </div>

        {/* ----------------------------- side column ---------------------------- */}
        <aside className="space-y-10 min-w-0">
          <section aria-labelledby="ach">
            <h2 id="ach" className="text-base font-semibold">
              Achievements
            </h2>
            <p className="mt-1 text-sm text-bf-ink-2 tabular-nums">
              {badges?.unlockedCount ?? 0} of {badges?.total ?? 0} earned
            </p>
            {badges && badges.unlocked.length > 0 && (
              <ul className="mt-3 space-y-1.5 text-sm">
                {badges.unlocked.slice(0, 5).map((b) => (
                  <li key={b.id} className="truncate text-bf-ink">
                    {b.title}
                  </li>
                ))}
              </ul>
            )}
            <button
              onClick={() => setAchievementsOpen(true)}
              className="mt-3 h-9 rounded-md border border-bf-rule px-3 text-sm font-medium hover:bg-bf-surface-2"
            >
              View all achievements
            </button>
          </section>

          <section aria-labelledby="settings">
            <h2 id="settings" className="text-base font-semibold">
              Settings
            </h2>
            <div className="mt-3">
              <label htmlFor="bio" className="text-sm font-medium">
                About you
              </label>
              <textarea
                id="bio"
                value={bio}
                maxLength={MAX_BIO}
                rows={3}
                onChange={(e) => setBio(e.target.value)}
                placeholder="A line about what you are learning"
                className="mt-1.5 w-full resize-none rounded-md border border-bf-rule bg-bf-surface p-3 text-sm placeholder:text-bf-muted"
              />
              <div className="mt-1.5 flex items-center justify-between">
                <span className="text-xs text-bf-muted tabular-nums">
                  {bio.length}/{MAX_BIO}
                </span>
                <button
                  onClick={handleSaveBio}
                  disabled={!bioChanged || savingBio}
                  className="h-9 rounded-md border border-bf-rule px-3 text-sm font-medium hover:bg-bf-surface-2 disabled:opacity-50 disabled:hover:bg-transparent"
                >
                  {savingBio ? 'Saving…' : bioSaved ? 'Saved' : 'Save'}
                </button>
              </div>
            </div>
            <button
              onClick={() => setAvatarOpen(true)}
              className="mt-4 h-9 rounded-md border border-bf-rule px-3 text-sm font-medium hover:bg-bf-surface-2"
            >
              Change avatar
            </button>
          </section>

          <section aria-labelledby="account">
            <h2 id="account" className="text-base font-semibold">
              Account
            </h2>
            <button
              onClick={handleSignOut}
              className="mt-3 h-9 rounded-md border border-bf-rule px-3 text-sm font-medium hover:bg-bf-surface-2"
            >
              Sign out
            </button>
          </section>
        </aside>
      </div>

      {/* Danger zone, last on the page */}
      <section aria-labelledby="danger" className="mt-14 border-t border-bf-rule pt-6">
        <h2 id="danger" className="text-base font-semibold text-bf-fail">
          Danger zone
        </h2>
        <div className="mt-2 flex flex-wrap items-center justify-between gap-4">
          <p className="max-w-xl text-sm text-bf-ink-2">
            Resetting erases your completed lessons, XP, streak and saved code. This cannot be undone.
          </p>
          <button
            onClick={() => {
              setResetInput('');
              setResetOpen(true);
            }}
            className="h-10 rounded-md border border-bf-fail px-4 text-sm font-semibold text-bf-fail hover:bg-bf-surface-2"
          >
            Reset progress
          </button>
        </div>
      </section>

      {avatarOpen && (
        <Dialog title="Choose an avatar" onClose={() => setAvatarOpen(false)}>
          <div className="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-3">
            {currentUser?.avatarUrl && (
              <button
                onClick={() => handleSelectAvatar('google')}
                aria-pressed={!selectedAvatarId}
                className={`flex flex-col items-center gap-2 rounded-md border p-3 text-sm ${
                  !selectedAvatarId ? 'border-bf-accent' : 'border-bf-rule hover:bg-bf-surface-2'
                }`}
              >
                {/* eslint-disable-next-line @next/next/no-img-element */}
                <img src={currentUser.avatarUrl} alt="" className="h-10 w-10 rounded-md object-cover" />
                Account photo
              </button>
            )}
            {PRESET_BEAM_AVATARS.map((av) => {
              const Icon = av.icon;
              const selected = selectedAvatarId === av.id;
              return (
                <button
                  key={av.id}
                  onClick={() => handleSelectAvatar(av.id)}
                  aria-pressed={selected}
                  className={`flex flex-col items-center gap-2 rounded-md border p-3 text-sm ${
                    selected ? 'border-bf-accent' : 'border-bf-rule hover:bg-bf-surface-2'
                  }`}
                >
                  <span className="grid h-10 w-10 place-items-center rounded-md" style={{ background: av.bg }}>
                    <Icon className="h-5 w-5" style={{ color: av.color }} />
                  </span>
                  <span className="w-full truncate text-center">{av.name}</span>
                </button>
              );
            })}
          </div>
          <button
            onClick={() => setAvatarOpen(false)}
            className="mt-5 h-9 w-full rounded-md border border-bf-rule text-sm font-medium hover:bg-bf-surface-2"
          >
            Cancel
          </button>
        </Dialog>
      )}

      {resetOpen && (
        <Dialog title="Reset all progress?" onClose={() => setResetOpen(false)}>
          <p className="mt-2 text-sm leading-relaxed text-bf-ink-2">
            Your completed lessons, XP, streak and saved code will be erased permanently.
          </p>
          <label htmlFor="reset-confirm" className="mt-4 block text-sm font-medium">
            Type RESET to confirm
          </label>
          <input
            id="reset-confirm"
            value={resetInput}
            onChange={(e) => setResetInput(e.target.value)}
            autoComplete="off"
            className="mt-1.5 h-10 w-full rounded-md border border-bf-rule bg-bf-surface px-3 font-mono text-sm"
          />
          <div className="mt-5 flex justify-end gap-2">
            <button
              onClick={() => setResetOpen(false)}
              disabled={resetting}
              className="h-10 rounded-md border border-bf-rule px-4 text-sm font-medium hover:bg-bf-surface-2"
            >
              Cancel
            </button>
            <button
              onClick={handleReset}
              disabled={resetInput.trim().toUpperCase() !== 'RESET' || resetting}
              className="h-10 rounded-md bg-bf-fail px-4 text-sm font-semibold text-white disabled:opacity-40"
            >
              {resetting ? 'Resetting…' : 'Reset progress'}
            </button>
          </div>
        </Dialog>
      )}

      <LeaderboardDrawer
        isOpen={achievementsOpen}
        currentUserId={currentUser?.id || ''}
        initialTab="badges"
        onClose={() => setAchievementsOpen(false)}
      />
    </div>,
  );
}
