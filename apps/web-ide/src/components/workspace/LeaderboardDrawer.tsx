'use client';

import React, { useCallback, useEffect, useRef, useState } from 'react';
import { X, RefreshCw, Check, Award } from 'lucide-react';
import { BADGE_CATALOG, getUserBadgesSummary, Badge } from '../../types/badges';
import { BADGE_ICONS } from './BadgeCelebrationModal';
import { useWorkspaceStore } from '../../state/useWorkspaceStore';
import { chapterProgress, completedTotal, COURSE_TOTAL } from '../../lib/courseStats';

interface LeaderboardEntry {
  id: string;
  name: string;
  level: number;
  totalXp: number;
  completedCount: number;
}

interface LeaderboardDrawerProps {
  isOpen: boolean;
  currentUserId: string;
  isDark?: boolean;
  initialTab?: 'rankings' | 'badges';
  onClose: () => void;
}

type Tab = 'rankings' | 'badges';

const fmt = (n: number) => n.toLocaleString('en-US');

export const LeaderboardDrawer: React.FC<LeaderboardDrawerProps> = ({
  isOpen,
  currentUserId,
  initialTab = 'rankings',
  onClose,
}) => {
  const [tab, setTab] = useState<Tab>(initialTab);
  const [entries, setEntries] = useState<LeaderboardEntry[]>([]);
  const [loading, setLoading] = useState(false);
  const [failed, setFailed] = useState(false);
  const [sampleData, setSampleData] = useState(false);
  const closeRef = useRef<HTMLButtonElement>(null);

  const { currentUser, completedLevelIds, totalXp, setIsAuthModalOpen } = useWorkspaceStore();
  const isGuest = !currentUser || currentUser.isGuest || currentUser.id === 'guest';

  const load = useCallback(async () => {
    setLoading(true);
    setFailed(false);
    try {
      const res = await fetch('/api/user-progress?mode=leaderboard');
      if (!res.ok) throw new Error(String(res.status));
      const data = await res.json();
      setEntries(Array.isArray(data.leaderboard) ? data.leaderboard : []);
      setSampleData(!data.dbConnected);
    } catch {
      setFailed(true);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    if (!isOpen) return;
    setTab(initialTab);
    load();
    closeRef.current?.focus();
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [isOpen, initialTab, load, onClose]);

  if (!isOpen) return null;

  const summary = getUserBadgesSummary(currentUser, completedLevelIds);
  const chapters = chapterProgress(completedLevelIds);
  const earnedIds = new Set(summary.unlocked.map((b) => b.id));
  const streak = currentUser?.streakDays ?? 0;
  const bestStreak = Math.max(currentUser?.longestStreak ?? 0, streak);

  const myIndex = entries.findIndex((e) => e.id === currentUserId);
  const myLevel = currentUser?.level || 1;

  const detail = (b: Badge): string => {
    if (earnedIds.has(b.id)) return b.description;
    if (b.category === 'chapter' && b.chapterNumber) {
      const c = chapters[b.chapterNumber - 1];
      const unit = b.chapterNumber === 12 ? 'milestones' : 'lessons';
      return `${b.criteria}. ${c.done} of ${c.total} ${unit} done.`;
    }
    if (b.id === 'badge_streak_7d') return `${b.criteria}. Current streak: ${streak} ${streak === 1 ? 'day' : 'days'} (best: ${bestStreak}d).`;
    return b.criteria;
  };

  const BadgeRow = ({ b }: { b: Badge }) => {
    const earned = earnedIds.has(b.id);
    const Icon = BADGE_ICONS[b.iconName] || Award;
    return (
      <li className="flex gap-3 px-5 py-3 border-b border-bf-rule/70">
        <span
          className={`mt-0.5 grid h-9 w-9 shrink-0 place-items-center rounded-md border ${
            earned ? 'border-bf-pass text-bf-pass' : 'border-bf-rule text-bf-muted'
          }`}
        >
          {earned ? <Check className="h-4 w-4" aria-hidden /> : <Icon className="h-4 w-4" aria-hidden />}
          <span className="sr-only">{earned ? 'Earned' : 'Not earned yet'}</span>
        </span>
        <div className="min-w-0">
          <div className={`text-sm font-medium ${earned ? 'text-bf-ink' : 'text-bf-ink-2'}`}>{b.title}</div>
          <p className="text-sm text-bf-muted leading-snug">{detail(b)}</p>
        </div>
      </li>
    );
  };

  const chapterBadges = BADGE_CATALOG.filter((b) => b.category === 'chapter');
  const otherBadges = BADGE_CATALOG.filter((b) => b.category !== 'chapter');

  return (
    <div
      className="fixed inset-0 z-50 flex justify-end bg-black/50 animate-fade-in"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <aside
        role="dialog"
        aria-modal="true"
        aria-label="Leaderboard and achievements"
        className="flex h-full w-full max-w-md flex-col border-l border-bf-rule-strong bg-bf-surface animate-slide-left"
      >
        <header className="flex items-center justify-between px-5 h-14 border-b border-bf-rule shrink-0">
          <h2 className="text-base font-semibold text-bf-ink">{tab === 'rankings' ? 'Leaderboard' : 'Achievements'}</h2>
          <button
            ref={closeRef}
            onClick={onClose}
            aria-label="Close"
            className="grid h-9 w-9 place-items-center rounded-md text-bf-muted hover:bg-bf-surface-2 hover:text-bf-ink"
          >
            <X className="h-4 w-4" />
          </button>
        </header>

        <div role="tablist" aria-label="Leaderboard sections" className="flex px-5 border-b border-bf-rule shrink-0">
          {(
            [
              ['rankings', 'Rankings'],
              ['badges', `Achievements (${summary.unlockedCount}/${summary.total})`],
            ] as const
          ).map(([k, label]) => (
            <button
              key={k}
              id={`drawer-tab-${k}`}
              role="tab"
              aria-selected={tab === k}
              onClick={() => setTab(k)}
              className={`relative h-11 pr-6 text-sm font-medium ${tab === k ? 'text-bf-ink' : 'text-bf-muted hover:text-bf-ink'}`}
            >
              {label}
              {tab === k && <span className="absolute inset-x-0 bottom-0 h-0.5 bg-bf-accent" style={{ right: '1.5rem' }} />}
            </button>
          ))}
        </div>

        <div className="flex-1 overflow-y-auto" role="tabpanel">
          {tab === 'rankings' && (
            <>
              <div className="flex items-center justify-between px-5 py-3 text-sm text-bf-muted">
                <span>Top learners by XP</span>
                <button
                  onClick={load}
                  disabled={loading}
                  aria-label="Refresh rankings"
                  className="grid h-8 w-8 place-items-center rounded-md hover:bg-bf-surface-2 hover:text-bf-ink disabled:opacity-50"
                >
                  <RefreshCw className={`h-4 w-4 ${loading ? 'animate-spin' : ''}`} />
                </button>
              </div>

              {sampleData && !failed && (
                <p className="mx-5 mb-3 rounded-md border border-bf-rule bg-bf-surface-2 px-3 py-2 text-sm text-bf-ink-2">
                  The database is offline, so these are sample profiles. Your own progress is still saved.
                </p>
              )}

              {failed && (
                <div className="mx-5 rounded-md border border-bf-rule px-4 py-5 text-sm text-bf-ink-2">
                  <p className="font-medium text-bf-ink">Rankings could not be loaded.</p>
                  <p className="mt-1 text-bf-muted">Check your connection and try again.</p>
                  <button onClick={load} className="mt-3 h-9 rounded-md border border-bf-rule px-3 font-medium text-bf-ink hover:bg-bf-surface-2">
                    Try again
                  </button>
                </div>
              )}

              {!failed && loading && entries.length === 0 && (
                <ul aria-hidden>
                  {[0, 1, 2, 3, 4].map((i) => (
                    <li key={i} className="mx-5 my-3 h-10 animate-pulse rounded bg-bf-surface-2" />
                  ))}
                </ul>
              )}

              {!failed && !loading && entries.length === 0 && (
                <div className="mx-5 rounded-md border border-bf-rule px-4 py-5 text-sm">
                  <p className="font-medium text-bf-ink">No one is on the board yet.</p>
                  <p className="mt-1 text-bf-muted">Pass a lesson to earn XP and take the first place.</p>
                </div>
              )}

              {entries.length > 0 && (
                <ol>
                  {entries.map((e, i) => {
                    const me = e.id === currentUserId;
                    return (
                      <li
                        key={e.id}
                        aria-current={me ? 'true' : undefined}
                        className={`flex items-center gap-3 px-5 py-3 border-b border-bf-rule/70 ${me ? 'bg-bf-surface-2' : ''}`}
                      >
                        <span className="w-7 text-right font-mono text-sm tabular-nums text-bf-muted">{i + 1}</span>
                        <div className="min-w-0 flex-1">
                          <div className="truncate text-sm font-medium text-bf-ink">
                            {e.name}
                            {me && <span className="ml-2 text-xs font-medium text-bf-accent">You</span>}
                          </div>
                          <div className="text-xs text-bf-muted tabular-nums">
                            Level {e.level} · {e.completedCount} of {COURSE_TOTAL} done
                          </div>
                        </div>
                        <span className="text-sm font-semibold tabular-nums text-bf-ink">{fmt(e.totalXp)} XP</span>
                      </li>
                    );
                  })}
                </ol>
              )}
            </>
          )}

          {tab === 'badges' && (
            <>
              <div className="px-5 pt-4 pb-3">
                <div className="flex items-baseline justify-between text-sm">
                  <span className="font-medium text-bf-ink">
                    {summary.unlockedCount} of {summary.total} earned
                  </span>
                  <span className="text-bf-muted tabular-nums">{completedTotal(completedLevelIds)} of {COURSE_TOTAL} items done</span>
                </div>
                <div className="mt-2 h-1.5 rounded-full bg-bf-surface-2" role="progressbar" aria-valuemin={0} aria-valuemax={summary.total} aria-valuenow={summary.unlockedCount} aria-label="Achievements earned">
                  <div className="h-full rounded-full bg-bf-accent" style={{ width: `${summary.percentage}%` }} />
                </div>
              </div>

              <h3 className="px-5 pt-3 pb-1 text-sm font-semibold text-bf-ink">Chapters</h3>
              <ul className="border-t border-bf-rule/70">
                {chapterBadges.map((b) => (
                  <BadgeRow key={b.id} b={b} />
                ))}
              </ul>
              <h3 className="px-5 pt-5 pb-1 text-sm font-semibold text-bf-ink">Other</h3>
              <ul className="border-t border-bf-rule/70">
                {otherBadges.map((b) => (
                  <BadgeRow key={b.id} b={b} />
                ))}
              </ul>
            </>
          )}
        </div>

        {/* Your standing is always visible on the rankings tab. */}
        {tab === 'rankings' && (
          <footer className="shrink-0 border-t border-bf-rule bg-bf-surface-2 px-5 py-3 text-sm">
            {isGuest ? (
              <div className="flex items-center justify-between gap-3">
                <span className="text-bf-ink-2">Sign in to appear on the leaderboard.</span>
                <button
                  onClick={() => {
                    onClose();
                    setIsAuthModalOpen(true);
                  }}
                  className="h-9 shrink-0 rounded-md bg-bf-accent px-3 font-semibold text-bf-on-accent hover:bg-bf-accent-hover"
                >
                  Sign in
                </button>
              </div>
            ) : (
              <div className="flex items-center justify-between gap-3 tabular-nums">
                <span className="text-bf-ink">
                  <span className="font-medium">You</span>
                  <span className="text-bf-muted">
                    {' '}
                    · Level {myLevel} ·{' '}
                    {myIndex >= 0 ? `rank ${myIndex + 1}` : entries.length > 0 ? 'outside the top 20' : 'not ranked yet'}
                  </span>
                </span>
                <span className="font-semibold text-bf-ink">{fmt(totalXp)} XP</span>
              </div>
            )}
          </footer>
        )}
      </aside>
    </div>
  );
};
