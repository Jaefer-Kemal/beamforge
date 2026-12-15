'use client';

import React, { useEffect, useRef } from 'react';
import {
  Sparkles,
  RotateCcw,
  Layers,
  Cpu,
  Zap,
  ShieldAlert,
  Server,
  GitFork,
  Database,
  Network,
  Radio,
  Award,
  Flame,
  AlertTriangle,
} from 'lucide-react';
import { Badge } from '../../types/badges';

interface BadgeCelebrationModalProps {
  badge: Badge | null;
  isUnlocked: boolean;
  userName?: string;
  userRole?: string;
  userLevel?: number;
  isDark?: boolean;
  onClose: () => void;
}

export const BADGE_ICONS: Record<string, React.ElementType> = {
  Sparkles,
  RotateCcw,
  Layers,
  Cpu,
  Zap,
  ShieldAlert,
  Server,
  GitFork,
  Database,
  Network,
  Radio,
  Award,
  Flame,
  AlertTriangle,
};

/** Shown once when a badge is earned. One message, one action. */
export const BadgeCelebrationModal: React.FC<BadgeCelebrationModalProps> = ({ badge, isUnlocked, onClose }) => {
  const buttonRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (!badge) return;
    buttonRef.current?.focus();
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose();
    };
    document.addEventListener('keydown', onKey);
    return () => document.removeEventListener('keydown', onKey);
  }, [badge, onClose]);

  if (!badge) return null;
  const Icon = BADGE_ICONS[badge.iconName] || Award;

  return (
    <div
      className="fixed inset-0 z-[100] flex items-center justify-center p-4 bg-black/50 animate-fade-in"
      onMouseDown={(e) => {
        if (e.target === e.currentTarget) onClose();
      }}
    >
      <div
        role="dialog"
        aria-modal="true"
        aria-labelledby="badge-dialog-title"
        className="w-full max-w-sm rounded-lg border border-bf-rule-strong bg-bf-surface p-6 shadow-glass-popover"
      >
        <div className="flex items-start gap-4">
          <div className="grid h-12 w-12 shrink-0 place-items-center rounded-md border border-bf-rule bg-bf-surface-2 text-bf-accent">
            <Icon className="h-6 w-6" aria-hidden />
          </div>
          <div className="min-w-0">
            <p className="text-sm text-bf-muted">{isUnlocked ? 'Badge earned' : 'Badge locked'}</p>
            <h2 id="badge-dialog-title" className="text-lg font-semibold leading-snug text-bf-ink">
              {badge.title}
            </h2>
          </div>
        </div>
        <p className="mt-4 text-sm leading-relaxed text-bf-ink-2">{badge.description}</p>
        <p className="mt-2 text-sm text-bf-muted">{badge.criteria}</p>
        <button
          ref={buttonRef}
          onClick={onClose}
          className="mt-6 h-10 w-full rounded-md bg-bf-accent text-sm font-semibold text-bf-on-accent hover:bg-bf-accent-hover"
        >
          Continue
        </button>
      </div>
    </div>
  );
};
