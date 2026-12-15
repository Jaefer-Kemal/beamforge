'use client';

import React from 'react';
import { RotateCcw, AlertTriangle, X } from 'lucide-react';

interface ResetConfirmModalProps {
  isOpen: boolean;
  fileName: string;
  isDark: boolean;
  onClose: () => void;
  onConfirm: () => void;
}

export const ResetConfirmModal: React.FC<ResetConfirmModalProps> = ({
  isOpen,
  fileName,
  isDark,
  onClose,
  onConfirm,
}) => {
  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 animate-fade-in">
      <div
        className="w-full max-w-md rounded-2xl p-4 sm:p-6 shadow-2xl relative overflow-hidden glass-floating glass-specular-rim"
        style={{
          background: isDark ? 'rgba(26, 36, 32, 0.70)' : 'rgba(255, 255, 255, 0.75)',
          border: isDark ? '1px solid rgba(196, 50, 31, 0.35)' : '1px solid rgba(196, 50, 31, 0.40)',
          boxShadow: isDark
            ? '0 24px 60px rgba(0, 0, 0, 0.75), 0 0 30px rgba(196, 50, 31, 0.20), inset 0 1px 0 rgba(255, 255, 255, 0.30), inset 0 -1px 0 rgba(0, 0, 0, 0.50)'
            : '0 20px 50px rgba(26, 36, 32, 0.15), 0 0 30px rgba(196, 50, 31, 0.15), inset 0 1px 0 rgba(255, 255, 255, 0.95), inset 0 -1px 0 rgba(26, 36, 32, 0.05)',
        }}
      >
        {/* Close Button */}
        <button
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
              background: 'rgba(196, 50, 31, 0.15)',
              border: '1px solid rgba(196, 50, 31, 0.35)',
              color: '#c4321f',
            }}
          >
            <AlertTriangle className="w-5 h-5" />
          </div>
          <div>
            <h3
              className="text-base font-bold tracking-tight"
              style={{ color: isDark ? '#eceee8' : '#1a2420' }}
            >
              Reset to Starter Template?
            </h3>
            <p
              className="text-xs font-mono font-medium mt-0.5"
              style={{ color: isDark ? '#f4a294' : '#b42318' }}
            >
              Target: {fileName}
            </p>
          </div>
        </div>

        {/* Warning Text */}
        <div
          className="rounded-xl p-3.5 mb-5 text-xs leading-relaxed"
          style={{
            background: isDark ? 'rgba(196, 50, 31, 0.08)' : 'rgba(196, 50, 31, 0.05)',
            border: isDark ? '1px solid rgba(196, 50, 31, 0.20)' : '1px solid rgba(196, 50, 31, 0.20)',
            color: isDark ? '#dde1d9' : '#3a433e',
          }}
        >
          This will discard all your current modifications in <span className="font-mono font-semibold">{fileName}</span> and restore the initial template. This action cannot be undone.
        </div>

        {/* Actions */}
        <div className="flex items-center justify-end gap-2.5">
          <button
            onClick={onClose}
            className="px-4 py-2 rounded-xl text-xs font-semibold cursor-pointer transition-all"
            style={{
              background: isDark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(26, 36, 32, 0.06)',
              color: isDark ? '#dde1d9' : '#26302b',
              border: isDark ? '1px solid rgba(255, 255, 255, 0.12)' : '1px solid rgba(26, 36, 32, 0.12)',
            }}
          >
            Keep Editing
          </button>
          <button
            onClick={() => {
              onConfirm();
              onClose();
            }}
            className="flex items-center gap-1.5 px-4 py-2 rounded-xl text-xs font-semibold cursor-pointer transition-all"
            style={{
              background: '#c4321f',
              color: '#FFFFFF',
              boxShadow: '0 4px 14px rgba(196, 50, 31, 0.35)',
            }}
          >
            <RotateCcw className="w-3.5 h-3.5" />
            <span>Reset File</span>
          </button>
        </div>
      </div>
    </div>
  );
};

