'use client';

import React, { useEffect, useRef, useState } from 'react';
import { useRouter } from 'next/navigation';
import {
  FlaskConical,
  Terminal,
  ShieldCheck,
  Play,
  Eye,
  EyeOff,
  RotateCcw,
  CheckCircle2,
  AlertTriangle,
  AlertCircle,
  Copy,
  Check,
  ChevronDown,
  Clock,
  ExternalLink,
  BookOpen,
  Code2,
  Trophy,
  Target,
  ArrowRight,
  WifiOff,
  History,
  Undo2,
  X,
  Maximize2,
  Minimize2,
  Lock,
  Server,
} from 'lucide-react';
import { useWorkspaceStore, loadUserDraft } from '../../state/useWorkspaceStore';
import type {
  OtpDocSignatureCard,
  AstRuleSpec,
  RunTestCaseResult,
  LessonContent,
  VisualSceneId,
} from '../../types/workspace';
import { configureMonacoErlang, ErlangCodeBlock, MOBILE_ERLANG_SYNTAX_TOKENS } from '../../lib/monacoErlang';
import { ORCHESTRATOR_HTTP_URL, getOrchestratorHttpUrl } from '../../lib/orchestratorConfig';
import { checkLessonAccessById } from '../../lib/curriculumAccess';
import { BeamConceptVisualizer } from '../pedagogy/BeamConceptVisualizer';
import { MentalModelCheckCard } from '../pedagogy/MentalModelCheckCard';
import { ErlangTermDiffCard } from '../pedagogy/ErlangTermDiffCard';
import { BeamFootprintCard } from '../pedagogy/BeamFootprintCard';
import { IncidentAlertBanner } from '../pedagogy/IncidentAlertBanner';
import { BeamMarkdownRenderer, renderInlineContent } from '../pedagogy/BeamMarkdownRenderer';
import { SolutionUnlockModal } from './SolutionUnlockModal';
import { ResetConfirmModal } from './ResetConfirmModal';
import { SolutionViewerTab } from './SolutionViewerTab';
import { LessonSubmissionsList } from './LessonSubmissionsList';
import { LessonSubmissionDetail } from './LessonSubmissionDetail';
import { PrerequisiteModal } from './PrerequisiteModal';

export type { LessonContent };

function resolveVisualScene(lesson: LessonContent): VisualSceneId | null {
  return lesson.visualScene || null;
}

// ── Monaco Editor lazy import ────────────────────────────────────────────────
let MonacoEditor: React.ComponentType<any> | null = null;
if (typeof window !== 'undefined') {
  import('@monaco-editor/react').then((m) => { MonacoEditor = m.default; });
}


// ── Markdown Renderer Delegated to BeamMarkdownRenderer ──────────────────────
const MarkdownRenderer = BeamMarkdownRenderer;

// ── OTP Doc Signature Card ───────────────────────────────────────────────────
function OtpDocCard({ card, isDark }: { card: OtpDocSignatureCard; isDark: boolean }) {
  const [expanded, setExpanded] = useState(false);
  return (
    <div className="otp-doc-card p-4 my-3 cursor-pointer" onClick={() => setExpanded((e) => !e)}>
      <div className="flex items-start justify-between gap-3">
        <div className="flex-1">
          <div className="flex items-center gap-2 mb-1">
            <span className="text-xs font-bold px-2 py-0.5 rounded-md flex items-center gap-1"
              style={{ background: 'rgba(102, 113, 106,0.18)', color: '#66716a' }}>
              <BookOpen className="w-3 h-3" />
              <span>OTP Docs</span>
            </span>
            <span className="text-xs font-mono font-bold" style={{ color: isDark ? '#c6ccc2' : '#3a433e' }}>
              {card.module}:{card.functionName}
            </span>
          </div>
          <code className="text-sm font-mono font-semibold block"
            style={{ color: isDark ? '#dde1d9' : '#121915' }}>
            {card.signature}
          </code>
        </div>
        <ChevronDown
          className={`w-4 h-4 flex-shrink-0 mt-1 transition-transform ${expanded ? 'rotate-180' : ''}`}
          style={{ color: isDark ? '#66716a' : '#515b55' }}
        />
      </div>

      {expanded && (
        <div className="mt-3 space-y-2 border-t pt-3"
          style={{ borderColor: isDark ? 'rgba(255,255,255,0.10)' : 'rgba(26, 36, 32,0.10)' }}>
          {/* Type spec */}
          <div>
            <div className="text-xs font-bold mb-1" style={{ color: isDark ? '#c6ccc2' : '#3a433e' }}>Types:</div>
            {card.typesSpec.map((t, i) => (
              <div key={i} className="text-xs font-mono pl-3 font-medium" style={{ color: isDark ? '#dde1d9' : '#1a2420' }}>{t}</div>
            ))}
          </div>
          {/* Description */}
          <p className="text-sm leading-relaxed font-normal" style={{ color: isDark ? '#dde1d9' : '#1a2420' }}>
            {renderInlineContent(card.description, isDark)}
          </p>
          {/* Complexity */}
          <div className="flex items-center gap-1.5 text-xs font-medium"
            style={{ color: isDark ? '#c6ccc2' : '#3a433e' }}>
            <Clock className="w-3 h-3 text-slate-400 shrink-0" />
            <span>{renderInlineContent(card.complexityNote, isDark)}</span>
          </div>
          {/* Links */}
          <div className="flex items-center gap-3">
            <a href={card.officialUrl} target="_blank" rel="noreferrer"
              className="text-xs font-medium hover:underline inline-flex items-center gap-1"
              style={{ color: '#3a433e' }}
              onClick={(e) => e.stopPropagation()}>
              <span>Official Erlang Docs</span>
              <ExternalLink className="w-3 h-3" />
            </a>
            {card.githubSourceUrl && (
              <a href={card.githubSourceUrl} target="_blank" rel="noreferrer"
                className="text-xs font-medium hover:underline inline-flex items-center gap-1"
                style={{ color: '#66716a' }}
                onClick={(e) => e.stopPropagation()}>
                <span>OTP Source</span>
                <ExternalLink className="w-3 h-3" />
              </a>
            )}
          </div>
        </div>
      )}
    </div>
  );
}

// ── Unified Test Case Card (Boot.dev-Style Test Suite + Live Diffs) ────────────
function UnifiedTestCaseCard({
  testCase,
  runTest,
  isDark,
}: {
  testCase: {
    id: string;
    title: string;
    erlangCall: string;
    expectedOutput: string;
    explanation: string;
  };
  runTest?: RunTestCaseResult;
  isDark: boolean;
}) {
  const [copied, setCopied] = useState(false);

  const handleCopy = (e: React.MouseEvent) => {
    e.stopPropagation();
    navigator.clipboard.writeText(testCase.erlangCall);
    setCopied(true);
    setTimeout(() => setCopied(false), 2000);
  };

  const isFailed = runTest && !runTest.passed;
  const isPassed = runTest && runTest.passed;

  return (
    <div
      className="rounded-xl p-3.5 mb-2.5 transition-all duration-200 border"
      style={{
        background: isDark
          ? isFailed
            ? 'rgba(196, 50, 31, 0.05)'
            : isPassed
            ? 'rgba(47, 125, 79, 0.04)'
            : 'rgba(255, 255, 255, 0.03)'
          : isFailed
          ? 'rgba(196, 50, 31, 0.03)'
          : isPassed
          ? 'rgba(47, 125, 79, 0.03)'
          : 'rgba(26, 36, 32, 0.02)',
        borderColor: isDark
          ? isFailed
            ? 'rgba(196, 50, 31, 0.35)'
            : isPassed
            ? 'rgba(47, 125, 79, 0.30)'
            : 'rgba(255, 255, 255, 0.08)'
          : isFailed
          ? 'rgba(196, 50, 31, 0.25)'
          : isPassed
          ? 'rgba(47, 125, 79, 0.22)'
          : 'rgba(26, 36, 32, 0.08)',
      }}
    >
      {/* Header: Title + Status Badge */}
      <div className="flex items-start justify-between gap-2 mb-2">
        <div className="flex items-start gap-2 min-w-0 flex-1">
          <FlaskConical className="w-3.5 h-3.5 text-blue-400 flex-shrink-0 mt-0.5" />
          <span className="text-xs font-semibold break-words leading-snug" style={{ color: isDark ? '#eceee8' : '#1a2420' }}>
            {testCase.title}
          </span>
        </div>

        <div className="flex items-center gap-2 flex-shrink-0">
          {runTest?.timeMs !== undefined && (
            <span className="text-[11px] font-mono flex items-center gap-1" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
              <Clock className="w-3 h-3" />
              <span>{runTest.timeMs}ms</span>
            </span>
          )}

          {isPassed && (
            <span
              className="px-2 py-0.5 rounded-full text-[10px] font-bold flex items-center gap-1"
              style={{
                background: isDark ? 'rgba(47, 125, 79,0.20)' : 'rgba(47, 125, 79,0.12)',
                color: isDark ? '#62c08a' : '#276b43',
                border: '1px solid rgba(47, 125, 79,0.40)',
              }}
            >
              <CheckCircle2 className="w-3 h-3 text-emerald-500" />
              <span>PASS</span>
            </span>
          )}

          {isFailed && (
            <span
              className="px-2 py-0.5 rounded-full text-[10px] font-bold flex items-center gap-1"
              style={{
                background: isDark ? 'rgba(196, 50, 31,0.20)' : 'rgba(196, 50, 31,0.12)',
                color: isDark ? '#f0705f' : '#b42318',
                border: '1px solid rgba(196, 50, 31,0.40)',
              }}
            >
              <AlertCircle className="w-3 h-3 text-rose-500" />
              <span>FAIL</span>
            </span>
          )}

          {!runTest && (
            <span
              className="px-2 py-0.5 rounded-full text-[10px] font-medium"
              style={{
                background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)',
                color: isDark ? '#9aa59d' : '#66716a',
                border: isDark ? '1px solid rgba(255,255,255,0.08)' : '1px solid rgba(26, 36, 32,0.08)',
              }}
            >
              Not Run
            </span>
          )}
        </div>
      </div>

      {/* Blue Erlang Call Pill with Copy Button */}
      <div
        className="flex items-start justify-between gap-2 px-2.5 py-1.5 rounded-lg mb-2 text-xs font-mono"
        style={{
          background: isDark ? 'rgba(58, 67, 62,0.12)' : 'rgba(58, 67, 62,0.06)',
          border: isDark ? '1px solid rgba(58, 67, 62,0.25)' : '1px solid rgba(58, 67, 62,0.18)',
        }}
      >
        <code className="break-all sm:break-words font-semibold select-text min-w-0" style={{ color: isDark ? '#c6ccc2' : '#3a433e' }}>
          {testCase.erlangCall}
        </code>
        <button
          onClick={handleCopy}
          className="flex items-center gap-1 px-1.5 py-0.5 rounded text-[10px] font-medium flex-shrink-0 transition-opacity hover:opacity-80"
          style={{
            background: copied
              ? (isDark ? 'rgba(47, 125, 79,0.20)' : 'rgba(47, 125, 79,0.15)')
              : (isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.06)'),
            color: copied ? (isDark ? '#62c08a' : '#276b43') : (isDark ? '#c6ccc2' : '#515b55'),
          }}
          title="Copy Erlang call expression"
        >
          {copied ? (
            <>
              <Check className="w-2.5 h-2.5 text-emerald-500" />
              <span>Copied</span>
            </>
          ) : (
            <>
              <Copy className="w-2.5 h-2.5" />
              <span>Copy</span>
            </>
          )}
        </button>
      </div>

      {/* Expected Output */}
      <div className="flex items-center gap-2 text-xs mb-1.5">
        <span className="font-medium" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>Expected:</span>
        <code className="font-mono font-semibold" style={{ color: '#2f7d4f' }}>{testCase.expectedOutput}</code>
      </div>

      {/* Embedded Term Diff on Failure */}
      {isFailed && (
        <div className="mt-2 mb-1.5">
          <ErlangTermDiffCard test={runTest} isDark={isDark} />
        </div>
      )}

      {/* Explanation */}
      {testCase.explanation && (
        <p className="text-xs mt-1 leading-relaxed font-normal" style={{ color: isDark ? '#9aa59d' : '#66716a' }}>
          {testCase.explanation}
        </p>
      )}
    </div>
  );
}

// ── Compilation Error Terminal Card ─────────────────────────────────────────
function CompilationErrorCard({
  stdout,
  diagnostics,
  onJumpTo,
  isDark,
}: {
  stdout: string;
  diagnostics?: Array<{ file: string; line: number; col: number; severity: string; message: string }>;
  onJumpTo: (line: number, col: number) => void;
  isDark: boolean;
}) {
  return (
    <div
      className="rounded-xl p-4 my-2 select-text border shadow-lg"
      style={{
        background: isDark ? 'rgba(196, 50, 31, 0.08)' : 'rgba(196, 50, 31, 0.05)',
        borderColor: isDark ? 'rgba(196, 50, 31, 0.40)' : 'rgba(196, 50, 31, 0.30)',
        userSelect: 'text',
      }}
    >
      <div className="flex items-center justify-between mb-3">
        <div className="flex items-center gap-2">
          <AlertCircle className="w-4 h-4 text-rose-500 shrink-0" />
          <span className="text-xs font-bold uppercase tracking-wider" style={{ color: '#c4321f' }}>
            Erlang Compiler Failure (erlc)
          </span>
        </div>
        <span
          className="text-xs px-2.5 py-0.5 rounded-full font-bold"
          style={{ background: 'rgba(196, 50, 31,0.2)', color: '#c4321f' }}
        >
          {diagnostics && diagnostics.length > 0 ? `${diagnostics.length} Error${diagnostics.length > 1 ? 's' : ''}` : 'Build Failed'}
        </span>
      </div>

      {/* Clickable jump-to-location buttons */}
      {diagnostics && diagnostics.length > 0 && (
        <div className="mb-3 flex flex-wrap gap-2">
          {diagnostics.map((diag, idx) => (
            <button
              key={idx}
              onClick={() => onJumpTo(diag.line, diag.col)}
              className="group flex flex-wrap items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-mono font-medium transition-all hover:scale-[1.01] active:scale-[0.98] text-left max-w-full"
              style={{
                background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)',
                border: isDark ? '1px solid rgba(196, 50, 31,0.35)' : '1px solid rgba(196, 50, 31,0.25)',
                color: isDark ? '#f4a294' : '#b42318',
              }}
              title={`Click to jump to line ${diag.line}, col ${diag.col} in editor`}
            >
              <ArrowRight className="w-3.5 h-3.5 text-red-400 group-hover:translate-x-0.5 transition-transform shrink-0" />
              <span className="font-semibold underline decoration-dotted shrink-0">
                {diag.file || 'module'}:{diag.line}:{diag.col}
              </span>
              <span className="opacity-85 break-words leading-snug min-w-0">{diag.message}</span>
            </button>
          ))}
        </div>
      )}

      {/* Monospace terminal output matching c(module). with caret indicators */}
      <div
        className="rounded-lg p-3 font-mono text-xs overflow-x-auto select-text leading-relaxed"
        style={{
          background: isDark ? '#05070B' : '#1a2420',
          color: '#dde1d9',
          border: '1px solid rgba(255,255,255,0.1)',
          userSelect: 'text',
          WebkitUserSelect: 'text',
        }}
      >
        <div className="text-gray-400 text-xs mb-1.5 select-none border-b border-gray-800 pb-1 flex items-center justify-between">
          <span className="flex items-center gap-1.5">
            <span className="w-2 h-2 rounded-full bg-red-500 inline-block" />
            <span>BEAM Native Output (Select &amp; Ctrl+C to copy)</span>
          </span>
          <span className="text-[10px] text-gray-500 font-mono">erlc / c(module)</span>
        </div>
        <pre className="whitespace-pre select-text font-mono text-xs" style={{ userSelect: 'text' }}>
          {stdout || 'Compilation failed with no compiler stdout.'}
        </pre>
      </div>
    </div>
  );
}

// ── Compilation Warning Terminal Card ─────────────────────────────────────────
function CompilationWarningCard({
  stdout,
  diagnostics,
  onJumpTo,
  isDark,
}: {
  stdout: string;
  diagnostics?: Array<{ file: string; line: number; col: number; severity: string; message: string }>;
  onJumpTo: (line: number, col: number) => void;
  isDark: boolean;
}) {
  const warnings = (diagnostics || []).filter((d) => d.severity === 'warning');
  if (warnings.length === 0) return null;

  return (
    <div
      className="rounded-xl p-4 my-2 select-text border shadow-lg"
      style={{
        background: isDark ? 'rgba(169, 5, 51, 0.08)' : 'rgba(169, 5, 51, 0.05)',
        borderColor: isDark ? 'rgba(169, 5, 51, 0.40)' : 'rgba(169, 5, 51, 0.30)',
        userSelect: 'text',
      }}
    >
      <div className="flex items-center justify-between mb-2">
        <div className="flex items-center gap-2">
          <AlertTriangle className="w-4 h-4 text-amber-500 shrink-0" />
          <span className="text-xs font-bold uppercase tracking-wider" style={{ color: '#a90533' }}>
            Compiler Warning (erlc -Wall)
          </span>
        </div>
        <span
          className="text-xs px-2.5 py-0.5 rounded-full font-bold"
          style={{ background: 'rgba(169, 5, 51,0.2)', color: '#a90533' }}
        >
          {warnings.length} Warning{warnings.length > 1 ? 's' : ''}
        </span>
      </div>

      <p className="text-xs mb-3 leading-relaxed" style={{ color: isDark ? '#f0c2cf' : '#55031a' }}>
        Tolerated on <strong>Run</strong> for iterative drafting, but will fail verification on <strong>Submit</strong>. In Erlang/OTP, prefix unused variables with an underscore (e.g. <code>_Var</code>) or use anonymous <code>_</code>.
      </p>

      {/* Clickable jump-to-location buttons */}
      <div className="flex flex-wrap gap-2">
        {warnings.map((diag, idx) => (
          <button
            key={idx}
            onClick={() => onJumpTo(diag.line, diag.col)}
            className="group flex flex-wrap items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-xs font-mono font-medium transition-all hover:scale-[1.01] active:scale-[0.98] text-left max-w-full"
            style={{
              background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)',
              border: isDark ? '1px solid rgba(169, 5, 51,0.35)' : '1px solid rgba(169, 5, 51,0.25)',
              color: isDark ? '#ee9bb1' : '#6e0321',
            }}
            title={`Click to jump to line ${diag.line}, col ${diag.col} in editor`}
          >
            <ArrowRight className="w-3.5 h-3.5 text-amber-400 group-hover:translate-x-0.5 transition-transform shrink-0" />
            <span className="font-semibold underline decoration-dotted shrink-0">
              {diag.file || 'module'}:{diag.line}:{diag.col}
            </span>
            <span className="opacity-85 break-words leading-snug min-w-0">{diag.message}</span>
          </button>
        ))}
      </div>
    </div>
  );
}

// ── AST Rules Card ────────────────────────────────────────────────────────────
function AstRulesCard({ rules, isDark }: { rules: AstRuleSpec; isDark: boolean }) {
  return (
    <div className="rounded-xl p-4 my-3"
      style={{
        background: isDark ? 'rgba(169, 5, 51,0.08)' : 'rgba(169, 5, 51,0.06)',
        border: '1.5px solid rgba(169, 5, 51,0.25)',
      }}>
      <div className="flex items-center gap-2 mb-3">
        <AlertTriangle className="w-4 h-4 text-amber-500 flex-shrink-0" />
        <span className="text-sm font-bold" style={{ color: isDark ? '#ee9bb1' : '#6e0321' }}>
          Strict Rules & Verification Constraints
        </span>
      </div>
      <div className="space-y-2 text-sm">
        {rules.requireTailRecursion && rules.requireTailRecursion.length > 0 && (
          <div>
            <span className="font-bold text-xs uppercase tracking-wide"
              style={{ color: isDark ? '#c6ccc2' : '#1a2420' }}>Must be tail-recursive:</span>
            <div className="flex flex-wrap gap-1.5 mt-1">
              {rules.requireTailRecursion.map((f) => (
                <code key={f} className="px-2 py-0.5 rounded-md text-xs font-mono font-semibold"
                  style={{
                    background: isDark ? 'rgba(47, 125, 79,0.18)' : 'rgba(47, 125, 79,0.15)',
                    color: isDark ? '#62c08a' : '#20573a',
                    border: isDark ? '1px solid rgba(47, 125, 79,0.30)' : '1px solid rgba(47, 125, 79,0.35)',
                  }}>{f}</code>
              ))}
            </div>
          </div>
        )}
        {rules.forbiddenCalls && rules.forbiddenCalls.length > 0 && (
          <div>
            <span className="font-bold text-xs uppercase tracking-wide"
              style={{ color: isDark ? '#c6ccc2' : '#1a2420' }}>Forbidden calls:</span>
            <div className="flex flex-wrap gap-1.5 mt-1">
              {rules.forbiddenCalls.map((f) => (
                <code key={f} className="px-2 py-0.5 rounded-md text-xs font-mono font-semibold"
                  style={{
                    background: isDark ? 'rgba(196, 50, 31,0.18)' : 'rgba(196, 50, 31,0.12)',
                    color: isDark ? '#f0705f' : '#912018',
                    border: isDark ? '1px solid rgba(196, 50, 31,0.30)' : '1px solid rgba(196, 50, 31,0.25)',
                  }}>{f}</code>
              ))}
            </div>
          </div>
        )}
        {rules.forbiddenConstructs && rules.forbiddenConstructs.length > 0 && (
          <div>
            <span className="font-bold text-xs uppercase tracking-wide"
              style={{ color: isDark ? '#c6ccc2' : '#1a2420' }}>Forbidden constructs:</span>
            <div className="flex flex-wrap gap-1.5 mt-1">
              {rules.forbiddenConstructs.map((c) => (
                <code key={c} className="px-2 py-0.5 rounded-md text-xs font-mono font-semibold"
                  style={{
                    background: isDark ? 'rgba(196, 50, 31,0.18)' : 'rgba(196, 50, 31,0.12)',
                    color: isDark ? '#f0705f' : '#912018',
                    border: isDark ? '1px solid rgba(196, 50, 31,0.30)' : '1px solid rgba(196, 50, 31,0.25)',
                  }}>{c}</code>
              ))}
            </div>
          </div>
        )}
      </div>
      <p className="text-xs mt-3" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
        These rules are verified by <code className="font-mono">bf_ast_verifier:verify_rules/3</code> on every <strong>Submit</strong>.
      </p>
    </div>
  );
}

// ── Verification Stage Row ────────────────────────────────────────────────────
function StageRow({ stage, isDark }: { stage: any; isDark: boolean }) {
  const statusColors = {
    pending: isDark ? '#66716a' : '#9aa59d',
    running: '#3a433e',
    passed: '#2f7d4f',
    failed: '#c4321f',
  } as const;
  const statusIcons = {
    pending: <div className="w-3.5 h-3.5 rounded-full border-2" style={{ borderColor: statusColors.pending }} />,
    running: <div className="stage-spinner w-3.5 h-3.5 rounded-full border-2 border-t-transparent" style={{ borderColor: '#3a433e' }} />,
    passed: <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500" />,
    failed: <AlertCircle className="w-3.5 h-3.5 text-rose-500" />,
  } as const;

  return (
    <div className={`flex items-start gap-3 p-3 rounded-xl mb-2 transition-all duration-300 ${stage.status === 'running' ? 'ring-1 ring-blue-400/30' : ''}`}
      style={{
        background: stage.status === 'running'
          ? 'rgba(58, 67, 62,0.08)'
          : stage.status === 'passed'
          ? 'rgba(47, 125, 79,0.06)'
          : stage.status === 'failed'
          ? 'rgba(196, 50, 31,0.06)'
          : (isDark ? 'rgba(255,255,255,0.03)' : 'rgba(26, 36, 32,0.02)'),
        border: `1px solid ${stage.status === 'running' ? 'rgba(58, 67, 62,0.20)' : stage.status === 'passed' ? 'rgba(47, 125, 79,0.20)' : stage.status === 'failed' ? 'rgba(196, 50, 31,0.20)' : (isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)')}`,
      }}>
      <div className="mt-0.5 flex-shrink-0">{statusIcons[stage.status as keyof typeof statusIcons]}</div>
      <div className="flex-1 min-w-0">
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-semibold" style={{ color: statusColors[stage.status as keyof typeof statusColors] }}>
            {stage.title}
          </span>
          {stage.timeMs && (
            <span className="text-xs flex-shrink-0" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
              {stage.timeMs}ms
            </span>
          )}
        </div>
        {stage.assertionDetails && (
          <div
            className="text-xs mt-1.5 p-2 rounded-lg leading-relaxed font-mono select-text whitespace-pre-wrap break-words"
            style={{
              background: stage.status === 'failed' ? (isDark ? 'rgba(0,0,0,0.30)' : 'rgba(196, 50, 31,0.06)') : 'transparent',
              border: stage.status === 'failed' ? (isDark ? '1px solid rgba(196, 50, 31,0.25)' : '1px solid rgba(196, 50, 31,0.15)') : 'none',
              color: stage.status === 'failed' ? (isDark ? '#f4a294' : '#b42318') : (isDark ? '#9aa59d' : '#515b55'),
              userSelect: 'text',
              WebkitUserSelect: 'text',
            }}
          >
            {stage.assertionDetails}
          </div>
        )}
      </div>
    </div>
  );
}

// ── MAIN: LessonSplitView ─────────────────────────────────────────────────────
export interface LessonSplitViewProps {
  lesson: LessonContent;
}

export function LessonSplitView({ lesson }: LessonSplitViewProps) {
  const {
    theme,
    files: storeFiles, activeFilePath: storeActiveFilePath, openTabPaths,
    updateFileContent, openFile, resetWorkspace,
    runCode, isRunning, runResult: rawRunResult, beamFootprint,
    runVerificationSuite, isVerifying, verificationStages: rawVerificationStages,
    isBackendOnline, checkBackendHealth,
    devModeUnlockedAll,
    isSolutionVisible, setSolutionVisible,
    loadSolutionForActiveExercise,
    completedLevelIds,
    unlockedSolutionLessonIds,
    unlockSolutionForLesson,
    submissions,
    isLoadingSubmissions,
    activeSubmissionDetail,
    setActiveSubmissionDetail,
    restoreSubmissionToEditor,
    resetCurrentExerciseToStarter,
    canUndoRestore,
    undoRestore,
    clearUndoRestore,
    activeExerciseId,
    switchExercise,
    currentUser,
    setIsAuthModalOpen,
    editorWordWrap,
  } = useWorkspaceStore();

  const router = useRouter();
  const isDark = theme === 'dark';

  // Component-local drawer and tab state: guaranteed 100% fresh, closed, and isolated per lecture
  const [isLessonOutputOpen, setLessonOutputOpen] = useState(false);
  const [lessonOutputTab, setLessonOutputTab] = useState<'test_results' | 'console' | 'verification' | 'solution'>('test_results');
  const [isPrereqModalOpen, setIsPrereqModalOpen] = useState(false);

  // Strictly scope runResult and verificationStages to this lesson
  const runResult = (rawRunResult && rawRunResult.exerciseId === lesson.id) ? rawRunResult : null;
  const verificationStages = (activeExerciseId === lesson.id) ? rawVerificationStages : [];

  // Automatically reveal drawer when run or verification begins for this lesson
  useEffect(() => {
    if (isVerifying && activeExerciseId === lesson.id) {
      setLessonOutputOpen(true);
      setLessonOutputTab('verification');
    }
  }, [isVerifying, activeExerciseId, lesson.id]);

  useEffect(() => {
    if (isRunning && activeExerciseId === lesson.id) {
      setLessonOutputOpen(true);
      setLessonOutputTab('test_results');
    }
  }, [isRunning, activeExerciseId, lesson.id]);

  // Initial files derived from user draft, accepted solution, or lesson starter templates
  const files = React.useMemo(() => {
    if (activeExerciseId === lesson.id && storeFiles.length > 0) {
      return storeFiles;
    }
    const uid = currentUser?.id || (typeof window !== 'undefined' ? localStorage.getItem('bf_current_user_id') || 'user_alpha' : 'user_alpha');
    const userDraft = loadUserDraft(uid, lesson.id);
    if (userDraft && userDraft.length > 0) {
      return userDraft;
    }
    if (typeof window !== 'undefined') {
      try {
        const acceptedRaw = localStorage.getItem(`beamforge_accepted_${uid}_${lesson.id}`);
        if (acceptedRaw) {
          const acceptedMap = JSON.parse(acceptedRaw);
          let baseFiles = lesson.files && lesson.files.length > 0 ? [...lesson.files] : [];
          if (baseFiles.length === 0 && (lesson.starterCode || lesson.solutionCode)) {
            const modMatch = (lesson.starterCode || lesson.solutionCode || '').match(/-module\s*\(\s*([a-zA-Z0-9_]+)\s*\)\s*\./);
            const modName = modMatch ? modMatch[1] : lesson.id.replace(/[^a-zA-Z0-9_]/g, '_');
            const fileName = `${modName}.erl`;
            baseFiles = [{ path: `src/${fileName}`, name: fileName, content: lesson.starterCode || '' }];
          }
          return baseFiles.map((f) => ({
            ...f,
            content: acceptedMap[f.path] || f.content,
          }));
        }
      } catch {}
    }

    let lessonFiles = lesson.files && lesson.files.length > 0 ? [...lesson.files] : [];
    if (lessonFiles.length === 0 && (lesson.starterCode || lesson.solutionCode)) {
      const modMatch = (lesson.starterCode || lesson.solutionCode || '').match(/-module\s*\(\s*([a-zA-Z0-9_]+)\s*\)\s*\./);
      const modName = modMatch ? modMatch[1] : lesson.id.replace(/[^a-zA-Z0-9_]/g, '_');
      const fileName = `${modName}.erl`;
      lessonFiles = [{ path: `src/${fileName}`, name: fileName, content: lesson.starterCode || '' }];
    }
    return lessonFiles;
  }, [lesson, activeExerciseId, storeFiles, currentUser]);

  const activeFilePath = React.useMemo(() => {
    if (activeExerciseId === lesson.id && storeActiveFilePath && files.some((f) => f.path === storeActiveFilePath)) {
      return storeActiveFilePath;
    }
    return files[0]?.path || '';
  }, [activeExerciseId, lesson.id, storeActiveFilePath, files]);

  const activeFile = files.find((f) => f.path === activeFilePath) || files[0];
  const [editorMounted, setEditorMounted] = useState(false);
  const monacoRef = useRef<any>(null);
  const [mobileTab, setMobileTab] = useState<'guide' | 'code' | 'results'>('guide');
  const [leftTab, setLeftTab] = useState<'guide' | 'submissions'>('guide');
  const [isEditorMaximized, setIsEditorMaximized] = useState(false);

  // Allow ESC key to exit maximized editor mode
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && isEditorMaximized) {
        setIsEditorMaximized(false);
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isEditorMaximized]);

  // Reset active submission inspection when switching lessons
  useEffect(() => {
    setActiveSubmissionDetail(null);
  }, [lesson.id, setActiveSubmissionDetail]);

  const [isColdBooting, setIsColdBooting] = useState(false);

  // Render Cold-Start Notification (detects when cloud container is waking up)
  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | null = null;
    if (isVerifying || isRunning) {
      timer = setTimeout(() => {
        setIsColdBooting(true);
      }, 3500);
    } else {
      setIsColdBooting(false);
    }
    return () => {
      if (timer) clearTimeout(timer);
    };
  }, [isVerifying, isRunning]);

  // Confirmation Modals
  const [isResetModalOpen, setIsResetModalOpen] = useState(false);
  const [isUnlockModalOpen, setIsUnlockModalOpen] = useState(false);

  // Strict Sequential Progression check: is this lesson unlocked?
  const accessResult = React.useMemo(() => {
    return checkLessonAccessById(lesson.id, completedLevelIds, devModeUnlockedAll);
  }, [lesson.id, completedLevelIds, devModeUnlockedAll]);
  const isLessonUnlocked = accessResult.isUnlocked;

  // Solution access: Free and immediate if already solved, otherwise gated via Option B modal
  // Fallbacks to currentUser and user-scoped localStorage ensure refreshes/reloads never ask to forfeit XP for already solved lessons
  const isSolved = React.useMemo(() => {
    if ((completedLevelIds || []).includes(lesson.id)) return true;
    if ((currentUser?.completedLevelIds || []).includes(lesson.id)) return true;
    if (typeof window !== 'undefined') {
      try {
        const uid = currentUser?.id || localStorage.getItem('bf_current_user_id') || 'user_alpha';
        if (localStorage.getItem(`beamforge_completed_${uid}_${lesson.id}`) === 'true') return true;
        if (localStorage.getItem(`beamforge_accepted_${uid}_${lesson.id}`)) return true;
        const cached = localStorage.getItem(`beamforge_user_${uid}`);
        if (cached) {
          const u = JSON.parse(cached);
          if (u.completedLevelIds?.includes(lesson.id)) return true;
        }
      } catch {}
    }
    return false;
  }, [completedLevelIds, currentUser, lesson.id]);

  const isUnlocked = React.useMemo(() => {
    if (isSolved) return true;
    if ((unlockedSolutionLessonIds || []).includes(lesson.id)) return true;
    if ((currentUser?.unlockedSolutionLessonIds || []).includes(lesson.id)) return true;
    if (typeof window !== 'undefined') {
      try {
        const uid = currentUser?.id || localStorage.getItem('bf_current_user_id') || 'user_alpha';
        const cached = localStorage.getItem(`beamforge_user_${uid}`);
        if (cached) {
          const u = JSON.parse(cached);
          if (u.unlockedSolutionLessonIds?.includes(lesson.id)) return true;
        }
      } catch {}
    }
    return false;
  }, [isSolved, unlockedSolutionLessonIds, currentUser, lesson.id]);

  const handleRunCode = () => {
    setLessonOutputOpen(true);
    setLessonOutputTab('test_results');
    if (activeExerciseId !== lesson.id) {
      switchExercise(lesson.id);
    }
    const fileMap: Record<string, string> = {};
    files.forEach((f) => { fileMap[f.path] = f.content; });
    runCode(false, lesson.id, fileMap);
  };

  const handleRunVerification = () => {
    setLessonOutputOpen(true);
    setLessonOutputTab('verification');
    if (activeExerciseId !== lesson.id) {
      switchExercise(lesson.id);
    }
    const fileMap: Record<string, string> = {};
    files.forEach((f) => { fileMap[f.path] = f.content; });
    runVerificationSuite(lesson.id, fileMap);
  };

  const handleLoadAndRunSolution = () => {
    setLessonOutputOpen(true);
    setLessonOutputTab('test_results');
    if (typeof window !== 'undefined' && window.innerWidth < 768) {
      setMobileTab('results');
    }
    if (activeExerciseId !== lesson.id) {
      switchExercise(lesson.id);
    }
    loadSolutionForActiveExercise();
    const updatedFiles = useWorkspaceStore.getState().files;
    const fileMap: Record<string, string> = {};
    updatedFiles.forEach((f) => { fileMap[f.path] = f.content; });
    runCode(false, lesson.id, fileMap);
  };

  const insertTokenAtCursor = (token: string) => {
    if (monacoRef.current?.editor) {
      const editor = monacoRef.current.editor;
      const selection = editor.getSelection();
      if (selection) {
        editor.executeEdits('beamforge-mobile-toolbar', [
          {
            range: selection,
            text: token,
            forceMoveMarkers: true,
          },
        ]);
      } else {
        editor.trigger('keyboard', 'type', { text: token });
      }
      editor.focus();
    }
  };

  // Verify Go Orchestrator backend health once on initial mount (no aggressive polling)
  useEffect(() => {
    checkBackendHealth();
  }, [checkBackendHealth]);

  // Click-to-jump navigation: Reveal and place cursor at line/column in Monaco editor
  const jumpToPosition = (line: number, col: number) => {
    if (monacoRef.current?.editor) {
      const editor = monacoRef.current.editor;
      editor.revealPositionInCenter({ lineNumber: line, column: col });
      editor.setPosition({ lineNumber: line, column: col });
      editor.focus();
    }
  };

  // Real-time debounced linter (850ms) calling native BEAM /api/v1/lint
  const lintTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const lintAbortRef = useRef<AbortController | null>(null);
  const lintSessionIdRef = useRef<string>(`lint-${Math.random().toString(36).slice(2, 8)}`);

  const runLint = (code: string, filepath: string) => {
    if (lintTimeoutRef.current) {
      clearTimeout(lintTimeoutRef.current);
    }
    if (lintAbortRef.current) {
      lintAbortRef.current.abort();
      lintAbortRef.current = null;
    }
    lintTimeoutRef.current = setTimeout(async () => {
      if (!monacoRef.current?.editor || !monacoRef.current?.monaco) return;
      const { editor, monaco } = monacoRef.current;
      const model = editor.getModel();
      if (!model) return;

      const controller = new AbortController();
      lintAbortRef.current = controller;

      try {
        const res = await fetch(`${getOrchestratorHttpUrl()}/api/v1/lint`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          signal: controller.signal,
          body: JSON.stringify({
            code,
            filename: filepath || 'src/module.erl',
            session_id: lintSessionIdRef.current,
          }),
        });
        if (res.ok) {
          const data = await res.json();
          const diags: Array<{ line: number; col: number; severity: string; message: string }> = data.diagnostics || [];
          const markers = diags.map((d) => {
            const lineMax = model.getLineMaxColumn ? model.getLineMaxColumn(d.line) : d.col + 10;
            const startCol = Math.min(Math.max(d.col, 1), lineMax);
            return {
              severity: d.severity === 'warning' ? monaco.MarkerSeverity.Warning : monaco.MarkerSeverity.Error,
              startLineNumber: d.line,
              startColumn: startCol,
              endLineNumber: d.line,
              endColumn: lineMax,
              message: d.message,
            };
          });
          monaco.editor.setModelMarkers(model, 'erlang-linter', markers);
        }
      } catch {
        // Silently ignore during offline or live typing
      }
    }, 850);
  };

  useEffect(() => {
    return () => {
      if (lintTimeoutRef.current) {
        clearTimeout(lintTimeoutRef.current);
      }
      if (lintAbortRef.current) {
        lintAbortRef.current.abort();
      }
    };
  }, []);

  useEffect(() => {
    setEditorMounted(true);
  }, []);

  useEffect(() => {
    if (monacoRef.current?.monaco) {
      monacoRef.current.monaco.editor.setTheme(isDark ? 'beamforge-dark' : 'beamforge-light');
    }
  }, [isDark]);

  useEffect(() => {
    if (monacoRef.current?.monaco && monacoRef.current?.editor) {
      const model = monacoRef.current.editor.getModel();
      if (model) {
        monacoRef.current.monaco.editor.setModelLanguage(model, 'erlang');
      }
    }
    if (activeFile?.content) {
      runLint(activeFile.content, activeFile.path);
    }
  }, [activeFilePath]);

  // Synchronize markers whenever runResult changes
  useEffect(() => {
    if (!monacoRef.current?.editor || !monacoRef.current?.monaco) return;
    const { editor, monaco } = monacoRef.current;
    const model = editor.getModel();
    if (!model) return;

    if (runResult && runResult.diagnostics && runResult.diagnostics.length > 0) {
      const markers = runResult.diagnostics.map((d) => {
        const lineMax = model.getLineMaxColumn ? model.getLineMaxColumn(d.line) : d.col + 10;
        const startCol = Math.min(Math.max(d.col, 1), lineMax);
        return {
          severity: d.severity === 'warning' ? monaco.MarkerSeverity.Warning : monaco.MarkerSeverity.Error,
          startLineNumber: d.line,
          startColumn: startCol,
          endLineNumber: d.line,
          endColumn: lineMax,
          message: d.message,
        };
      });
      monaco.editor.setModelMarkers(model, 'erlang-linter', markers);
    } else if (runResult) {
      monaco.editor.setModelMarkers(model, 'erlang-linter', []);
    }
  }, [runResult]);

  const [isDrawerExpanded, setIsDrawerExpanded] = useState(false);
  const outputDrawerHeight = isLessonOutputOpen ? (isDrawerExpanded ? 580 : 340) : 44;

  return (
    <div
      className="flex flex-col md:flex-row w-full overflow-hidden"
      style={{ height: 'calc(100dvh - 3.5rem)', marginTop: '3.5rem' }}
    >
      {/* ── MOBILE SEGMENTED VIEW SWITCHER (< md) ── */}
      <div
        className="flex md:hidden items-center justify-between px-3 py-1.5 border-b flex-shrink-0"
        style={{
          background: isDark ? 'rgba(26, 36, 32,0.65)' : 'rgba(255,255,255,0.75)',
          borderColor: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.06)',
        }}
      >
        <div className="flex items-center gap-1.5 w-full">
          <button
            id="mobile-tab-guide"
            onClick={() => setMobileTab('guide')}
            className="flex-1 flex items-center justify-center gap-1.5 py-1.5 rounded-lg text-xs font-bold transition-all"
            style={{
              background: mobileTab === 'guide'
                ? (isDark ? 'rgba(102, 113, 106,0.30)' : 'rgba(102, 113, 106,0.15)')
                : 'transparent',
              color: mobileTab === 'guide' ? '#9aa59d' : (isDark ? '#9aa59d' : '#66716a'),
            }}
          >
            <BookOpen className="w-3.5 h-3.5" />
            <span>Guide</span>
          </button>

          <button
            id="mobile-tab-code"
            onClick={() => setMobileTab('code')}
            className="flex-1 flex items-center justify-center gap-1.5 py-1.5 rounded-lg text-xs font-bold transition-all"
            style={{
              background: mobileTab === 'code'
                ? (isDark ? 'rgba(58, 67, 62,0.25)' : 'rgba(58, 67, 62,0.12)')
                : 'transparent',
              color: mobileTab === 'code' ? (isDark ? '#9aa59d' : '#3a433e') : (isDark ? '#9aa59d' : '#66716a'),
            }}
          >
            <Code2 className="w-3.5 h-3.5" />
            <span>Code</span>
          </button>

          <button
            id="mobile-tab-results"
            onClick={() => {
              setMobileTab('results');
              setLessonOutputOpen(true);
            }}
            className="flex-1 flex items-center justify-center gap-1.5 py-1.5 rounded-lg text-xs font-bold transition-all"
            style={{
              background: mobileTab === 'results'
                ? (isDark ? 'rgba(47, 125, 79,0.25)' : 'rgba(47, 125, 79,0.12)')
                : 'transparent',
              color: mobileTab === 'results' ? '#62c08a' : (isDark ? '#9aa59d' : '#66716a'),
            }}
          >
            <FlaskConical className="w-3.5 h-3.5" />
            <span>Results</span>
            {runResult?.visibleTests && runResult.visibleTests.length > 0 && (
              <span
                className="w-2 h-2 rounded-full inline-block ml-0.5"
                style={{
                  background: runResult.visibleTests.every((t) => t.passed) ? '#2f7d4f' : '#c4321f',
                }}
              />
            )}
          </button>
        </div>
      </div>

      {/* ════════════════════════════════════════════════════════════════════
          LEFT PANE — Interactive Textbook, Doc Cards & Assignment Spec
          ════════════════════════════════════════════════════════════════════ */}
      <div
        key={`left-pane-${lesson.id}`}
        className={`${mobileTab === 'guide' ? 'w-full flex' : 'hidden md:flex'} md:w-1/2 flex-col h-full min-h-0 border-r overflow-hidden glass-specular-rim`}
        style={{
          background: isDark ? 'rgba(26, 36, 32, 0.40)' : 'rgba(255, 255, 255, 0.45)',
          borderColor: isDark ? 'rgba(255,255,255,0.12)' : 'rgba(26, 36, 32,0.08)',
          boxShadow: isDark
            ? 'inset 0 1px 0 0 rgba(255, 255, 255, 0.22), inset 0 -1px 0 0 rgba(0, 0, 0, 0.35)'
            : 'inset 0 1px 0 0 rgba(255, 255, 255, 0.90), inset 0 -1px 0 0 rgba(26, 36, 32, 0.05)',
        }}
      >
        {/* Left Header */}
        <div
          className="flex flex-wrap items-center justify-between gap-2 px-3.5 sm:px-5 py-2.5 sm:py-3 flex-shrink-0"
          style={{
            background: isDark ? 'rgba(26, 36, 32,0.45)' : 'rgba(246, 247, 243,0.70)',
            borderBottom: isDark ? '1px solid rgba(255,255,255,0.10)' : '1px solid rgba(26, 36, 32,0.08)',
          }}
        >
          <div className="flex flex-wrap items-center gap-1.5 sm:gap-2">
            <span className="text-xs px-2 py-0.5 rounded-md font-bold"
              style={{ background: 'rgba(102, 113, 106,0.18)', color: '#66716a' }}>
              CH{lesson.chapterNumber}·L{lesson.lessonNumber}
            </span>
            <span className="text-xs font-bold px-2 py-0.5 rounded-md flex items-center gap-1"
              style={{
                background: lesson.lessonType === 'incident_triage'
                  ? 'rgba(196, 50, 31,0.15)'
                  : lesson.lessonType === 'problem_set'
                  ? 'rgba(169, 5, 51,0.15)'
                  : lesson.lessonType === 'guided_demo'
                  ? 'rgba(58, 67, 62,0.12)'
                  : 'rgba(47, 125, 79,0.12)',
                color: lesson.lessonType === 'incident_triage'
                  ? '#c4321f'
                  : lesson.lessonType === 'problem_set'
                  ? '#a90533'
                  : lesson.lessonType === 'guided_demo'
                  ? '#3a433e'
                  : '#2f7d4f',
              }}>
              {lesson.lessonType === 'incident_triage' ? (
                <>
                  <AlertTriangle className="w-3 h-3 text-rose-500 animate-pulse" />
                  <span>Incident Triage</span>
                </>
              ) : lesson.lessonType === 'problem_set' ? (
                <>
                  <Trophy className="w-3 h-3" />
                  <span>Assignment</span>
                </>
              ) : lesson.lessonType === 'guided_demo' ? (
                <>
                  <Target className="w-3 h-3" />
                  <span>Guided Demo</span>
                </>
              ) : (
                <>
                  <BookOpen className="w-3 h-3" />
                  <span>Concept<span className="hidden md:inline"> &amp; Code</span></span>
                </>
              )}
            </span>
            <span className="text-xs px-2 py-0.5 rounded-md font-medium"
              style={{
                background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.05)',
                color: isDark ? '#c6ccc2' : '#515b55',
              }}>
              {lesson.difficulty}
            </span>
          </div>

          {/* Left Segmented Switcher: [ Guide ] vs [ Submissions (N) ] */}
          <div
            className="flex items-center p-0.5 rounded-lg border flex-shrink-0"
            style={{
              background: isDark ? 'rgba(26, 36, 32, 0.60)' : 'rgba(236, 238, 232, 0.90)',
              borderColor: isDark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(26, 36, 32, 0.08)',
            }}
          >
            <button
              id="left-tab-guide"
              onClick={() => setLeftTab('guide')}
              className="flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-bold transition-all cursor-pointer"
              style={{
                background: leftTab === 'guide'
                  ? (isDark ? 'rgba(255, 255, 255, 0.12)' : '#FFFFFF')
                  : 'transparent',
                color: leftTab === 'guide'
                  ? (isDark ? '#f6f7f3' : '#1a2420')
                  : (isDark ? '#9aa59d' : '#66716a'),
                boxShadow: leftTab === 'guide' && !isDark ? '0 1px 3px rgba(26, 36, 32,0.08)' : 'none',
              }}
              title="Guide"
            >
              <BookOpen className="w-3.5 h-3.5" />
              <span className="hidden sm:inline">Guide</span>
            </button>

            <button
              id="left-tab-submissions"
              onClick={() => setLeftTab('submissions')}
              className="flex items-center gap-1.5 px-2.5 py-1 rounded-md text-xs font-bold transition-all cursor-pointer"
              style={{
                background: leftTab === 'submissions'
                  ? (isDark ? 'rgba(255, 255, 255, 0.12)' : '#FFFFFF')
                  : 'transparent',
                color: leftTab === 'submissions'
                  ? (isDark ? '#f6f7f3' : '#1a2420')
                  : (isDark ? '#9aa59d' : '#66716a'),
                boxShadow: leftTab === 'submissions' && !isDark ? '0 1px 3px rgba(26, 36, 32,0.08)' : 'none',
              }}
              title="Submissions"
            >
              <History className="w-3.5 h-3.5" />
              <span className="hidden sm:inline">Submissions</span>
              {submissions.length > 0 && (
                <span
                  className="px-1.5 py-0.2 rounded-full text-[10px] font-mono font-bold"
                  style={{
                    background: isDark ? 'rgba(169, 5, 51, 0.25)' : 'rgba(169, 5, 51, 0.20)',
                    color: '#a90533',
                  }}
                >
                  {submissions.length}
                </span>
              )}
            </button>
          </div>
        </div>

        {/* Left Scrollable Content */}
        {leftTab === 'guide' ? (
          <div key={`guide-${lesson.id}`} className="flex-1 overflow-y-auto overflow-x-hidden break-words px-3.5 sm:px-5 py-3 sm:py-4">
            {/* Slot 0A: In-Pane Locked Lesson Alert Card */}
            {!isLessonUnlocked && accessResult.prerequisite && (
              <div
                id="in-pane-locked-lesson-banner"
                className="mb-4 p-3.5 sm:p-4 rounded-2xl border flex flex-col sm:flex-row items-start sm:items-center justify-between gap-3 shadow-md"
                style={{
                  background: isDark ? 'rgba(169, 5, 51, 0.12)' : 'rgba(248, 225, 231, 0.7)',
                  borderColor: isDark ? 'rgba(169, 5, 51, 0.35)' : 'rgba(169, 5, 51, 0.5)',
                }}
              >
                <div className="flex items-center gap-3">
                  <div className="w-8 h-8 rounded-xl bg-amber-500/20 border border-amber-500/40 flex items-center justify-center flex-shrink-0 text-amber-500">
                    <Lock className="w-4 h-4" />
                  </div>
                  <div>
                    <h4 className="text-xs font-bold uppercase tracking-wider text-amber-600 dark:text-amber-400">
                      Prerequisite Required
                    </h4>
                    <p className="text-xs text-slate-700 dark:text-slate-300">
                      {accessResult.prerequisite.message}
                    </p>
                  </div>
                </div>
                <button
                  onClick={() => {
                    if (accessResult.prerequisite?.type === 'auth_required') {
                      setIsAuthModalOpen(true);
                    } else if (accessResult.prerequisite?.prereqLessonId) {
                      router.push(`/learn/${accessResult.prerequisite.prereqLessonId}`);
                    }
                  }}
                  className="px-3.5 py-1.5 rounded-xl text-xs font-bold text-white shadow transition-all hover:scale-105 active:scale-95 flex items-center gap-1.5 flex-shrink-0 cursor-pointer"
                  style={{ background: '#a90533' }}
                >
                  <span>{accessResult.prerequisite?.type === 'auth_required' ? 'Sign In to Unlock' : 'Go to Prerequisite'}</span>
                  <ArrowRight className="w-3.5 h-3.5" />
                </button>
              </div>
            )}

            {/* Slot 0: Prominent Lesson Title */}
            <h1
              className="text-xl sm:text-2xl font-black tracking-tight mb-4 flex items-center gap-2"
              style={{ color: isDark ? '#f6f7f3' : '#121915' }}
            >
              {lesson.lessonType === 'incident_triage' && (
                <AlertTriangle className="w-5 h-5 text-rose-500 flex-shrink-0 animate-pulse" />
              )}
              <span>{lesson.title}</span>
            </h1>
            {/* Slot 1: Incident Alert Banner (only on incident_triage or when incidentAlert is defined) */}
            {lesson.incidentAlert && (
              <IncidentAlertBanner key={`alert-${lesson.id}-${lesson.incidentAlert.id || 'banner'}`} alert={lesson.incidentAlert} isDark={isDark} />
            )}

            {/* Slot 2: Concept Markdown */}
            <MarkdownRenderer key={`concept-${lesson.id}`} md={lesson.conceptMarkdown} isDark={isDark} />

            {/* Slot 3: Interactive Step-Diagram (Collapsible) */}
            {resolveVisualScene(lesson) && (
              <div key={`visual-wrap-${lesson.id}-${resolveVisualScene(lesson)!}`} className="mt-4">
                <BeamConceptVisualizer key={`visual-${lesson.id}-${resolveVisualScene(lesson)!}`} scene={resolveVisualScene(lesson)!} />
              </div>
            )}

            {/* Slot 4: OTP Doc Cards */}
            {lesson.otpDocCards.length > 0 && (
              <div className="mt-4">
                <div className="text-xs font-bold uppercase tracking-widest mb-2 flex items-center gap-1.5"
                  style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
                  <BookOpen className="w-3.5 h-3.5 text-blue-500" />
                  <span>Official Erlang Docs &amp; Function Reference</span>
                </div>
                {lesson.otpDocCards.map((card) => (
                  <OtpDocCard key={`doc-${lesson.id}-${card.module}:${card.functionName}`} card={card} isDark={isDark} />
                ))}
              </div>
            )}

            {/* Slot 5: Quick Mental Model Check (Collapsible) */}
            <MentalModelCheckCard
              key={`mental-${lesson.id}-${lesson.mentalModelCheck?.id || 'default'}`}
              check={lesson.mentalModelCheck}
              lessonId={lesson.id}
              chapterNumber={lesson.chapterNumber}
              lessonNumber={lesson.lessonNumber}
              title={lesson.title}
              isDark={isDark}
            />

            {/* Slot 6: Strict Rules & Verification Constraints Card */}
            {lesson.astRules && <AstRulesCard key={`ast-${lesson.id}`} rules={lesson.astRules} isDark={isDark} />}

            {/* Mobile Quick-Jump to Code Editor */}
            <div className="flex md:hidden pt-4 pb-2">
              <button
                onClick={() => setMobileTab('code')}
                className="w-full flex items-center justify-center gap-2 py-3 rounded-xl text-xs font-bold transition-all shadow-md active:scale-[0.99]"
                style={{
                  background: '#3a433e',
                  color: '#FFFFFF',
                }}
              >
                <Code2 className="w-4 h-4" />
                <span>Open Code Editor</span>
              </button>
            </div>

            <div className="h-8" />
          </div>
        ) : activeSubmissionDetail ? (
          <LessonSubmissionDetail
            key={`sub-detail-${activeSubmissionDetail.id}`}
            submission={activeSubmissionDetail}
            isDark={isDark}
            onBack={() => setActiveSubmissionDetail(null)}
            onRestore={(sub) => {
              restoreSubmissionToEditor(sub);
              if (typeof window !== 'undefined' && window.innerWidth < 768) {
                setMobileTab('code');
              }
            }}
          />
        ) : (
          <LessonSubmissionsList
            key={`sub-list-${lesson.id}`}
            submissions={submissions}
            isLoading={isLoadingSubmissions}
            isDark={isDark}
            onSelectSubmission={(sub) => setActiveSubmissionDetail(sub)}
          />
        )}
      </div>

      {/* ════════════════════════════════════════════════════════════════════
          RIGHT PANE — Code Editor, Action Bar & Output Drawer (Responsive)
          ════════════════════════════════════════════════════════════════════ */}
      <div
        key={`right-pane-${lesson.id}`}
        className={isEditorMaximized
          ? 'fixed inset-0 z-[60] flex flex-col w-full h-full'
          : `${mobileTab === 'code' ? 'w-full flex' : 'hidden md:flex'} md:w-1/2 flex-col flex-1 min-h-0 overflow-hidden relative`}
        style={{ background: isDark ? '#121915' : '#FFFFFF' }}
      >

        {/* File Tabs Header */}
        <div
          className="flex items-center justify-between px-3 flex-shrink-0"
          style={{
            background: isDark ? 'rgba(26, 36, 32,0.45)' : 'rgba(246, 247, 243,0.70)',
            borderBottom: isDark ? '1px solid rgba(255,255,255,0.10)' : '1px solid rgba(26, 36, 32,0.08)',
            height: '44px',
          }}
        >
          {/* Tabs */}
          <div className="flex items-center gap-1 overflow-x-auto flex-1">
            {openTabPaths.map((path) => {
              const file = files.find((f) => f.path === path);
              if (!file) return null;
              const isActive = path === activeFilePath;
              return (
                <button
                  key={path}
                  id={`file-tab-${file.name}`}
                  onClick={() => openFile(path)}
                  className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold whitespace-nowrap transition-all duration-200"
                  style={{
                    background: isActive
                      ? (isDark ? 'rgba(255,255,255,0.12)' : '#FFFFFF')
                      : 'transparent',
                    color: isActive ? (isDark ? '#f6f7f3' : '#121915') : (isDark ? '#9aa59d' : '#515b55'),
                    boxShadow: isActive && !isDark ? '0 1px 3px rgba(26, 36, 32,0.08)' : 'none',
                  }}
                >
                  <span className="w-2 h-2 rounded-full"
                    style={{ background: '#a90533', opacity: file.isModified ? 1 : 0 }} />
                  {file.name}
                </button>
              );
            })}
          </div>

          {/* Action Tools: Reset & Maximize / Zen Focus Toggle */}
          <div className="flex items-center gap-1.5 ml-2 flex-shrink-0">
            <button
              id="reset-template-btn"
              onClick={() => setIsResetModalOpen(true)}
              className="px-2.5 py-1 rounded-lg text-xs font-semibold flex items-center gap-1.5 flex-shrink-0 transition-all duration-200 cursor-pointer"
              style={{
                background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)',
                color: isDark ? '#c6ccc2' : '#3a433e',
                border: isDark ? '1px solid rgba(255,255,255,0.08)' : '1px solid rgba(26, 36, 32,0.08)',
              }}
              title="Reset code to original starter template"
            >
              <RotateCcw className="w-3 h-3" />
              <span className="hidden sm:inline">Reset</span>
            </button>

            <button
              id="toggle-editor-maximize-btn"
              onClick={() => setIsEditorMaximized(!isEditorMaximized)}
              className="px-2.5 py-1 rounded-lg text-xs font-semibold flex items-center gap-1.5 flex-shrink-0 transition-all duration-200 cursor-pointer"
              style={{
                background: isEditorMaximized
                  ? (isDark ? 'rgba(169, 5, 51, 0.25)' : 'rgba(169, 5, 51, 0.20)')
                  : (isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)'),
                color: isEditorMaximized ? '#a90533' : (isDark ? '#c6ccc2' : '#3a433e'),
                border: isEditorMaximized
                  ? '1px solid rgba(169, 5, 51, 0.40)'
                  : (isDark ? '1px solid rgba(255,255,255,0.08)' : '1px solid rgba(26, 36, 32,0.08)'),
              }}
              title={isEditorMaximized ? 'Minimize Editor (Exit Zen Mode) [Esc]' : 'Maximize Editor (Zen Mode)'}
            >
              {isEditorMaximized ? (
                <>
                  <Minimize2 className="w-3.5 h-3.5" />
                  <span className="hidden sm:inline">Minimize</span>
                </>
              ) : (
                <>
                  <Maximize2 className="w-3.5 h-3.5" />
                  <span className="hidden sm:inline">Maximize</span>
                </>
              )}
            </button>
          </div>
        </div>

        {/* Undo Restore Notification Banner */}
        {canUndoRestore && (
          <div
            id="undo-restore-banner"
            className="flex items-center justify-between px-3.5 py-2 border-b animate-fade-in flex-shrink-0"
            style={{
              background: isDark ? 'rgba(169, 5, 51, 0.12)' : 'rgba(169, 5, 51, 0.08)',
              borderColor: isDark ? 'rgba(169, 5, 51, 0.25)' : 'rgba(169, 5, 51, 0.20)',
            }}
          >
            <div className="flex items-center gap-2 text-xs font-medium" style={{ color: isDark ? '#f0c2cf' : '#6e0321' }}>
              <RotateCcw className="w-3.5 h-3.5 text-amber-500" />
              <span>Restored snapshot from past submission.</span>
            </div>
            <div className="flex items-center gap-2">
              <button
                id="undo-restore-btn"
                onClick={undoRestore}
                className="flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-bold transition-all cursor-pointer"
                style={{
                  background: '#a90533',
                  color: '#FFFFFF',
                  boxShadow: '0 2px 6px rgba(169, 5, 51, 0.25)',
                }}
              >
                <Undo2 className="w-3 h-3" />
                <span>Undo Restore</span>
              </button>
              <button
                id="dismiss-undo-restore-btn"
                onClick={clearUndoRestore}
                className="p-1 rounded-lg text-slate-400 hover:text-slate-200 transition-colors cursor-pointer"
                style={{ background: isDark ? 'rgba(255, 255, 255, 0.05)' : 'rgba(26, 36, 32, 0.05)' }}
              >
                <X className="w-3.5 h-3.5" />
              </button>
            </div>
          </div>
        )}

        {/* Monaco Editor */}
        <div className="flex-1 w-full min-h-0 overflow-hidden relative">
          {editorMounted && MonacoEditor ? (
            <MonacoEditor
              key={`monaco-${lesson.id}-${activeFile?.path || 'workspace'}`}
              language="erlang"
              path={activeFile?.path || 'workspace.erl'}
              value={activeFile?.content ?? ''}
              theme={isDark ? 'beamforge-dark' : 'beamforge-light'}
              beforeMount={(monaco: any) => {
                configureMonacoErlang(monaco);
              }}
              onChange={(val: string) => {
                const newContent = val ?? '';
                if (activeExerciseId !== lesson.id) {
                  switchExercise(lesson.id);
                }
                if (activeFile) updateFileContent(activeFile.path, newContent);
                runLint(newContent, activeFile?.path || 'src/module.erl');
              }}
              onMount={(editor: any, monaco: any) => {
                configureMonacoErlang(monaco);
                const model = editor.getModel();
                if (model) {
                  monaco.editor.setModelLanguage(model, 'erlang');
                }
                monaco.editor.setTheme(isDark ? 'beamforge-dark' : 'beamforge-light');
                monacoRef.current = { editor, monaco };
                if (activeFile?.content) {
                  runLint(activeFile.content, activeFile.path);
                }
              }}
              options={{
                fontSize: 14,
                fontFamily: "'JetBrains Mono', 'Fira Code', monospace",
                fontWeight: '500',
                fontLigatures: false,
                lineHeight: 22,
                minimap: { enabled: false },
                folding: false,
                glyphMargin: false,
                lineNumbersMinChars: 2,
                scrollBeyondLastLine: false,
                wordWrap: editorWordWrap,
                wrappingIndent: 'same',
                padding: { top: 12, bottom: 12 },
                renderLineHighlight: 'gutter',
                smoothScrolling: true,
                cursorBlinking: 'smooth',
                bracketPairColorization: { enabled: true },
                readOnly: activeFile?.isReadOnly ?? false,
              }}
            />
          ) : (
            <div className="w-full h-full flex items-center justify-center">
              <div className="text-sm" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
                Loading editor…
              </div>
            </div>
          )}
        </div>

        {/* ── Mobile Erlang Quick-Syntax Accessory Bar (< md) ── */}
        <div
          id="erlang-syntax-accessory-bar"
          className="flex md:hidden items-center gap-1.5 px-3 py-1.5 overflow-x-auto flex-shrink-0 no-scrollbar border-t"
          style={{
            background: isDark ? 'rgba(26, 36, 32,0.85)' : 'rgba(236, 238, 232,0.92)',
            borderColor: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.06)',
          }}
        >
          {MOBILE_ERLANG_SYNTAX_TOKENS.map((item) => (
            <button
              key={item.label}
              onClick={() => insertTokenAtCursor(item.text)}
              className="px-2.5 py-1 rounded-lg text-xs font-mono font-bold transition-all flex-shrink-0 active:scale-95"
              style={{
                background: isDark ? 'rgba(255,255,255,0.08)' : '#FFFFFF',
                border: isDark ? '1px solid rgba(255,255,255,0.12)' : '1px solid rgba(198, 204, 194,0.80)',
                color: isDark ? '#dde1d9' : '#26302b',
                boxShadow: '0 1px 2px rgba(0,0,0,0.05)',
              }}
            >
              {item.label}
            </button>
          ))}
        </div>

        {/* ── Boot.dev Action Bar ── */}
        <div
          id="lesson-action-bar"
          className={`${isEditorMaximized ? 'hidden sm:flex' : 'flex'} items-center gap-2 px-3 py-1.5 flex-shrink-0 pb-safe glass-specular-rim`}
          style={{
            minHeight: '48px',
            background: isDark ? 'rgba(26, 36, 32,0.40)' : 'rgba(236, 238, 232,0.55)',
            borderTop: isDark ? '1px solid rgba(255,255,255,0.12)' : '1px solid rgba(26, 36, 32,0.08)',
            borderBottom: isDark ? '1px solid rgba(255,255,255,0.10)' : '1px solid rgba(26, 36, 32,0.08)',
            boxShadow: isDark
              ? 'inset 0 1px 0 0 rgba(255,255,255,0.22), inset 0 -1px 0 0 rgba(0,0,0,0.35)'
              : 'inset 0 1px 0 0 rgba(255,255,255,0.90), inset 0 -1px 0 0 rgba(26, 36, 32,0.05)',
          }}
        >
          {/* ▷ Run */}
          <button
            id="run-btn"
            onClick={() => {
              if (!isLessonUnlocked) {
                setIsPrereqModalOpen(true);
                return;
              }
              setLessonOutputOpen(true);
              setLessonOutputTab('test_results');
              if (typeof window !== 'undefined' && window.innerWidth < 768) setMobileTab('results');
              handleRunCode();
            }}
            disabled={isRunning || isVerifying}
            title={
              !isLessonUnlocked
                ? accessResult.prerequisite?.message ? `${accessResult.prerequisite.message} Click to view prerequisite.` : 'Lesson locked: Complete prerequisite lesson first'
                : !isBackendOnline
                ? 'Connecting to Go Orchestrator backend (waking up). Click to run code.'
                : 'Run visible test cases'
            }
            className={`btn-run flex-1 sm:flex-none flex items-center justify-center gap-1.5 px-4 h-10 text-xs font-semibold rounded-xl cursor-pointer ${isRunning || isVerifying ? 'pointer-events-none opacity-40' : !isLessonUnlocked ? 'opacity-85 hover:opacity-100' : ''}`}
          >
            {isRunning ? (
              <div className="stage-spinner w-3 h-3 rounded-full border-2 border-white border-t-transparent" />
            ) : !isLessonUnlocked ? (
              <Lock className="w-3.5 h-3.5 text-amber-400" />
            ) : !isBackendOnline ? (
              <WifiOff className="w-3.5 h-3.5 text-amber-300" />
            ) : (
              <Play className="w-3.5 h-3.5 fill-current" />
            )}
            <span>{isRunning ? 'Running...' : !isLessonUnlocked ? 'Locked' : !isBackendOnline ? 'Run (Waking)' : 'Run'}</span>
          </button>

          {/* ▶ Submit */}
          <button
            id="submit-btn"
            onClick={() => {
              if (!isLessonUnlocked) {
                setIsPrereqModalOpen(true);
                return;
              }
              setLessonOutputOpen(true);
              setLessonOutputTab('verification');
              if (typeof window !== 'undefined' && window.innerWidth < 768) setMobileTab('results');
              handleRunVerification();
            }}
            disabled={isRunning || isVerifying}
            title={
              !isLessonUnlocked
                ? accessResult.prerequisite?.message ? `${accessResult.prerequisite.message} Click to view prerequisite.` : 'Lesson locked: Complete prerequisite lesson first'
                : !isBackendOnline
                ? 'Connecting to Go Orchestrator backend (waking up). Click to submit.'
                : 'Submit code for full verification suite'
            }
            className={`btn-submit flex-1 sm:flex-none flex items-center justify-center gap-1.5 px-4 h-10 text-xs font-bold rounded-xl cursor-pointer ${isVerifying || isRunning ? 'pointer-events-none opacity-40' : !isLessonUnlocked ? 'opacity-85 hover:opacity-100' : ''}`}
          >
            {isVerifying ? (
              <div className="stage-spinner w-3 h-3 rounded-full border-2 border-white border-t-transparent" />
            ) : !isLessonUnlocked ? (
              <Lock className="w-3.5 h-3.5 text-amber-300" />
            ) : !isBackendOnline ? (
              <WifiOff className="w-3.5 h-3.5 text-amber-300" />
            ) : (
              <ShieldCheck className="w-3.5 h-3.5" />
            )}
            <span>{isVerifying ? 'Grading...' : !isLessonUnlocked ? 'Locked' : !isBackendOnline ? 'Submit (Waking)' : 'Submit'}</span>
          </button>

          {/* Solution */}
          <button
            id="solution-btn"
            onClick={() => {
              if (!isLessonUnlocked) {
                setIsPrereqModalOpen(true);
                return;
              }
              if (isUnlocked) {
                if (isLessonOutputOpen && lessonOutputTab === 'solution') {
                  setLessonOutputOpen(false);
                } else {
                  setLessonOutputOpen(true);
                  setLessonOutputTab('solution');
                  if (typeof window !== 'undefined' && window.innerWidth < 768) setMobileTab('results');
                }
              } else {
                setIsUnlockModalOpen(true);
              }
            }}
            className={`glass-pill flex items-center justify-center gap-1.5 px-3 h-10 text-xs font-medium rounded-xl cursor-pointer ${!isLessonUnlocked ? 'opacity-70 hover:opacity-100' : ''}`}
            style={{
              background: isLessonOutputOpen && lessonOutputTab === 'solution'
                ? (isDark ? 'rgba(169, 5, 51,0.20)' : 'rgba(169, 5, 51,0.12)')
                : (isDark ? 'rgba(255,255,255,0.04)' : 'rgba(26, 36, 32,0.04)'),
              color: isLessonOutputOpen && lessonOutputTab === 'solution'
                ? (isDark ? '#ee9bb1' : '#8a0429')
                : (isDark ? '#9aa59d' : '#66716a'),
              border: isDark ? '1px solid rgba(255,255,255,0.08)' : '1px solid rgba(26, 36, 32,0.08)',
            }}
            title={
              !isLessonUnlocked
                ? accessResult.prerequisite?.message ? `${accessResult.prerequisite.message} Click to view prerequisite.` : 'Lesson locked: Complete prerequisite lesson first'
                : `Inspect reference solution for ${activeFile?.name || 'active file'}`
            }
          >
            <Eye className="w-3.5 h-3.5" />
            <span className="hidden sm:inline">Solution</span>
          </button>

          {/* Test Cases (hidden on mobile since Results tab is at the top) */}
          <button
            id="test-cases-btn"
            onClick={() => {
              setLessonOutputOpen(true);
              setLessonOutputTab('test_results');
              if (typeof window !== 'undefined' && window.innerWidth < 768) setMobileTab('results');
            }}
            className="glass-pill hidden sm:flex items-center justify-center gap-1.5 px-3 h-10 text-xs font-medium rounded-xl"
            style={{ color: isDark ? '#9aa59d' : '#66716a' }}
          >
            <FlaskConical className="w-3.5 h-3.5" />
            <span>Test Cases</span>
          </button>

          {/* Keyboard shortcut hint */}
          <div className="ml-auto text-xs hidden lg:block"
            style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
            <kbd className="px-1 rounded text-xs font-mono"
              style={{ background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)' }}>
              ⌘↵
            </kbd> Submit
          </div>
        </div>

        {/* ── Collapsible Output & Verification Drawer (Desktop Only in Code Pane) ── */}
        <div
          className="hidden md:block flex-shrink-0 overflow-hidden transition-all duration-300"
          style={{ height: `${outputDrawerHeight}px` }}
        >
          {/* Drawer Tab Bar */}
          <div
            className="flex items-center gap-0 px-3 flex-shrink-0 cursor-pointer"
            style={{
              height: '44px',
              background: isDark ? 'rgba(26, 36, 32,0.80)' : 'rgba(236, 238, 232,0.80)',
              borderTop: isDark ? '1px solid rgba(255,255,255,0.08)' : '1px solid rgba(26, 36, 32,0.08)',
            }}
            onClick={() => setLessonOutputOpen(!isLessonOutputOpen)}
          >
            <svg className={`w-3.5 h-3.5 mr-2 flex-shrink-0 transition-transform ${isLessonOutputOpen ? 'rotate-0' : '-rotate-90'}`}
              style={{ color: isDark ? '#66716a' : '#9aa59d' }} viewBox="0 0 14 14" fill="none">
              <path d="M3 5l4 4 4-4" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
            </svg>

            {([ 
              {
                key: 'test_results' as const,
                label: 'Test Suite',
                icon: FlaskConical,
                badge: isRunning
                  ? { text: 'Running...', color: '#3a433e', bg: 'rgba(58, 67, 62,0.20)' }
                  : runResult && !runResult.compileOk
                  ? { text: 'Build Error', color: '#c4321f', bg: 'rgba(196, 50, 31,0.20)' }
                  : runResult && runResult.compileOk && runResult.visibleTests.length === 0 && lesson.visibleTestCases.length > 0
                  ? { text: `0/${lesson.visibleTestCases.length}`, color: '#a90533', bg: 'rgba(169, 5, 51,0.20)' }
                  : runResult && runResult.compileOk
                  ? {
                      text: `${runResult.visibleTests.filter((t) => t.passed).length}/${runResult.visibleTests.length}`,
                      color: runResult.visibleTests.length > 0 && runResult.visibleTests.every((t) => t.passed) ? '#2f7d4f' : '#c4321f',
                      bg: runResult.visibleTests.length > 0 && runResult.visibleTests.every((t) => t.passed) ? 'rgba(47, 125, 79,0.20)' : 'rgba(196, 50, 31,0.20)'
                    }
                  : { text: `${lesson.visibleTestCases.length}`, color: isDark ? '#9aa59d' : '#66716a', bg: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)' },
              },
              {
                key: 'console' as const,
                label: 'Console Output',
                icon: Terminal,
                badge: runResult && !runResult.compileOk
                  ? { text: 'Error', color: '#c4321f', bg: 'rgba(196, 50, 31,0.20)' }
                  : undefined,
              },
              {
                key: 'verification' as const,
                label: 'Submit Verification',
                icon: ShieldCheck,
                badge: isVerifying
                  ? { text: 'Checking...', color: '#3a433e', bg: 'rgba(58, 67, 62,0.20)' }
                  : verificationStages.length > 0
                  ? {
                      text: verificationStages.every((s) => s.status === 'passed') ? 'Passed' : 'Failed',
                      color: verificationStages.every((s) => s.status === 'passed') ? '#2f7d4f' : '#c4321f',
                      bg: verificationStages.every((s) => s.status === 'passed') ? 'rgba(47, 125, 79,0.20)' : 'rgba(196, 50, 31,0.20)'
                    }
                  : undefined,
              },
              {
                key: 'solution' as const,
                label: `Solution (${activeFile?.name || 'File'})`,
                icon: Eye,
                badge: isSolved
                  ? { text: 'Solved', color: '#2f7d4f', bg: 'rgba(47, 125, 79,0.20)' }
                  : (unlockedSolutionLessonIds || []).includes(lesson.id)
                  ? { text: 'Unlocked', color: '#a90533', bg: 'rgba(169, 5, 51,0.20)' }
                  : undefined,
              },
            ]).map(({ key, label, icon: Icon, badge }) => (
              <button
                key={key}
                id={`output-tab-${key}`}
                onClick={(e) => {
                  e.stopPropagation();
                  if (key === 'solution') {
                    if (isUnlocked) {
                      if (isLessonOutputOpen && lessonOutputTab === 'solution') {
                        setLessonOutputOpen(false);
                      } else {
                        setLessonOutputTab('solution');
                        setLessonOutputOpen(true);
                      }
                    } else {
                      setIsUnlockModalOpen(true);
                    }
                  } else {
                    setLessonOutputTab(key);
                    setLessonOutputOpen(true);
                  }
                }}
                className="flex items-center gap-1.5 px-3 py-1.5 text-xs font-medium rounded-lg mr-1 transition-all duration-150"
                style={{
                  background: lessonOutputTab === key && isLessonOutputOpen
                    ? (isDark ? 'rgba(255,255,255,0.10)' : 'rgba(26, 36, 32,0.08)')
                    : 'transparent',
                  color: lessonOutputTab === key && isLessonOutputOpen
                    ? (isDark ? '#f6f7f3' : '#1a2420')
                    : (isDark ? '#66716a' : '#9aa59d'),
                }}
              >
                <Icon className="w-3.5 h-3.5 flex-shrink-0" />
                <span>{label}</span>
                {badge && (
                  <span
                    className="ml-1 px-1.5 py-0.2 rounded-full text-[10px] font-bold"
                    style={{ background: badge.bg, color: badge.color }}
                  >
                    {badge.text}
                  </span>
                )}
              </button>
            ))}

            {/* Run result summary badge */}
            {runResult && (
              <div className="ml-auto flex items-center gap-2 text-xs">
                <span style={{ color: isDark ? '#66716a' : '#9aa59d' }}>{runResult.totalDurationMs}ms</span>
                {!runResult.compileOk ? (
                  <span
                    className="px-2.5 py-0.5 rounded-full font-bold flex items-center gap-1.5 text-[11px]"
                    style={{
                      background: 'rgba(196, 50, 31,0.20)',
                      color: '#c4321f',
                      border: '1px solid rgba(196, 50, 31,0.30)',
                    }}
                  >
                    <AlertCircle className="w-3 h-3" />
                    <span>Compilation Failed</span>
                  </span>
                ) : runResult.visibleTests.length === 0 && lesson.visibleTestCases.length > 0 ? (
                  <span
                    className="px-2 py-0.5 rounded-full font-bold text-[11px] flex items-center gap-1"
                    style={{
                      background: 'rgba(169, 5, 51,0.18)',
                      color: '#a90533',
                      border: '1px solid rgba(169, 5, 51,0.30)',
                    }}
                  >
                    <AlertTriangle className="w-3 h-3" />
                    <span>0/{lesson.visibleTestCases.length} Results Missing</span>
                  </span>
                ) : (
                  <span
                    className="px-2 py-0.5 rounded-full font-bold text-[11px] flex items-center gap-1"
                    style={{
                      background: runResult.visibleTests.length > 0 && runResult.visibleTests.every((t) => t.passed)
                        ? 'rgba(47, 125, 79,0.18)'
                        : 'rgba(196, 50, 31,0.18)',
                      color: runResult.visibleTests.length > 0 && runResult.visibleTests.every((t) => t.passed)
                        ? '#2f7d4f'
                        : '#c4321f',
                      border: runResult.visibleTests.length > 0 && runResult.visibleTests.every((t) => t.passed)
                        ? '1px solid rgba(47, 125, 79,0.30)'
                        : '1px solid rgba(196, 50, 31,0.30)',
                    }}
                  >
                    {runResult.visibleTests.length > 0 && runResult.visibleTests.every((t) => t.passed) ? (
                      <CheckCircle2 className="w-3 h-3" />
                    ) : (
                      <AlertCircle className="w-3 h-3" />
                    )}
                    <span>{runResult.visibleTests.filter((t) => t.passed).length}/{runResult.visibleTests.length} Passed</span>
                  </span>
                )}
              </div>
            )}
          </div>

          {/* Drawer Content */}
          {isLessonOutputOpen && (
            <div key={`drawer-content-${lesson.id}-${lessonOutputTab}`} className="overflow-y-auto" style={{ height: `${outputDrawerHeight - 44}px`, background: isDark ? 'rgba(26, 36, 32,0.95)' : 'rgba(246, 247, 243,0.95)' }}>
              {lessonOutputTab === 'test_results' && (
                <div className="p-4 space-y-3">
                  {/* Active Execution / Render Cold-Boot Progress Notice */}
                  {(isRunning || isVerifying) && !runResult && (
                    <div
                      className="flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl border text-xs font-medium"
                      style={{
                        background: isDark ? 'rgba(102, 113, 106, 0.12)' : 'rgba(102, 113, 106, 0.08)',
                        borderColor: isDark ? 'rgba(102, 113, 106, 0.35)' : 'rgba(102, 113, 106, 0.25)',
                        color: isDark ? '#c6ccc2' : '#3a433e',
                      }}
                    >
                      <Server className="w-4 h-4 shrink-0 text-blue-500 animate-spin" />
                      <div className="flex-1 break-words leading-snug">
                        <span className="font-bold">
                          {isColdBooting ? 'Cloud Worker Resuming: ' : 'Compiling & Running Tests: '}
                        </span>
                        {isColdBooting
                          ? 'Waking up Erlang/OTP grading container on Render (~20-40s spin-up)...'
                          : 'Compiling with erlc and executing BEAM test expressions...'}
                      </div>
                    </div>
                  )}

                  {/* Missing Visible Test Results Notice */}
                  {runResult && runResult.compileOk && runResult.visibleTests.length === 0 && lesson.visibleTestCases.length > 0 && (
                    <div
                      className="flex flex-wrap items-center justify-between gap-2 px-3.5 py-2.5 rounded-xl border text-xs"
                      style={{
                        background: isDark ? 'rgba(169, 5, 51, 0.12)' : 'rgba(169, 5, 51, 0.08)',
                        borderColor: isDark ? 'rgba(169, 5, 51, 0.35)' : 'rgba(169, 5, 51, 0.25)',
                        color: isDark ? '#ee9bb1' : '#6e0321',
                      }}
                    >
                      <span className="font-medium break-words leading-snug">
                        Module compiled, but the BEAM runner did not return test results for this run. Click <strong>Run</strong> to try again.
                      </span>
                    </div>
                  )}

                  {/* Compilation Failure Terminal Card if erlc failed */}
                  {runResult && !runResult.compileOk && (
                    <CompilationErrorCard
                      key={`comp-err-${lesson.id}`}
                      stdout={runResult.stdout}
                      diagnostics={runResult.diagnostics}
                      onJumpTo={jumpToPosition}
                      isDark={isDark}
                    />
                  )}

                  {/* Compilation Warning Card if erlc emitted warnings */}
                  {runResult && runResult.compileOk && runResult.diagnostics && runResult.diagnostics.some((d) => d.severity === 'warning') && (
                    <CompilationWarningCard
                      key={`comp-warn-${lesson.id}`}
                      stdout={runResult.stdout}
                      diagnostics={runResult.diagnostics}
                      onJumpTo={jumpToPosition}
                      isDark={isDark}
                    />
                  )}

                  {/* Header subtitle */}
                  <div className="flex items-center justify-between text-xs" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
                    <span>
                      {lesson.visibleTestCases.length} test expressions evaluated on <strong>Run</strong>.
                    </span>
                    {runResult?.compileOk && (
                      runResult.diagnostics && runResult.diagnostics.some((d) => d.severity === 'warning') ? (
                        <span className="font-medium text-amber-500 flex items-center gap-1">
                          <AlertTriangle className="w-3 h-3 text-amber-500" /> Compiled with warnings (must be resolved before Submit)
                        </span>
                      ) : (
                        <span className="font-medium text-emerald-500 flex items-center gap-1">
                          <CheckCircle2 className="w-3 h-3" /> All modules compiled cleanly
                        </span>
                      )
                    )}
                  </div>

                  {/* Unified Test Cards for visible test cases */}
                  {lesson.visibleTestCases.map((tc, idx) => {
                    const matchedTest = runResult?.visibleTests?.find(
                      (t) => t.callStr.trim() === tc.erlangCall.trim()
                    ) || (runResult?.visibleTests ? runResult.visibleTests[idx] : undefined);

                    return (
                      <UnifiedTestCaseCard
                        key={`tc-${lesson.id}-${tc.id || idx}`}
                        testCase={tc}
                        runTest={matchedTest}
                        isDark={isDark}
                      />
                    );
                  })}

                  {/* Extra tests in runResult that weren't in visibleTestCases (if any) */}
                  {runResult && runResult.compileOk && runResult.visibleTests.length > lesson.visibleTestCases.length && (
                    <div className="pt-2">
                      <div className="text-xs font-bold uppercase tracking-wide mb-2" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
                        Additional Dynamic Test Results
                      </div>
                      {runResult.visibleTests.slice(lesson.visibleTestCases.length).map((extra, i) => (
                        <ErlangTermDiffCard key={`diff-${lesson.id}-${extra.callStr || i}`} test={extra} isDark={isDark} />
                      ))}
                    </div>
                  )}

                  {/* BEAM VM Real Telemetry Strip placed under test results */}
                  {beamFootprint && (
                    <div className="pt-3">
                      <BeamFootprintCard footprint={beamFootprint} isDark={isDark} />
                    </div>
                  )}
                </div>
              )}

              {lessonOutputTab === 'console' && (
                <div
                  className="p-4 font-mono text-xs space-y-1 select-text"
                  style={{
                    color: isDark ? '#9aa59d' : '#515b55',
                    userSelect: 'text',
                    WebkitUserSelect: 'text',
                  }}
                >
                  {runResult && !runResult.compileOk && (
                    <div
                      className="mb-3 p-2.5 rounded-lg flex flex-wrap items-center justify-between gap-2 border select-text"
                      style={{
                        background: isDark ? 'rgba(196, 50, 31,0.12)' : 'rgba(196, 50, 31,0.08)',
                        borderColor: isDark ? 'rgba(196, 50, 31,0.30)' : 'rgba(196, 50, 31,0.20)',
                        color: isDark ? '#f4a294' : '#b42318',
                        userSelect: 'text',
                      }}
                    >
                      <span className="flex items-start gap-1.5 font-sans font-semibold break-words leading-snug">
                        <AlertCircle className="w-3.5 h-3.5 text-red-500 shrink-0 mt-0.5" />
                        <span>Compilation failed. Select and copy terminal output below:</span>
                      </span>
                      {runResult.diagnostics && runResult.diagnostics.length > 0 && (
                        <button
                          onClick={() => jumpToPosition(runResult.diagnostics![0].line, runResult.diagnostics![0].col)}
                          className="px-2 py-0.5 rounded text-[11px] font-mono font-medium underline hover:text-red-300 flex items-center gap-1 shrink-0"
                        >
                          <ArrowRight className="w-3 h-3" />
                          <span>Jump to L{runResult.diagnostics[0].line}:C{runResult.diagnostics[0].col}</span>
                        </button>
                      )}
                    </div>
                  )}
                  {runResult && runResult.compileOk && runResult.diagnostics && runResult.diagnostics.some((d) => d.severity === 'warning') && (
                    <div
                      className="mb-3 p-2.5 rounded-lg flex flex-wrap items-center justify-between gap-2 border select-text"
                      style={{
                        background: isDark ? 'rgba(169, 5, 51,0.12)' : 'rgba(169, 5, 51,0.08)',
                        borderColor: isDark ? 'rgba(169, 5, 51,0.30)' : 'rgba(169, 5, 51,0.20)',
                        color: isDark ? '#ee9bb1' : '#6e0321',
                        userSelect: 'text',
                      }}
                    >
                      <span className="flex items-start gap-1.5 font-sans font-semibold break-words leading-snug">
                        <AlertTriangle className="w-3.5 h-3.5 text-amber-500 shrink-0 mt-0.5" />
                        <span>Compiled with warnings. Prefix unused variables with &apos;_&apos; before submitting.</span>
                      </span>
                      {runResult.diagnostics.filter((d) => d.severity === 'warning').length > 0 && (
                        <button
                          onClick={() => {
                            const w = runResult.diagnostics!.find((d) => d.severity === 'warning')!;
                            jumpToPosition(w.line, w.col);
                          }}
                          className="px-2 py-0.5 rounded text-[11px] font-mono font-medium underline hover:text-amber-300 flex items-center gap-1"
                        >
                          <ArrowRight className="w-3 h-3" />
                          <span>Jump to L{runResult.diagnostics.find((d) => d.severity === 'warning')!.line}:C{runResult.diagnostics.find((d) => d.severity === 'warning')!.col}</span>
                        </button>
                      )}
                    </div>
                  )}
                  {runResult?.stdout
                    ? runResult.stdout.split('\n').map((line, i) => (
                        <div
                          key={i}
                          className="leading-relaxed select-text font-mono whitespace-pre"
                          style={{ userSelect: 'text', WebkitUserSelect: 'text' }}
                        >
                          {line || '\u00A0'}
                        </div>
                      ))
                    : <div className="text-center pt-8" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
                        Click <strong>Run</strong> to see <code>io:format</code> output here.
                      </div>
                  }
                </div>
              )}

              {lessonOutputTab === 'verification' && (
                <div className="p-4 space-y-3">
                  {/* Compilation Failure Terminal Card if erlc failed during verification */}
                  {runResult && !runResult.compileOk && (
                    <CompilationErrorCard
                      stdout={runResult.stdout}
                      diagnostics={runResult.diagnostics}
                      onJumpTo={jumpToPosition}
                      isDark={isDark}
                    />
                  )}

                  {isVerifying && verificationStages.length === 0 ? (
                    <div
                      className="p-6 text-center rounded-xl border space-y-2.5"
                      style={{
                        background: isDark ? 'rgba(102, 113, 106, 0.08)' : 'rgba(102, 113, 106, 0.05)',
                        borderColor: isDark ? 'rgba(102, 113, 106, 0.30)' : 'rgba(102, 113, 106, 0.22)',
                      }}
                    >
                      <div className="w-8 h-8 mx-auto rounded-full border-2 border-blue-500 border-t-transparent animate-spin" />
                      <h3 className="text-sm font-bold" style={{ color: isDark ? '#f6f7f3' : '#1a2420' }}>
                        {isColdBooting ? 'Waking Cloud Grader Container...' : 'Grading your submission...'}
                      </h3>
                      <p className="text-xs max-w-sm mx-auto leading-relaxed" style={{ color: isDark ? '#c6ccc2' : '#26302b' }}>
                        {isColdBooting
                          ? 'Render free-tier container is spinning up after inactivity (~20-40s). Your submission is in flight.'
                          : 'Running erlc compilation, AST & bytecode checks, and hidden property tests...'}
                      </p>
                    </div>
                  ) : verificationStages.length === 0 ? (
                    <div
                      className="p-6 text-center rounded-xl border"
                      style={{
                        background: isDark ? 'rgba(255,255,255,0.02)' : 'rgba(26, 36, 32,0.02)',
                        borderColor: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)',
                      }}
                    >
                      <ShieldCheck className="w-8 h-8 mx-auto mb-2 text-blue-400 opacity-80" />
                      <h3 className="text-sm font-bold mb-1" style={{ color: isDark ? '#f6f7f3' : '#1a2420' }}>
                        Automated Grading & Verification
                      </h3>
                      <p className="text-xs max-w-sm mx-auto leading-relaxed" style={{ color: isDark ? '#9aa59d' : '#66716a' }}>
                        Click <strong className="text-blue-400">Submit</strong> in the top action bar to execute all grading stages: clean BEAM compilation, AST/bytecode rules (TCO recursion), and hidden property assertions.
                      </p>
                    </div>
                  ) : (
                    <div>
                      <div className="flex items-center justify-between mb-3">
                        <span className="text-xs font-bold uppercase tracking-wider" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
                          Grading Verification Pipeline
                        </span>
                        <span
                          className="px-2 py-0.5 rounded-full text-xs font-bold"
                          style={{
                            background: verificationStages.every((s) => s.status === 'passed')
                              ? 'rgba(47, 125, 79,0.20)'
                              : verificationStages.some((s) => s.status === 'failed')
                              ? 'rgba(196, 50, 31,0.20)'
                              : 'rgba(58, 67, 62,0.20)',
                            color: verificationStages.every((s) => s.status === 'passed')
                              ? '#2f7d4f'
                              : verificationStages.some((s) => s.status === 'failed')
                              ? '#c4321f'
                              : '#3a433e',
                          }}
                        >
                          {verificationStages.every((s) => s.status === 'passed')
                            ? '100/100 PASSED'
                            : verificationStages.some((s) => s.status === 'failed')
                            ? 'VERIFICATION FAILED'
                            : 'RUNNING...'}
                        </span>
                      </div>
                      {verificationStages.map((s) => (
                        <StageRow key={s.id} stage={s} isDark={isDark} />
                      ))}

                      {/* Visible Test Cases & Assertions Evaluated During Verification */}
                      {lesson.visibleTestCases && lesson.visibleTestCases.length > 0 && (
                        <>
                          {/* Desktop Full Test Case Cards */}
                          <div className="pt-3 hidden sm:block">
                            <div className="flex items-center justify-between mb-2">
                              <span className="text-xs font-bold uppercase tracking-wider" style={{ color: isDark ? '#66716a' : '#9aa59d' }}>
                                Visible Test Cases &amp; Assertions
                              </span>
                              {runResult?.visibleTests && runResult.visibleTests.length > 0 && (
                                <span
                                  className="px-2 py-0.5 rounded-full text-[10px] font-bold"
                                  style={{
                                    background: runResult.visibleTests.every((t) => t.passed) ? 'rgba(47, 125, 79,0.20)' : 'rgba(196, 50, 31,0.20)',
                                    color: runResult.visibleTests.every((t) => t.passed) ? '#2f7d4f' : '#c4321f',
                                  }}
                                >
                                  {runResult.visibleTests.filter((t) => t.passed).length}/{runResult.visibleTests.length} Passed
                                </span>
                              )}
                            </div>
                            {lesson.visibleTestCases.map((tc, idx) => {
                              const matchedTest = runResult?.visibleTests?.find(
                                (t) => t.callStr.trim() === tc.erlangCall.trim()
                              ) || (runResult?.visibleTests ? runResult.visibleTests[idx] : undefined);

                              return (
                                <UnifiedTestCaseCard
                                  key={`verify-${tc.id || idx}`}
                                  testCase={tc}
                                  runTest={matchedTest}
                                  isDark={isDark}
                                />
                              );
                            })}
                          </div>

                          {/* Mobile Compact Verification Summary */}
                          <div className="pt-2 sm:hidden flex items-center justify-between text-xs px-1 text-slate-400">
                            <span>Test Assertions:</span>
                            <span
                              className="font-mono font-bold"
                              style={{
                                color: runResult?.visibleTests && runResult.visibleTests.every((t) => t.passed) ? '#2f7d4f' : '#c4321f',
                              }}
                            >
                              {runResult?.visibleTests
                                ? `${runResult.visibleTests.filter((t) => t.passed).length}/${runResult.visibleTests.length} Passed`
                                : `${lesson.visibleTestCases.length} evaluated`}
                            </span>
                          </div>
                        </>
                      )}

                      {/* BEAM VM Real Telemetry Strip placed under submit verification pipeline */}
                      {beamFootprint && (
                        <div className="pt-3">
                          <BeamFootprintCard footprint={beamFootprint} isDark={isDark} />
                        </div>
                      )}
                    </div>
                  )}
                </div>
              )}

              {/* Solution Tab Content */}
              {lessonOutputTab === 'solution' && (
                <SolutionViewerTab
                  key={`sol-viewer-${lesson.id}-${activeFile?.path || 'main'}`}
                  fileName={activeFile?.name || 'solution.erl'}
                  solutionCode={
                    (activeFile?.path && lesson.solutionFiles && lesson.solutionFiles[activeFile.path]) ||
                    (activeFile?.path && lesson.solutionFiles && lesson.solutionFiles[activeFile.path.replace(/^src\//, '')]) ||
                    (activeFile?.path && lesson.solutionFiles && lesson.solutionFiles['src/' + activeFile.path]) ||
                    lesson.solutionCode ||
                    (lesson.solutionFiles ? Object.values(lesson.solutionFiles)[0] : '') ||
                    ''
                  }
                  solutionExplanation={lesson.solutionExplanation}
                  isDark={isDark}
                  isExpanded={isDrawerExpanded}
                  onToggleExpand={() => setIsDrawerExpanded((prev) => !prev)}
                  onLoadAndTest={handleLoadAndRunSolution}
                />
              )}
            </div>
          )}
        </div>
      </div>

      {/* ════════════════════════════════════════════════════════════════════
          MOBILE DEDICATED RESULTS & DEBUGGING VIEW (< md)
          ════════════════════════════════════════════════════════════════════ */}
      <div
        className={`${mobileTab === 'results' ? 'w-full flex' : 'hidden'} md:hidden flex-col flex-1 min-h-0 overflow-hidden relative`}
        style={{
          background: isDark ? '#121915' : '#FFFFFF',
        }}
      >
        {/* Mobile Results Header & Sub-Tabs */}
        <div
          className="flex items-center justify-between px-3 flex-shrink-0 border-b select-none"
          style={{
            height: '44px',
            background: isDark ? 'rgba(26, 36, 32,0.60)' : 'rgba(246, 247, 243,0.80)',
            borderColor: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.06)',
          }}
        >
          <div className="flex items-center gap-1 overflow-x-auto no-scrollbar">
            <button
              id="mobile-results-tab-tests"
              onClick={() => setLessonOutputTab('test_results')}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all"
              style={{
                background: lessonOutputTab === 'test_results'
                  ? (isDark ? 'rgba(58, 67, 62,0.25)' : 'rgba(58, 67, 62,0.12)')
                  : 'transparent',
                color: lessonOutputTab === 'test_results'
                  ? (isDark ? '#9aa59d' : '#3a433e')
                  : (isDark ? '#9aa59d' : '#66716a'),
              }}
            >
              <FlaskConical className="w-3.5 h-3.5" />
              <span>Tests</span>
              {runResult && (
                <span
                  className="px-1.5 py-0.2 rounded-full text-[10px] font-bold ml-0.5"
                  style={{
                    background: runResult.compileOk && runResult.visibleTests.length > 0 && runResult.visibleTests.every((t) => t.passed)
                      ? 'rgba(47, 125, 79,0.20)'
                      : 'rgba(196, 50, 31,0.20)',
                    color: runResult.compileOk && runResult.visibleTests.length > 0 && runResult.visibleTests.every((t) => t.passed)
                      ? '#2f7d4f'
                      : '#c4321f',
                  }}
                >
                  {runResult.compileOk
                    ? `${runResult.visibleTests.filter((t) => t.passed).length}/${runResult.visibleTests.length}`
                    : 'Error'}
                </span>
              )}
            </button>

            <button
              id="mobile-results-tab-console"
              onClick={() => setLessonOutputTab('console')}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all"
              style={{
                background: lessonOutputTab === 'console'
                  ? (isDark ? 'rgba(102, 113, 106,0.25)' : 'rgba(102, 113, 106,0.12)')
                  : 'transparent',
                color: lessonOutputTab === 'console'
                  ? (isDark ? '#9aa59d' : '#515b55')
                  : (isDark ? '#9aa59d' : '#66716a'),
              }}
            >
              <Terminal className="w-3.5 h-3.5" />
              <span>Console</span>
            </button>

            <button
              id="mobile-results-tab-verify"
              onClick={() => setLessonOutputTab('verification')}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all"
              style={{
                background: lessonOutputTab === 'verification'
                  ? (isDark ? 'rgba(47, 125, 79,0.25)' : 'rgba(47, 125, 79,0.12)')
                  : 'transparent',
                color: lessonOutputTab === 'verification'
                  ? '#62c08a'
                  : (isDark ? '#9aa59d' : '#66716a'),
              }}
            >
              <ShieldCheck className="w-3.5 h-3.5" />
              <span>Verify</span>
              {verificationStages.length > 0 && (
                <span
                  className="w-2 h-2 rounded-full inline-block ml-0.5"
                  style={{
                    background: verificationStages.every((s) => s.status === 'passed') ? '#2f7d4f' : '#c4321f',
                  }}
                />
              )}
            </button>

            <button
              id="mobile-results-tab-solution"
              onClick={() => {
                if (isUnlocked) {
                  setLessonOutputTab('solution');
                } else {
                  setIsUnlockModalOpen(true);
                }
              }}
              className="flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition-all cursor-pointer"
              style={{
                background: lessonOutputTab === 'solution'
                  ? (isDark ? 'rgba(169, 5, 51,0.25)' : 'rgba(169, 5, 51,0.12)')
                  : 'transparent',
                color: lessonOutputTab === 'solution'
                  ? '#ee9bb1'
                  : (isDark ? '#9aa59d' : '#66716a'),
              }}
            >
              <Eye className="w-3.5 h-3.5" />
              <span>Solution</span>
            </button>
          </div>

          <button
            onClick={() => setMobileTab('code')}
            className="flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-bold transition-all text-blue-500"
          >
            <Code2 className="w-3.5 h-3.5" />
            <span>Editor</span>
          </button>
        </div>

        {/* Mobile Results Scrollable Body */}
        <div className={`flex-1 min-h-0 space-y-3 ${lessonOutputTab === 'solution' ? 'flex flex-col overflow-hidden' : 'overflow-y-auto p-4'}`}>
          {lessonOutputTab === 'test_results' && (
            <>
              {runResult && !runResult.compileOk && (
                <CompilationErrorCard
                  stdout={runResult.stdout}
                  diagnostics={runResult.diagnostics}
                  onJumpTo={(line, col) => {
                    setMobileTab('code');
                    jumpToPosition(line, col);
                  }}
                  isDark={isDark}
                />
              )}

              {runResult && runResult.compileOk && runResult.diagnostics && runResult.diagnostics.some((d) => d.severity === 'warning') && (
                <CompilationWarningCard
                  stdout={runResult.stdout}
                  diagnostics={runResult.diagnostics}
                  onJumpTo={(line, col) => {
                    setMobileTab('code');
                    jumpToPosition(line, col);
                  }}
                  isDark={isDark}
                />
              )}

              {runResult?.visibleTests && runResult.visibleTests.length > 0 ? (
                <div className="space-y-2">
                  <div className="flex items-center justify-between pb-1">
                    <span className="text-xs font-bold uppercase tracking-wider" style={{ color: isDark ? '#9aa59d' : '#66716a' }}>
                      Test Case Assertions
                    </span>
                    <span
                      className="text-xs font-bold px-2 py-0.5 rounded-full"
                      style={{
                        background: runResult.visibleTests.every((t) => t.passed) ? 'rgba(47, 125, 79,0.20)' : 'rgba(196, 50, 31,0.20)',
                        color: runResult.visibleTests.every((t) => t.passed) ? '#2f7d4f' : '#c4321f',
                      }}
                    >
                      {runResult.visibleTests.filter((t) => t.passed).length}/{runResult.visibleTests.length} Passed
                    </span>
                  </div>
                  {lesson.visibleTestCases.map((tc, idx) => {
                    const matchedTest = runResult?.visibleTests?.find(
                      (t) => t.callStr.trim() === tc.erlangCall.trim()
                    ) || (runResult?.visibleTests ? runResult.visibleTests[idx] : undefined);

                    return (
                      <UnifiedTestCaseCard
                        key={`tc-m-${lesson.id}-${tc.id || idx}`}
                        testCase={tc}
                        runTest={matchedTest}
                        isDark={isDark}
                      />
                    );
                  })}
                </div>
              ) : (isRunning || isVerifying) ? (
                <div
                  className="p-6 text-center rounded-2xl border space-y-2.5"
                  style={{
                    background: isDark ? 'rgba(102, 113, 106, 0.08)' : 'rgba(102, 113, 106, 0.05)',
                    borderColor: isDark ? 'rgba(102, 113, 106, 0.30)' : 'rgba(102, 113, 106, 0.22)',
                  }}
                >
                  <div className="w-8 h-8 mx-auto rounded-full border-2 border-blue-500 border-t-transparent animate-spin" />
                  <h4 className="text-sm font-bold" style={{ color: isDark ? '#f6f7f3' : '#1a2420' }}>
                    {isColdBooting ? 'Cloud Worker Waking Up...' : 'Compiling & Running Tests...'}
                  </h4>
                  <p className="text-xs max-w-xs mx-auto leading-relaxed" style={{ color: isDark ? '#c6ccc2' : '#26302b' }}>
                    {isColdBooting
                      ? 'Render grading container is spinning up (~20-40s). Waiting for BEAM test results...'
                      : 'Compiling and running tests...'}
                  </p>
                </div>
              ) : (
                <div className="p-6 text-center rounded-2xl border" style={{ borderColor: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.08)' }}>
                  <FlaskConical className="w-8 h-8 mx-auto mb-2 text-blue-400 opacity-70" />
                  <h4 className="text-sm font-bold mb-1" style={{ color: isDark ? '#f6f7f3' : '#1a2420' }}>
                    {runResult && runResult.compileOk && lesson.visibleTestCases.length > 0 ? 'No Test Results Returned' : 'No Tests Executed Yet'}
                  </h4>
                  <p className="text-xs max-w-xs mx-auto leading-relaxed mb-4" style={{ color: isDark ? '#9aa59d' : '#66716a' }}>
                    {runResult && runResult.compileOk && lesson.visibleTestCases.length > 0
                      ? 'Code compiled, but the BEAM runner did not return test outputs. Tap Run Tests Now to retry.'
                      : <>Tap <strong>Run Tests</strong> below to compile your code and inspect Erlang term diffs.</>}
                  </p>
                  <button
                    onClick={() => {
                      if (!isLessonUnlocked) {
                        setIsPrereqModalOpen(true);
                        return;
                      }
                      handleRunCode();
                    }}
                    disabled={isRunning || isVerifying}
                    className="px-4 py-2 rounded-xl text-xs font-bold text-white shadow-md inline-flex items-center gap-1.5 cursor-pointer disabled:opacity-40"
                    style={{ background: '#3a433e' }}
                  >
                    {isRunning ? (
                      <div className="stage-spinner w-3 h-3 rounded-full border-2 border-white border-t-transparent" />
                    ) : !isLessonUnlocked ? (
                      <Lock className="w-3.5 h-3.5 text-amber-300" />
                    ) : (
                      <Play className="w-3.5 h-3.5 fill-current" />
                    )}
                    <span>{isRunning ? 'Running...' : !isLessonUnlocked ? 'Locked' : 'Run Tests Now'}</span>
                  </button>
                </div>
              )}
            </>
          )}

          {lessonOutputTab === 'console' && (
            <div className="space-y-2">
              {runResult && !runResult.compileOk && (
                <div
                  className="p-2.5 rounded-lg flex flex-wrap items-center justify-between gap-2 border select-text text-xs"
                  style={{
                    background: isDark ? 'rgba(196, 50, 31,0.12)' : 'rgba(196, 50, 31,0.08)',
                    borderColor: isDark ? 'rgba(196, 50, 31,0.30)' : 'rgba(196, 50, 31,0.20)',
                    color: isDark ? '#f4a294' : '#b42318',
                  }}
                >
                  <span className="flex items-start gap-1.5 font-semibold break-words leading-snug">
                    <AlertCircle className="w-3.5 h-3.5 text-red-500 shrink-0 mt-0.5" />
                    <span>Compilation failed. Inspect output below:</span>
                  </span>
                </div>
              )}
              {runResult && runResult.compileOk && runResult.diagnostics && runResult.diagnostics.some((d) => d.severity === 'warning') && (
                <div
                  className="p-2.5 rounded-lg flex flex-wrap items-center justify-between gap-2 border select-text text-xs"
                  style={{
                    background: isDark ? 'rgba(169, 5, 51,0.12)' : 'rgba(169, 5, 51,0.08)',
                    borderColor: isDark ? 'rgba(169, 5, 51,0.30)' : 'rgba(169, 5, 51,0.20)',
                    color: isDark ? '#ee9bb1' : '#6e0321',
                  }}
                >
                  <span className="flex items-start gap-1.5 font-semibold break-words leading-snug">
                    <AlertTriangle className="w-3.5 h-3.5 text-amber-500 shrink-0 mt-0.5" />
                    <span>Compiled with warnings. Prefix unused variables with &apos;_&apos; before submitting.</span>
                  </span>
                </div>
              )}
              <span className="text-xs font-bold uppercase tracking-wider block" style={{ color: isDark ? '#9aa59d' : '#66716a' }}>
                BEAM Process Standard Output (stdout)
              </span>
              <pre
                className="font-mono text-xs p-3 rounded-xl overflow-x-auto leading-relaxed select-text"
                style={{
                  background: isDark ? '#05080E' : '#1a2420',
                  color: '#62c08a',
                  border: isDark ? '1px solid rgba(255,255,255,0.08)' : '1px solid rgba(26, 36, 32,0.12)',
                  minHeight: '160px',
                }}
              >
                {runResult?.stdout ? runResult.stdout : '% No console output captured. Use io:format/2 in your module.'}
              </pre>
            </div>
          )}

          {lessonOutputTab === 'verification' && (
            <div className="space-y-2">
              <div className="flex items-center justify-between pb-1">
                <span className="text-xs font-bold uppercase tracking-wider" style={{ color: isDark ? '#9aa59d' : '#66716a' }}>
                  Verification Pipeline
                </span>
                {verificationStages.length > 0 && (
                  <span
                    className="text-xs font-bold px-2 py-0.5 rounded-full"
                    style={{
                      background: verificationStages.every((s) => s.status === 'passed') ? 'rgba(47, 125, 79,0.20)' : 'rgba(196, 50, 31,0.20)',
                      color: verificationStages.every((s) => s.status === 'passed') ? '#2f7d4f' : '#c4321f',
                    }}
                  >
                    {verificationStages.every((s) => s.status === 'passed') ? '100/100 PASSED' : 'VERIFICATION FAILED'}
                  </span>
                )}
              </div>
              {isVerifying && verificationStages.length === 0 ? (
                <div
                  className="p-6 text-center rounded-2xl border space-y-2.5"
                  style={{
                    background: isDark ? 'rgba(102, 113, 106, 0.08)' : 'rgba(102, 113, 106, 0.05)',
                    borderColor: isDark ? 'rgba(102, 113, 106, 0.30)' : 'rgba(102, 113, 106, 0.22)',
                  }}
                >
                  <div className="w-8 h-8 mx-auto rounded-full border-2 border-blue-500 border-t-transparent animate-spin" />
                  <h4 className="text-sm font-bold" style={{ color: isDark ? '#f6f7f3' : '#1a2420' }}>
                    {isColdBooting ? 'Cloud Grader Waking Up...' : 'Grading Submission...'}
                  </h4>
                  <p className="text-xs max-w-xs mx-auto leading-relaxed" style={{ color: isDark ? '#c6ccc2' : '#26302b' }}>
                    {isColdBooting
                      ? 'Render worker is resuming (~20-40s). Verification results will appear automatically.'
                      : 'Running compiler checks, AST verification, and hidden test assertions...'}
                  </p>
                </div>
              ) : verificationStages.length > 0 ? (
                <div className="space-y-1.5">
                  {verificationStages.map((s) => (
                    <StageRow key={s.id} stage={s} isDark={isDark} />
                  ))}
                  {lesson.visibleTestCases && lesson.visibleTestCases.length > 0 && (
                    <div className="pt-2">
                      <div className="flex items-center justify-between pb-1">
                        <span className="text-xs font-bold uppercase tracking-wider" style={{ color: isDark ? '#9aa59d' : '#66716a' }}>
                          Visible Test Assertions
                        </span>
                        {runResult?.visibleTests && runResult.visibleTests.length > 0 && (
                          <span
                            className="text-[10px] font-bold px-1.5 py-0.5 rounded-full"
                            style={{
                              background: runResult.visibleTests.every((t) => t.passed) ? 'rgba(47, 125, 79,0.20)' : 'rgba(196, 50, 31,0.20)',
                              color: runResult.visibleTests.every((t) => t.passed) ? '#2f7d4f' : '#c4321f',
                            }}
                          >
                            {runResult.visibleTests.filter((t) => t.passed).length}/{runResult.visibleTests.length} Passed
                          </span>
                        )}
                      </div>
                      {lesson.visibleTestCases.map((tc, idx) => {
                        const matchedTest = runResult?.visibleTests?.find(
                          (t) => t.callStr.trim() === tc.erlangCall.trim()
                        ) || (runResult?.visibleTests ? runResult.visibleTests[idx] : undefined);

                        return (
                          <UnifiedTestCaseCard
                            key={`m-verify-${tc.id || idx}`}
                            testCase={tc}
                            runTest={matchedTest}
                            isDark={isDark}
                          />
                        );
                      })}
                    </div>
                  )}
                  {beamFootprint && (
                    <div className="pt-2">
                      <BeamFootprintCard footprint={beamFootprint} isDark={isDark} />
                    </div>
                  )}
                </div>
              ) : (
                <div className="p-6 text-center rounded-2xl border" style={{ borderColor: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.08)' }}>
                  <ShieldCheck className="w-8 h-8 mx-auto mb-2 text-amber-500 opacity-80" />
                  <h4 className="text-sm font-bold mb-1" style={{ color: isDark ? '#f6f7f3' : '#1a2420' }}>
                    Full Verification Required
                  </h4>
                  <p className="text-xs max-w-xs mx-auto leading-relaxed mb-4" style={{ color: isDark ? '#9aa59d' : '#66716a' }}>
                    Tap <strong>Submit for Grading</strong> to run compiler checks, AST rules, and hidden test suites.
                  </p>
                  <button
                    onClick={() => {
                      if (!isLessonUnlocked) {
                        setIsPrereqModalOpen(true);
                        return;
                      }
                      handleRunVerification();
                    }}
                    disabled={isVerifying || isRunning}
                    className="px-4 py-2 rounded-xl text-xs font-bold text-slate-900 shadow-md inline-flex items-center gap-1.5 cursor-pointer disabled:opacity-40"
                    style={{ background: '#a90533' }}
                  >
                    {isVerifying ? (
                      <div className="stage-spinner w-3 h-3 rounded-full border-2 border-white border-t-transparent" />
                    ) : !isLessonUnlocked ? (
                      <Lock className="w-3.5 h-3.5 text-slate-900" />
                    ) : (
                      <ShieldCheck className="w-3.5 h-3.5" />
                    )}
                    <span>{isVerifying ? 'Grading...' : !isLessonUnlocked ? 'Locked' : 'Submit for Grading'}</span>
                  </button>
                </div>
              )}
            </div>
          )}

          {lessonOutputTab === 'solution' && (
            <div className="flex-1 min-h-0" style={{ height: 'calc(100dvh - 14rem)' }}>
              <SolutionViewerTab
                key={`sol-viewer-m-${lesson.id}-${activeFile?.path || 'main'}`}
                fileName={activeFile?.name || 'solution.erl'}
                solutionCode={
                  (activeFile?.path && lesson.solutionFiles && lesson.solutionFiles[activeFile.path]) ||
                  (activeFile?.path && lesson.solutionFiles && lesson.solutionFiles[activeFile.path.replace(/^src\//, '')]) ||
                  (activeFile?.path && lesson.solutionFiles && lesson.solutionFiles['src/' + activeFile.path]) ||
                  lesson.solutionCode ||
                  (lesson.solutionFiles ? Object.values(lesson.solutionFiles)[0] : '') ||
                  ''
                }
                solutionExplanation={lesson.solutionExplanation}
                isDark={isDark}
                isExpanded={isDrawerExpanded}
                onToggleExpand={() => setIsDrawerExpanded((prev) => !prev)}
                onLoadAndTest={handleLoadAndRunSolution}
              />
            </div>
          )}
        </div>

        {/* Mobile Results Bottom Action Bar */}
        <div
          className="flex items-center gap-2 p-3 border-t flex-shrink-0 pb-safe"
          style={{
            background: isDark ? 'rgba(26, 36, 32,0.85)' : 'rgba(236, 238, 232,0.92)',
            borderColor: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.06)',
          }}
        >
          <button
            onClick={() => setMobileTab('code')}
            className="flex-1 py-2.5 px-3 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 transition-all active:scale-[0.98]"
            style={{
              background: isDark ? 'rgba(255,255,255,0.08)' : '#FFFFFF',
              color: isDark ? '#f6f7f3' : '#1a2420',
              border: isDark ? '1px solid rgba(255,255,255,0.12)' : '1px solid rgba(26, 36, 32,0.10)',
            }}
          >
            <Code2 className="w-3.5 h-3.5" />
            <span><span className="hidden sm:inline">Back to </span>Editor</span>
          </button>

          <button
            onClick={() => {
              if (!isLessonUnlocked) {
                setIsPrereqModalOpen(true);
                return;
              }
              handleRunCode();
            }}
            disabled={isRunning || isVerifying}
            className={`btn-run flex-1 py-2.5 px-3 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 transition-all active:scale-[0.98] cursor-pointer ${isRunning || isVerifying ? 'pointer-events-none opacity-40' : !isLessonUnlocked ? 'opacity-85' : ''}`}
          >
            {isRunning ? (
              <div className="stage-spinner w-3 h-3 rounded-full border-2 border-white border-t-transparent" />
            ) : !isLessonUnlocked ? (
              <Lock className="w-3.5 h-3.5 text-amber-400" />
            ) : !isBackendOnline ? (
              <WifiOff className="w-3.5 h-3.5 text-amber-300" />
            ) : (
              <Play className="w-3.5 h-3.5 fill-current" />
            )}
            <span>{isRunning ? 'Running...' : !isLessonUnlocked ? 'Locked' : !isBackendOnline ? 'Run (Waking)' : 'Run Again'}</span>
          </button>

          <button
            onClick={() => {
              if (!isLessonUnlocked) {
                setIsPrereqModalOpen(true);
                return;
              }
              handleRunVerification();
            }}
            disabled={isVerifying || isRunning}
            className={`btn-submit flex-1 py-2.5 px-3 rounded-xl text-xs font-bold flex items-center justify-center gap-1.5 transition-all active:scale-[0.98] cursor-pointer ${isVerifying || isRunning ? 'pointer-events-none opacity-40' : !isLessonUnlocked ? 'opacity-85' : ''}`}
          >
            {isVerifying ? (
              <div className="stage-spinner w-3 h-3 rounded-full border-2 border-white border-t-transparent" />
            ) : !isLessonUnlocked ? (
              <Lock className="w-3.5 h-3.5 text-amber-300" />
            ) : !isBackendOnline ? (
              <WifiOff className="w-3.5 h-3.5 text-amber-300" />
            ) : (
              <ShieldCheck className="w-3.5 h-3.5" />
            )}
            <span>{isVerifying ? 'Grading...' : !isLessonUnlocked ? 'Locked' : !isBackendOnline ? 'Submit (Waking)' : 'Submit'}</span>
          </button>
        </div>
      </div>

      {/* Confirmation & Solution Unlock Modals */}
      <SolutionUnlockModal
        key={`unlock-modal-${lesson.id}-${activeFile?.name || 'file'}`}
        isOpen={isUnlockModalOpen}
        fileName={activeFile?.name || 'solution.erl'}
        isDark={isDark}
        onClose={() => setIsUnlockModalOpen(false)}
        onConfirm={() => {
          unlockSolutionForLesson(lesson.id);
          setLessonOutputOpen(true);
          setLessonOutputTab('solution');
          if (typeof window !== 'undefined' && window.innerWidth < 768) {
            setMobileTab('results');
          }
        }}
        hint1={lesson.incidentAlert?.diagnosticClue || lesson.solutionExplanation}
        hint2={lesson.incidentAlert?.rootCauseHint || (lesson.otpDocCards && lesson.otpDocCards.length > 0 ? `${lesson.otpDocCards[0].signature}\n%% ${lesson.otpDocCards[0].description}` : undefined)}
        solutionExplanation={lesson.solutionExplanation}
      />

      <ResetConfirmModal
        key={`reset-modal-${lesson.id}-${activeFile?.name || 'workspace'}`}
        isOpen={isResetModalOpen}
        fileName={activeFile?.name || 'workspace'}
        isDark={isDark}
        onClose={() => setIsResetModalOpen(false)}
        onConfirm={resetCurrentExerciseToStarter}
      />

      {accessResult.prerequisite && (
        <PrerequisiteModal
          key={`prereq-modal-${lesson.id}`}
          isOpen={isPrereqModalOpen}
          type={accessResult.prerequisite.type}
          targetChapterNum={accessResult.prerequisite.targetChapterNum}
          targetChapterTitle={accessResult.prerequisite.targetChapterTitle}
          targetLessonNum={accessResult.prerequisite.targetLessonNum}
          targetLessonTitle={accessResult.prerequisite.targetLessonTitle}
          prerequisiteChapterNum={accessResult.prerequisite.prereqChapterNum}
          prerequisiteLessonId={accessResult.prerequisite.prereqLessonId}
          prerequisiteLessonTitle={accessResult.prerequisite.prereqLessonTitle}
          prerequisiteLessonNum={accessResult.prerequisite.prereqLessonNum}
          message={accessResult.prerequisite.message}
          isDark={isDark}
          onClose={() => setIsPrereqModalOpen(false)}
          onGoToPrerequisite={(targetId: string) => {
            setIsPrereqModalOpen(false);
            router.push(`/learn/${targetId}`);
          }}
          onOpenAuthModal={() => {
            setIsPrereqModalOpen(false);
            setIsAuthModalOpen(true);
          }}
        />
      )}
    </div>
  );
}
