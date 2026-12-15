'use client';

import React, { useEffect, useState } from 'react';
import Link from 'next/link';
import { Sun, Moon, Menu, X } from 'lucide-react';
import { BeamForgeLogo } from '../navigation/BeamForgeLogo';
import { UserAvatar } from '../navigation/UserAvatar';
import { useWorkspaceStore } from '../../state/useWorkspaceStore';
import { AuthModal } from '../workspace/AuthModal';
import { authClient } from '../../lib/auth/client';
import { GUEST_USER } from '../../types/user';

const NAV_LINKS = [
  { href: '/syllabus', label: 'Syllabus' },
  { href: '#grading', label: 'How grading works' },
  { href: '#capstone', label: 'Capstone' },
];

export function LandingNavbar() {
  const {
    theme,
    toggleTheme,
    currentUser,
    activeExerciseId,
    hydrateFromStorageAndDb,
    isAuthModalOpen,
    setIsAuthModalOpen,
  } = useWorkspaceStore();
  const [menuOpen, setMenuOpen] = useState(false);
  const [lastLessonId, setLastLessonId] = useState<string | null>(null);
  const [isAuthed, setIsAuthed] = useState(false);

  useEffect(() => {
    hydrateFromStorageAndDb();
  }, [hydrateFromStorageAndDb]);

  useEffect(() => {
    try {
      setIsAuthed(
        localStorage.getItem('bf_is_authenticated') === 'true' ||
          (!!currentUser && !currentUser.isGuest && currentUser.id !== 'guest'),
      );
    } catch {}
  }, [currentUser]);

  useEffect(() => {
    try {
      const stored = localStorage.getItem('beamforge_active_exercise');
      const active = currentUser?.lastActiveExercise || stored || activeExerciseId;
      if (active && active !== 'ch01-l01') setLastLessonId(active);
    } catch {}
  }, [currentUser?.lastActiveExercise, activeExerciseId]);

  const handleSignOut = async () => {
    try {
      await authClient.signOut();
    } catch {}
    try {
      localStorage.removeItem('bf_is_authenticated');
      localStorage.setItem('bf_current_user_id', 'guest');
    } catch {}
    useWorkspaceStore.setState({ currentUser: GUEST_USER });
    setMenuOpen(false);
  };

  const isDark = theme === 'dark';
  const primaryHref = lastLessonId ? `/learn/${lastLessonId}` : '/learn/ch01-l01';
  const primaryLabel = lastLessonId ? `Resume ${lastLessonId}` : 'Start chapter 1';

  return (
    <header className="lp-nav">
      <div className="lp-wrap flex h-16 items-center justify-between gap-4">
        <Link href="/" className="flex shrink-0 items-center gap-2.5" aria-label="BeamForge home">
          <BeamForgeLogo size={24} />
          <span className="text-[1.15rem] font-semibold tracking-tight">BeamForge</span>
        </Link>

        <nav className="hidden items-center gap-7 lg:flex" aria-label="Main">
          {NAV_LINKS.map((l) => (
            <a key={l.href} href={l.href} className="lp-nav-link">
              {l.label}
            </a>
          ))}
        </nav>

        <div className="flex shrink-0 items-center gap-2">
          <button
            type="button"
            onClick={toggleTheme}
            className="lp-icon-btn"
            aria-label={isDark ? 'Switch to light theme' : 'Switch to dark theme'}
          >
            {isDark ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
          </button>

          {isAuthed ? (
            <Link href="/profile" className="hidden items-center gap-2 px-1 lg:inline-flex" title="Your profile">
              <UserAvatar user={currentUser} size="xs" />
              <span className="max-w-[9rem] truncate text-[0.95rem]">{currentUser?.name || 'Your profile'}</span>
            </Link>
          ) : (
            <button
              id="landing-signin-btn"
              type="button"
              onClick={() => setIsAuthModalOpen(true)}
              className="lp-nav-link hidden px-2 lg:inline-flex"
            >
              Sign in
            </button>
          )}

          <Link href={primaryHref} className="lp-btn lp-btn-primary lp-btn-sm hidden sm:inline-flex">
            {primaryLabel}
          </Link>

          <button
            type="button"
            onClick={() => setMenuOpen((o) => !o)}
            className="lp-icon-btn lg:hidden"
            aria-expanded={menuOpen}
            aria-controls="lp-mobile-menu"
            aria-label={menuOpen ? 'Close menu' : 'Open menu'}
          >
            {menuOpen ? <X className="h-5 w-5" /> : <Menu className="h-5 w-5" />}
          </button>
        </div>
      </div>

      {menuOpen && (
        <div id="lp-mobile-menu" className="border-t lg:hidden" style={{ borderColor: 'var(--lp-rule)' }}>
          <nav className="lp-wrap flex flex-col py-3" aria-label="Main">
            {NAV_LINKS.map((l) => (
              <a key={l.href} href={l.href} onClick={() => setMenuOpen(false)} className="py-2.5 text-[1.05rem]">
                {l.label}
              </a>
            ))}
            <div className="mt-3 flex flex-col gap-3 border-t pt-4" style={{ borderColor: 'var(--lp-rule)' }}>
              {isAuthed ? (
                <div className="flex items-center justify-between">
                  <Link href="/profile" onClick={() => setMenuOpen(false)} className="flex min-w-0 items-center gap-2">
                    <UserAvatar user={currentUser} size="sm" />
                    <span className="truncate">{currentUser?.name || 'Your profile'}</span>
                  </Link>
                  <button type="button" onClick={handleSignOut} className="lp-link text-[0.95rem]">
                    Sign out
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  onClick={() => {
                    setMenuOpen(false);
                    setIsAuthModalOpen(true);
                  }}
                  className="lp-btn"
                >
                  Sign in
                </button>
              )}
              <Link href={primaryHref} onClick={() => setMenuOpen(false)} className="lp-btn lp-btn-primary">
                {primaryLabel}
              </Link>
            </div>
          </nav>
        </div>
      )}

      <AuthModal isOpen={isAuthModalOpen} onClose={() => setIsAuthModalOpen(false)} />
    </header>
  );
}
