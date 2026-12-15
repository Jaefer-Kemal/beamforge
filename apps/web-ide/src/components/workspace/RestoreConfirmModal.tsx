'use client';

import React from 'react';
import { RotateCcw, AlertTriangle, X } from 'lucide-react';
import type { UserSubmissionRecord } from '../../types/submissions';

interface RestoreConfirmModalProps {
  isOpen: boolean;
  submission: UserSubmissionRecord | null;
  isDark: boolean;
  onClose: () => void;
  onConfirm: () => void;
}

export const RestoreConfirmModal: React.FC<RestoreConfirmModalProps> = ({
  isOpen,
  submission,
  isDark,
  onClose,
  onConfirm,
}) => {
  if (!isOpen || !submission) return null;

  const formattedDate = new Date(submission.createdAt).toLocaleTimeString([], {
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  });

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-3 sm:p-4 bg-black/60 animate-fade-in">
      <div
        className="w-full max-w-md rounded-2xl p-4 sm:p-6 shadow-2xl relative overflow-hidden glass-floating glass-specular-rim"
        style={{
          background: isDark ? 'rgba(26, 36, 32, 0.70)' : 'rgba(255, 255, 255, 0.75)',
          border: isDark ? '1px solid rgba(169, 5, 51, 0.35)' : '1px solid rgba(169, 5, 51, 0.40)',
          boxShadow: isDark
            ? '0 24px 60px rgba(0, 0, 0, 0.75), 0 0 30px rgba(169, 5, 51, 0.20), inset 0 1px 0 rgba(255, 255, 255, 0.30), inset 0 -1px 0 rgba(0, 0, 0, 0.50)'
            : '0 20px 50px rgba(26, 36, 32, 0.15), 0 0 30px rgba(169, 5, 51, 0.15), inset 0 1px 0 rgba(255, 255, 255, 0.95), inset 0 -1px 0 rgba(26, 36, 32, 0.05)',
        }}
      >
        {/* Close Button */}
        <button
          id="close-restore-modal-btn"
          onClick={onClose}
          className="absolute top-4 right-4 p-1.5 rounded-lg text-slate-400 hover:text-slate-200 transition-colors cursor-pointer"
          style={{ background: isDark ? 'rgba(255, 255, 255, 0.05)' : 'rgba(26, 36, 32, 0.05)' }}
        >
          <X className="w-4 h-4" />
        </button>

        {/* Modal Icon & Header */}
        <div className="flex items-start gap-3.5 mb-4">
          <div
            className="w-10 h-10 rounded-xl flex items-center justify-center flex-shrink-0"
            style={{
              background: 'rgba(169, 5, 51, 0.15)',
              border: '1px solid rgba(169, 5, 51, 0.35)',
              color: '#a90533',
            }}
          >
            <AlertTriangle className="w-5 h-5" />
          </div>
          <div>
            <h3
              className="text-base font-bold tracking-tight"
              style={{ color: isDark ? '#eceee8' : '#1a2420' }}
            >
              Restore Submission to Editor?
            </h3>
            <p
              className="text-xs font-mono font-medium mt-0.5"
              style={{ color: isDark ? '#ee9bb1' : '#8a0429' }}
            >
              Submission {submission.id.slice(0, 8)} ({formattedDate})
            </p>
          </div>
        </div>

        {/* Warning Text */}
        <div
          className="rounded-xl p-3.5 mb-5 text-xs leading-relaxed"
          style={{
            background: isDark ? 'rgba(169, 5, 51, 0.08)' : 'rgba(169, 5, 51, 0.05)',
            border: isDark ? '1px solid rgba(169, 5, 51, 0.20)' : '1px solid rgba(169, 5, 51, 0.20)',
            color: isDark ? '#dde1d9' : '#3a433e',
          }}
        >
          This will replace the code currently loaded in your editor with this past submission snapshot. Any unsaved edits will be replaced.
        </div>

        {/* Actions */}
        <div className="flex items-center justify-end gap-2.5">
          <button
            id="cancel-restore-btn"
            onClick={onClose}
            className="px-4 py-2 rounded-xl text-xs font-semibold cursor-pointer transition-all"
            style={{
              background: isDark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(26, 36, 32, 0.06)',
              color: isDark ? '#dde1d9' : '#26302b',
              border: isDark ? '1px solid rgba(255, 255, 255, 0.12)' : '1px solid rgba(26, 36, 32, 0.12)',
            }}
          >
            Cancel
          </button>
          <button
            id="confirm-restore-btn"
            onClick={() => {
              onConfirm();
              onClose();
            }}
            className="flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-semibold cursor-pointer transition-all"
            style={{
              background: '#a90533',
              color: '#FFFFFF',
              boxShadow: '0 4px 14px rgba(169, 5, 51, 0.35)',
            }}
          >
            <RotateCcw className="w-3.5 h-3.5" />
            <span>Restore Code</span>
          </button>
        </div>
      </div>
    </div>
  );
};

