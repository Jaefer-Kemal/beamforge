'use client';

import React from 'react';
import {
  AlertTriangle,
  AlertCircle,
  BookOpen,
  Zap,
  ShieldAlert,
  Info,
  Lightbulb,
} from 'lucide-react';
import { useWorkspaceStore } from '../../state/useWorkspaceStore';
import { ErlangCodeBlock } from '../../lib/monacoErlang';

// ── Superscript & Subscript Character Maps ──────────────────────────────────
const SUPERSCRIPTS: Record<string, string> = {
  '0': '⁰', '1': '¹', '2': '²', '3': '³', '4': '⁴',
  '5': '⁵', '6': '⁶', '7': '⁷', '8': '⁸', '9': '⁹',
  '+': '⁺', '-': '⁻', '=': '⁼', '(': '⁽', ')': '⁾',
  'n': 'ⁿ', 'N': 'ᴺ', 'i': 'ⁱ', 'k': 'ᵏ', 'm': 'ᵐ',
};

const SUBSCRIPTS: Record<string, string> = {
  '0': '₀', '1': '₁', '2': '₂', '3': '₃', '4': '₄',
  '5': '₅', '6': '₆', '7': '₇', '8': '₈', '9': '₉',
  '+': '₊', '-': '₋', '=': '₌', '(': '₍', ')': '₎',
  'a': 'ₐ', 'e': 'ₑ', 'o': 'ₒ', 'x': 'ₓ', 'n': 'ₙ', 'N': 'ₙ',
};

export function toSuperscript(str: string): string {
  return str.split('').map((c) => SUPERSCRIPTS[c] || c).join('');
}

export function toSubscript(str: string): string {
  return str.split('').map((c) => SUBSCRIPTS[c] || c).join('');
}

// ── Math & LaTeX Clean Formatting Engine ──────────────────────────────────────
export function cleanMathText(content: string): string {
  if (!content) return '';
  let s = content;

  // Unescape double backslashes that originate from encoded string literals
  s = s.replace(/\\\\/g, '\\');

  // Text / style wrappers unwrap: \text{foo} -> foo, \mathbf{foo} -> foo
  s = s.replace(/\\text\{([^}]+)\}/g, '$1');
  s = s.replace(/\\mathbf\{([^}]+)\}/g, '$1');
  s = s.replace(/\\mathit\{([^}]+)\}/g, '$1');
  s = s.replace(/\\mathrm\{([^}]+)\}/g, '$1');
  s = s.replace(/\\mathcal\{([^}]+)\}/g, '$1');
  // Escaped underscore: \_ -> _
  s = s.replace(/\\_/g, '_');

  // Arrows (Long & standard, with CR escape healing)
  s = s.replace(/\\longrightarrow|\r?ongrightarrow/g, '⟶');
  s = s.replace(/\\longleftarrow|\r?ongleftarrow/g, '⟵');
  s = s.replace(/\\rightarrow|\r?ightarrow|\\to\b/g, '→');
  s = s.replace(/\\leftarrow|\r?eftarrow/g, '←');
  s = s.replace(/\\leftrightarrow/g, '↔');
  s = s.replace(/\\Longleftrightarrow/g, '⟺');
  s = s.replace(/\\Longrightarrow/g, '⟹');
  s = s.replace(/\\Longleftarrow/g, '⟸');
  s = s.replace(/\\Rightarrow/g, '⇒');
  s = s.replace(/\\Leftarrow/g, '⇐');
  s = s.replace(/\\Leftrightarrow/g, '⇔');

  // Inequalities & comparisons
  s = s.replace(/\\le\b|\\leq\b/g, '≤');
  s = s.replace(/\\ge\b|\\geq\b/g, '≥');
  s = s.replace(/\\neq\b|\\ne\b/g, '≠');
  s = s.replace(/\\approx\b/g, '≈');
  s = s.replace(/\\equiv\b/g, '≡');
  s = s.replace(/\\ll\b/g, '≪');
  s = s.replace(/\\gg\b/g, '≫');

  // Arithmetic & operators
  s = s.replace(/\\times/g, '×');
  s = s.replace(/\\cdot/g, '·');
  s = s.replace(/\\pm/g, '±');
  s = s.replace(/\\mp/g, '∓');
  s = s.replace(/\\div/g, '÷');

  // Logarithms & functions
  s = s.replace(/\\log_\{?32\}?/g, 'log₃₂');
  s = s.replace(/\\log_\{?2\}?/g, 'log₂');
  s = s.replace(/\\log_\{?10\}?/g, 'log₁₀');
  s = s.replace(/\\log_\{?(\d+)\}?/g, (_, n) => 'log' + toSubscript(n));
  s = s.replace(/\\log\b/g, 'log');
  s = s.replace(/\\ln\b/g, 'ln');

  // Powers / Superscripts
  s = s.replace(/\^\{?2\}?\b/g, '²');
  s = s.replace(/\^\{?3\}?\b/g, '³');
  s = s.replace(/\^\{?N\}?\b/g, 'ᴺ');
  s = s.replace(/\^\{?k\}?\b/g, 'ᵏ');
  s = s.replace(/\^\{?(\d+)\}?/g, (_, n) => toSuperscript(n));

  // Ellipsis & Set symbols
  s = s.replace(/\\dots|\\ldots/g, '…');
  s = s.replace(/\\in\b/g, '∈');
  s = s.replace(/\\notin\b/g, '∉');
  s = s.replace(/\\forall\b/g, '∀');
  s = s.replace(/\\exists\b/g, '∃');
  s = s.replace(/\\mid\b/g, '|');
  s = s.replace(/\\land\b/g, '∧');
  s = s.replace(/\\lor\b/g, '∨');
  s = s.replace(/\\\{/g, '{');
  s = s.replace(/\\\}/g, '}');

  // Clean any remaining backslashes preceding command names
  s = s.replace(/\\([a-zA-Z]+)/g, '$1');

  return s.trim();
}

// ── Plain Text Typography Formatter ──────────────────────────────────────────
export function formatPlainTextSymbols(str: string): string {
  if (!str) return '';
  return str
    .replace(/-->/g, '⟶')
    .replace(/\s+->\s+/g, ' → ')
    .replace(/<->/g, '↔')
    .replace(/==>/g, '⟹')
    .replace(/\s+=>\s+/g, ' ⇒ ')
    .replace(/<==/g, '⟸')
    .replace(/<-\s+/g, '← ');
}

// ── Math Expression Guard (Distinguishes math mode from standalone currency) ──
export function isMathExpression(raw: string): boolean {
  const trimmed = raw.trim();
  if (!trimmed) return false;

  // Big-O complexity (e.g., O(1), O(N), O(\log N), O(N^2))
  if (/^O\(.+\)$/i.test(trimmed)) return true;

  // LaTeX backslash macros & healed arrow escapes
  if (/(\\rightarrow|\r?ightarrow|\\longrightarrow|\r?ongrightarrow|\\leftrightarrow|\\leftarrow|\r?eftarrow|\\longleftarrow|\r?ongleftarrow|\\to|\\le|\\leq|\\ge|\\geq|\\neq|\\ne|\\approx|\\times|\\cdot|\\log|\\ln|\\mathbf|\\text|\\mathit|\\mathrm|\\mathcal|\\dots|\\in|\\notin|\\forall|\\exists|\\mid|\\land|\\lor|\\pm|\\mp|\\div|\\equiv)\b/.test(trimmed) || /\\\{|\\}/.test(trimmed)) {
    return true;
  }

  // Math symbols / powers
  if (/[\^≤≥≠≈×·±÷⟶→↔⟵←∈∉∀∃∧∨]/.test(trimmed)) return true;

  // Relations & boundaries (e.g. "< MaxFailures", ">= MaxFailures", "> 64", "< 32")
  if (/^[<>≤≥]=?\s*[A-Za-z0-9_]+$/.test(trimmed)) return true;

  // Single mathematical variables (e.g. $N$, $R$, $K$)
  if (/^[A-Z]$/.test(trimmed)) return true;

  // Arithmetic formulas (e.g. "5 \times 16 = 80", "100 >= 80")
  if (/^\d+\s*[\times*+\-\/=<≤≥]\s*\d+/.test(trimmed)) return true;

  return false;
}

// ── Display Math Block Component ─────────────────────────────────────────────
export function DisplayMathBlock({
  mathContent,
  isDark,
}: {
  mathContent: string;
  isDark: boolean;
}) {
  const clean = cleanMathText(mathContent);

  // If the math content represents a linear pipeline with arrows (e.g. wait_for_stream ⟶ wait_for_sasl)
  if (/⟶|→|↔/.test(clean)) {
    const steps = clean.split(/\s*(?:⟶|→)\s*/);
    return (
      <div
        className="my-4 p-3.5 rounded-2xl border shadow-sm flex flex-wrap items-center justify-center gap-2 overflow-x-auto"
        style={{
          borderColor: isDark ? 'rgba(102, 113, 106, 0.35)' : 'rgba(81, 91, 85, 0.25)',
          background: isDark ? 'rgba(102, 113, 106, 0.08)' : 'rgba(81, 91, 85, 0.04)',
        }}
      >
        {steps.map((step, sIdx) => (
          <React.Fragment key={sIdx}>
            <span
              className="px-3 py-1.5 rounded-xl text-xs font-mono font-bold tracking-tight shadow-xs transition-transform hover:scale-105"
              style={{
                background: isDark ? 'rgba(255, 255, 255, 0.08)' : 'rgba(255, 255, 255, 0.90)',
                color: isDark ? '#dde1d9' : '#1a2420',
                border: isDark ? '1px solid rgba(102, 113, 106, 0.35)' : '1px solid rgba(81, 91, 85, 0.25)',
              }}
            >
              {step}
            </span>
            {sIdx < steps.length - 1 && (
              <span
                className="text-sm font-bold mx-1 select-none"
                style={{ color: isDark ? '#9aa59d' : '#515b55' }}
              >
                ⟶
              </span>
            )}
          </React.Fragment>
        ))}
      </div>
    );
  }

  // Standard Display Math
  return (
    <div
      className="my-4 p-3.5 rounded-2xl border shadow-sm text-center font-mono text-xs sm:text-sm font-bold overflow-x-auto"
      style={{
        borderColor: isDark ? 'rgba(102, 113, 106, 0.35)' : 'rgba(81, 91, 85, 0.25)',
        background: isDark ? 'rgba(102, 113, 106, 0.08)' : 'rgba(81, 91, 85, 0.04)',
        color: isDark ? '#eceee8' : '#1a2420',
      }}
    >
      {clean}
    </div>
  );
}

// ── Inline Markdown Renderer (Bold, Inline Code, Italics, Links, Math, Arrows) ─
export function renderInlineContent(text?: string | null, isDark: boolean = true): React.ReactNode {
  if (!text) return null;

  // Regex splits on:
  // 1. Inline code (`...`)
  // 2. Display math ($$...$$)
  // 3. Inline math ($...$)
  // 4. Bold (**...**)
  // 5. Italics (*...*)
  // 6. Markdown links ([text](url))
  const regex = /(`[^`]+`|\$\$[^\$]+?\$\$|\$[^\$\n]+?\$|\*\*[^*]+?\*\*|\*[^*]+?\*|\[[^\]]+\]\([^)]+\))/g;
  const parts = text.split(regex);

  return parts.map((part, idx) => {
    if (!part) return null;

    // 1. Inline code (`...`)
    if (part.startsWith('`') && part.endsWith('`') && part.length >= 2) {
      const codeVal = part.slice(1, -1);
      return (
        <code
          key={idx}
          className="px-1.5 py-0.5 rounded text-xs font-mono font-semibold inline [word-break:normal] [overflow-wrap:break-word] break-words mx-0.5"
          style={{
            background: isDark ? 'rgba(102, 113, 106,0.22)' : 'rgba(81, 91, 85,0.12)',
            color: isDark ? '#dde1d9' : '#1a2420',
            border: isDark ? '1px solid rgba(102, 113, 106,0.35)' : '1px solid rgba(81, 91, 85,0.28)',
            fontVariantLigatures: 'none',
            fontFeatureSettings: '"liga" 0, "calt" 0, "zero" 1',
          }}
        >
          {codeVal}
        </code>
      );
    }

    // 2. Display Math ($$...$$)
    if (part.startsWith('$$') && part.endsWith('$$') && part.length >= 4) {
      const inner = part.slice(2, -2);
      const clean = cleanMathText(inner);
      return (
        <span
          key={idx}
          className="my-1.5 px-3 py-1 rounded-xl border inline-flex items-center gap-2 font-mono text-xs font-bold shadow-xs align-middle"
          style={{
            borderColor: isDark ? 'rgba(102, 113, 106, 0.40)' : 'rgba(81, 91, 85, 0.30)',
            background: isDark ? 'rgba(102, 113, 106, 0.12)' : 'rgba(81, 91, 85, 0.06)',
            color: isDark ? '#dde1d9' : '#1a2420',
          }}
        >
          {clean}
        </span>
      );
    }

    // 3. Inline Math ($...$)
    if (part.startsWith('$') && part.endsWith('$') && part.length >= 2) {
      const inner = part.slice(1, -1);
      if (isMathExpression(inner)) {
        const clean = cleanMathText(inner);

        // Algorithmic Complexity Badge (e.g. O(1), O(log N), O(N))
        if (/^O\(.+\)$/i.test(clean)) {
          return (
            <span
              key={idx}
              className="px-1.5 py-0.5 mx-0.5 rounded text-xs font-mono font-bold tracking-tight inline-flex items-center align-baseline shadow-xs"
              style={{
                background: isDark ? 'rgba(154, 165, 157, 0.16)' : 'rgba(81, 91, 85, 0.12)',
                color: isDark ? '#9aa59d' : '#515b55',
                border: isDark ? '1px solid rgba(154, 165, 157, 0.32)' : '1px solid rgba(81, 91, 85, 0.25)',
              }}
            >
              {clean}
            </span>
          );
        }

        // Standalone Arrow (e.g. →, ⟶, ↔, ⇒)
        if (/^(?:→|⟶|↔|⟵|←|⇒|⟹|⇔|⟺)$/.test(clean)) {
          return (
            <span
              key={idx}
              className="inline-block mx-1.5 font-bold align-baseline transition-transform"
              style={{
                color: isDark ? '#9aa59d' : '#515b55',
                fontSize: '1.1em',
              }}
            >
              {clean}
            </span>
          );
        }

        // Inequality / Comparison (e.g. ≤ 32, ≥ MaxFailures, < 64)
        if (/[≤≥<>≠≈]/.test(clean)) {
          return (
            <span
              key={idx}
              className="px-1.5 py-0.5 mx-0.5 rounded text-xs font-mono font-semibold inline-flex items-center align-baseline"
              style={{
                background: isDark ? 'rgba(154, 165, 157, 0.14)' : 'rgba(26, 36, 32, 0.07)',
                color: isDark ? '#eceee8' : '#1a2420',
                border: isDark ? '1px solid rgba(154, 165, 157, 0.22)' : '1px solid rgba(26, 36, 32, 0.14)',
              }}
            >
              {clean}
            </span>
          );
        }

        // General Math Variable or Expression (e.g. N, R, 5 × 16 = 80 bytes)
        return (
          <span
            key={idx}
            className="px-1 py-0.5 mx-0.5 rounded text-xs font-mono font-semibold italic inline-flex items-center align-baseline"
            style={{
              background: isDark ? 'rgba(102, 113, 106, 0.12)' : 'rgba(81, 91, 85, 0.08)',
              color: isDark ? '#dde1d9' : '#26302b',
            }}
          >
            {clean}
          </span>
        );
      }
    }

    // 4. Bold text (**...**)
    if (part.startsWith('**') && part.endsWith('**') && part.length >= 4) {
      const inner = part.slice(2, -2);
      return (
        <strong
          key={idx}
          className="font-bold"
          style={{
            color: isDark ? '#FFFFFF' : '#121915',
            fontWeight: 700,
          }}
        >
          {renderInlineContent(inner, isDark)}
        </strong>
      );
    }

    // 5. Italics text (*...*)
    if (part.startsWith('*') && part.endsWith('*') && part.length >= 3 && !part.startsWith('**')) {
      const inner = part.slice(1, -1);
      return (
        <em
          key={idx}
          className="italic"
          style={{
            color: isDark ? '#c6ccc2' : '#3a433e',
          }}
        >
          {renderInlineContent(inner, isDark)}
        </em>
      );
    }

    // 6. Markdown link ([text](url))
    const linkMatch = part.match(/^\[([^\]]+)\]\(([^)]+)\)$/);
    if (linkMatch) {
      return (
        <a
          key={idx}
          href={linkMatch[2]}
          target="_blank"
          rel="noopener noreferrer"
          className="underline underline-offset-2 hover:opacity-80 transition-opacity font-medium"
          style={{ color: isDark ? '#9aa59d' : '#515b55' }}
        >
          {renderInlineContent(linkMatch[1], isDark)}
        </a>
      );
    }

    // 7. Plain text fallback (formatted typography symbols)
    return <React.Fragment key={idx}>{formatPlainTextSymbols(part)}</React.Fragment>;
  });
}

// ── Callout Configuration & Theme Specs ──────────────────────────────────────
interface CalloutConfig {
  icon: React.ComponentType<{ className?: string; style?: React.CSSProperties }>;
  label: string;
  borderColor: string;
  accentBarColor: string;
  bgLight: string;
  bgDark: string;
  titleColorLight: string;
  titleColorDark: string;
  iconColorLight: string;
  iconColorDark: string;
}

// ── Callout Header Guard ─────────────────────────────────────────────────────
export function isCalloutHeader(lineStr?: string | null): boolean {
  if (!lineStr) return false;
  return /^>\s*\[!(warning|caution|important|danger|tip|note|abstract|info)\]/i.test(lineStr.trim());
}

function getCalloutConfig(type: string, isDark: boolean): CalloutConfig {
  switch (type.toLowerCase()) {
    case 'warning':
    case 'caution':
      return {
        icon: AlertTriangle,
        label: 'Warning',
        borderColor: isDark ? 'rgba(169, 5, 51, 0.45)' : 'rgba(138, 4, 41, 0.40)',
        accentBarColor: isDark ? '#a90533' : '#8a0429',
        bgLight: 'rgba(248, 225, 231, 0.45)',
        bgDark: 'rgba(169, 5, 51, 0.08)',
        titleColorLight: '#6e0321',
        titleColorDark: '#e2557a',
        iconColorLight: '#8a0429',
        iconColorDark: '#a90533',
      };
    case 'important':
    case 'danger':
      return {
        icon: ShieldAlert,
        label: 'Important',
        borderColor: isDark ? 'rgba(196, 50, 31, 0.45)' : 'rgba(180, 35, 24, 0.40)',
        accentBarColor: isDark ? '#f0705f' : '#b42318',
        bgLight: 'rgba(251, 228, 223, 0.45)',
        bgDark: 'rgba(196, 50, 31, 0.08)',
        titleColorLight: '#912018',
        titleColorDark: '#f0705f',
        iconColorLight: '#b42318',
        iconColorDark: '#f0705f',
      };
    case 'tip':
      return {
        icon: Zap,
        label: 'Pro Tip',
        borderColor: isDark ? 'rgba(47, 125, 79, 0.45)' : 'rgba(39, 107, 67, 0.40)',
        accentBarColor: isDark ? '#2f7d4f' : '#276b43',
        bgLight: 'rgba(219, 239, 226, 0.45)',
        bgDark: 'rgba(47, 125, 79, 0.08)',
        titleColorLight: '#20573a',
        titleColorDark: '#62c08a',
        iconColorLight: '#276b43',
        iconColorDark: '#62c08a',
      };
    case 'abstract':
    case 'note':
    case 'info':
    default:
      return {
        icon: BookOpen,
        label: 'Note',
        borderColor: isDark ? 'rgba(102, 113, 106, 0.45)' : 'rgba(81, 91, 85, 0.35)',
        accentBarColor: isDark ? '#66716a' : '#515b55',
        bgLight: 'rgba(236, 238, 232, 0.45)',
        bgDark: 'rgba(102, 113, 106, 0.08)',
        titleColorLight: '#3a433e',
        titleColorDark: '#9aa59d',
        iconColorLight: '#515b55',
        iconColorDark: '#9aa59d',
      };
  }
}

// ── Sub-Content Renderer for Callout & Blockquote Bodies ──────────────────────
function renderSubContent(subLines: string[], isDark: boolean): React.ReactNode[] {
  const result: React.ReactNode[] = [];
  let k = 0;
  while (k < subLines.length) {
    const sLine = subLines[k];

    if (sLine.trim().startsWith('```')) {
      const codeLines: string[] = [];
      k++;
      while (k < subLines.length && !subLines[k].trim().startsWith('```')) {
        codeLines.push(subLines[k]);
        k++;
      }
      result.push(
        <div key={`sub-code-${k}`} className="my-2.5 rounded-lg overflow-hidden shadow-sm">
          <ErlangCodeBlock code={codeLines.join('\n')} isDark={isDark} />
        </div>
      );
      k++; // Skip the closing ```
      continue;
    } else if (/^\s*[-*]\s+/.test(sLine)) {
      const items: string[] = [];
      while (k < subLines.length && /^\s*[-*]\s+/.test(subLines[k])) {
        items.push(subLines[k].replace(/^\s*[-*]\s+/, ''));
        k++;
      }
      result.push(
        <ul
          key={`sub-ul-${k}`}
          className="ml-4 text-xs mb-1.5 list-disc leading-relaxed font-normal space-y-1"
          style={{ color: isDark ? '#dde1d9' : '#26302b' }}
        >
          {items.map((it, idx) => (
            <li key={`sub-li-${k}-${idx}`} className="break-words [overflow-wrap:break-word] [word-break:normal]">{renderInlineContent(it, isDark)}</li>
          ))}
        </ul>
      );
      continue;
    } else if (/^\s*\d+\.\s+/.test(sLine)) {
      const firstM = sLine.match(/^\s*(\d+)\.\s+(.*)$/);
      const startNum = firstM ? parseInt(firstM[1], 10) : 1;
      const items: { num: number; text: string }[] = [];
      while (k < subLines.length && /^\s*\d+\.\s+/.test(subLines[k])) {
        const m = subLines[k].match(/^\s*(\d+)\.\s+(.*)$/);
        if (m) items.push({ num: parseInt(m[1], 10), text: m[2] });
        k++;
      }
      result.push(
        <ol
          key={`sub-ol-${k}`}
          start={startNum}
          className="ml-4 text-xs mb-1.5 list-decimal leading-relaxed font-medium space-y-1"
          style={{ color: isDark ? '#dde1d9' : '#26302b' }}
        >
          {items.map((it, idx) => (
            <li key={`sub-oli-${k}-${idx}`} value={it.num} className="break-words [overflow-wrap:break-word] [word-break:normal]">
              {renderInlineContent(it.text, isDark)}
            </li>
          ))}
        </ol>
      );
      continue;
    } else if (sLine.trim() === '') {
      result.push(<div key={`sub-sp-${k}`} className="h-1.5" />);
    } else {
      result.push(
        <p
          key={`sub-p-${k}`}
          className="text-xs leading-relaxed mb-1.5 font-normal break-words [overflow-wrap:break-word] [word-break:normal]"
          style={{ color: isDark ? '#dde1d9' : '#26302b' }}
        >
          {renderInlineContent(sLine, isDark)}
        </p>
      );
    }
    k++;
  }
  return result;
}

// ── Callout Alert Component ──────────────────────────────────────────────────
export function MarkdownCallout({
  type,
  title,
  bodyLines,
  isDark,
}: {
  type: string;
  title: string;
  bodyLines: string[];
  isDark: boolean;
}) {
  const cfg = getCalloutConfig(type, isDark);
  const IconComponent = cfg.icon;

  return (
    <div
      className="my-3.5 p-3.5 rounded-2xl border border-l-4 shadow-sm transition-all"
      style={{
        borderColor: cfg.borderColor,
        borderLeftColor: cfg.accentBarColor,
        background: isDark ? cfg.bgDark : cfg.bgLight,
      }}
    >
      <div
        className="flex items-center gap-2 mb-2 pb-1.5 border-b"
        style={{ borderColor: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.08)' }}
      >
        <div
          className="p-1 rounded-md flex items-center justify-center flex-shrink-0"
          style={{
            background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(255,255,255,0.60)',
            color: isDark ? cfg.iconColorDark : cfg.iconColorLight,
          }}
        >
          <IconComponent className="w-4 h-4 flex-shrink-0" />
        </div>
        <div className="flex items-center gap-2 flex-wrap min-w-0">
          <span
            className="text-[10px] font-extrabold px-1.5 py-0.5 rounded flex-shrink-0"
            style={{
              background: isDark ? 'rgba(255,255,255,0.08)' : 'rgba(26, 36, 32,0.06)',
              color: isDark ? cfg.titleColorDark : cfg.titleColorLight,
            }}
          >
            {cfg.label}
          </span>
          {title && (
            <span
              className="text-xs font-bold break-words leading-snug min-w-0"
              style={{ color: isDark ? cfg.titleColorDark : cfg.titleColorLight }}
            >
              {renderInlineContent(title, isDark)}
            </span>
          )}
        </div>
      </div>
      <div className="callout-body pl-0.5 break-words [overflow-wrap:break-word] [word-break:normal] min-w-0">
        {renderSubContent(bodyLines, isDark)}
      </div>
    </div>
  );
}

// ── Table Cell Splitter (Preserves inline code pipes & escaped pipes) ─────────
export function splitTableCells(rowStr: string): string[] {
  let str = rowStr.trim();
  if (str.startsWith('|')) str = str.slice(1);
  if (str.endsWith('|')) str = str.slice(0, -1);

  const cells: string[] = [];
  let current = '';
  let inBacktick = false;

  for (let idx = 0; idx < str.length; idx++) {
    const char = str[idx];
    if (char === '`') {
      inBacktick = !inBacktick;
      current += char;
    } else if (char === '\\' && idx + 1 < str.length && str[idx + 1] === '|') {
      current += '|';
      idx++;
    } else if (char === '|' && !inBacktick) {
      cells.push(current.trim());
      current = '';
    } else {
      current += char;
    }
  }
  cells.push(current.trim());
  return cells;
}

// ── Glassmorphic Table Component ─────────────────────────────────────────────
export function MarkdownTable({
  headers,
  alignments,
  rows,
  isDark,
}: {
  headers: string[];
  alignments: Array<'left' | 'center' | 'right'>;
  rows: string[][];
  isDark: boolean;
}) {
  return (
    <div
      className="my-4 w-full overflow-x-auto rounded-2xl border shadow-sm transition-all [webkit-overflow-scrolling:touch]"
      style={{
        borderColor: isDark ? 'rgba(255,255,255,0.12)' : 'rgba(26, 36, 32,0.12)',
        background: isDark ? 'rgba(26, 36, 32,0.50)' : 'rgba(255,255,255,0.65)',
      }}
    >
      <table className="min-w-full w-max text-left text-xs border-collapse">
        <thead
          style={{
            background: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(236, 238, 232,0.90)',
            borderBottom: isDark ? '1px solid rgba(255,255,255,0.12)' : '1px solid rgba(26, 36, 32,0.12)',
          }}
        >
          <tr>
            {headers.map((h, hIdx) => (
              <th
                key={hIdx}
                className="px-4 py-3 font-bold text-[11px] whitespace-nowrap [&_code]:whitespace-nowrap [&_code]:break-normal"
                style={{
                  textAlign: alignments[hIdx] || 'left',
                  color: isDark ? '#f6f7f3' : '#1a2420',
                }}
              >
                {renderInlineContent(h, isDark)}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((row, rIdx) => (
            <tr
              key={rIdx}
              className="transition-colors border-b last:border-b-0 hover:bg-violet-500/5"
              style={{
                borderColor: isDark ? 'rgba(255,255,255,0.06)' : 'rgba(26, 36, 32,0.06)',
                background:
                  rIdx % 2 === 1
                    ? isDark
                      ? 'rgba(255,255,255,0.02)'
                      : 'rgba(246, 247, 243,0.50)'
                    : 'transparent',
              }}
            >
              {row.map((cell, cIdx) => (
                <td
                  key={cIdx}
                  className="px-3.5 sm:px-4 py-2.5 sm:py-3 leading-relaxed font-normal align-top text-xs min-w-[120px] max-w-[420px] break-words [overflow-wrap:break-word] [word-break:normal] [&_code]:whitespace-nowrap [&_code]:break-normal"
                  style={{
                    textAlign: alignments[cIdx] || 'left',
                    color: isDark ? '#dde1d9' : '#26302b',
                  }}
                >
                  {renderInlineContent(cell, isDark)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

// ── Complete BeamMarkdownRenderer Component ──────────────────────────────────
export function BeamMarkdownRenderer({ md, isDark: explicitDark }: { md: string; isDark?: boolean }) {
  const storeTheme = useWorkspaceStore((s) => s.theme);
  const isDark = explicitDark !== undefined ? explicitDark : storeTheme === 'dark';

  if (!md) return null;

  // Normalize CRLF to LF while healing any JS carriage-return escapes (\r+ightarrow -> \rightarrow)
  const cleanMd = md
    .replace(/\r(?=ightarrow)/g, '\\r')
    .replace(/\r(?=ongrightarrow)/g, '\\l')
    .replace(/\r\n/g, '\n')
    .replace(/\r/g, '\n');
  const lines = cleanMd.split('\n');
  const elements: React.ReactNode[] = [];
  let i = 0;

  while (i < lines.length) {
    const line = lines[i];

    // 1. Code Blocks (```erlang, ```xml, ``` or indented ```)
    const trimmedForCode = line.trim();
    if (trimmedForCode.startsWith('```')) {
      const codeLines: string[] = [];
      i++;
      while (i < lines.length && !lines[i].trim().startsWith('```')) {
        codeLines.push(lines[i]);
        i++;
      }
      // Calculate min indentation for non-empty lines to dedent cleanly
      const minIndent = codeLines
        .filter((l) => l.trim().length > 0)
        .reduce((min, l) => {
          const match = l.match(/^(\s*)/);
          const len = match ? match[1].length : 0;
          return Math.min(min, len);
        }, Infinity);

      const dedentedCode =
        minIndent < Infinity && minIndent > 0
          ? codeLines.map((l) => (l.length >= minIndent ? l.slice(minIndent) : l)).join('\n')
          : codeLines.join('\n');

      elements.push(
        <div key={`code-wrap-${i}`} className="my-3 min-w-0 max-w-full overflow-hidden">
          <ErlangCodeBlock key={`code-${i}`} code={dedentedCode} isDark={isDark} />
        </div>
      );
      i++;
      continue;
    }

    // 2. Display Math Blocks ($$ ... $$)
    const trimmedForMath = line.trim();
    if (trimmedForMath.startsWith('$$')) {
      if (trimmedForMath.endsWith('$$') && trimmedForMath.length > 4) {
        const mathContent = trimmedForMath.slice(2, -2);
        elements.push(
          <DisplayMathBlock key={`math-blk-${i}`} mathContent={mathContent} isDark={isDark} />
        );
        i++;
        continue;
      }

      // Multi-line $$ ... $$
      const mathLines: string[] = [trimmedForMath.slice(2)];
      i++;
      while (i < lines.length && !lines[i].trim().endsWith('$$')) {
        mathLines.push(lines[i]);
        i++;
      }
      if (i < lines.length) {
        mathLines.push(lines[i].trim().slice(0, -2));
        i++;
      }
      elements.push(
        <DisplayMathBlock key={`math-blk-${i}`} mathContent={mathLines.join(' ')} isDark={isDark} />
      );
      continue;
    }

    // 3. Headings
    if (line.startsWith('## ')) {
      elements.push(
        <h2
          key={`h2-${i}`}
          className="text-base font-extrabold mt-6 mb-2 tracking-tight"
          style={{ color: isDark ? '#f6f7f3' : '#121915' }}
        >
          {renderInlineContent(line.slice(3), isDark)}
        </h2>
      );
      i++;
      continue;
    }

    if (line.startsWith('### ')) {
      elements.push(
        <h3
          key={`h3-${i}`}
          className="text-sm font-bold mt-4 mb-1.5"
          style={{ color: isDark ? '#eceee8' : '#1a2420' }}
        >
          {renderInlineContent(line.slice(4), isDark)}
        </h3>
      );
      i++;
      continue;
    }

    if (line.startsWith('#### ')) {
      elements.push(
        <h4
          key={`h4-${i}`}
          className="text-xs font-bold mt-3 mb-1"
          style={{ color: isDark ? '#c6ccc2' : '#3a433e' }}
        >
          {renderInlineContent(line.slice(5), isDark)}
        </h4>
      );
      i++;
      continue;
    }

    // 3. Tables (| Col 1 | Col 2 |)
    const trimmedLine = line.trim();
    if (trimmedLine.startsWith('|') && trimmedLine.endsWith('|')) {
      if (
        i + 1 < lines.length &&
        lines[i + 1].trim().startsWith('|') &&
        lines[i + 1].trim().endsWith('|') &&
        /^\|[\s\-:|]+\|$/.test(lines[i + 1].trim()) &&
        lines[i + 1].includes('-')
      ) {
        const headerRow = splitTableCells(line);
        const sepRow = splitTableCells(lines[i + 1]);

        const alignments: Array<'left' | 'center' | 'right'> = sepRow.map((c) => {
          if (c.startsWith(':') && c.endsWith(':')) return 'center';
          if (c.endsWith(':')) return 'right';
          return 'left';
        });

        const rows: string[][] = [];
        i += 2;
        while (i < lines.length && lines[i].trim().startsWith('|') && lines[i].trim().endsWith('|')) {
          const cells = splitTableCells(lines[i]);
          rows.push(cells);
          i++;
        }

        elements.push(
          <MarkdownTable
            key={`table-${i}`}
            headers={headerRow}
            alignments={alignments}
            rows={rows}
            isDark={isDark}
          />
        );
        continue;
      }
    }

    // 4. Blockquotes & Callouts (> [!warning], etc.)
    if (line.trim().startsWith('>')) {
      const bqLines: string[] = [];
      while (i < lines.length) {
        const currentTrim = lines[i].trim();

        // If a callout is already accumulating lines and we encounter a new callout header, break immediately
        if (bqLines.length > 0 && isCalloutHeader(currentTrim)) {
          break;
        }

        if (currentTrim.startsWith('>')) {
          // If this is an empty '>' line and the next line starts a new callout header, don't swallow
          if (currentTrim === '>' && i + 1 < lines.length && isCalloutHeader(lines[i + 1])) {
            i++;
            break;
          }
          bqLines.push(lines[i].replace(/^\s*>\s?/, ''));
          i++;
          continue;
        }

        if (currentTrim === '') {
          // If the next line starts a new callout header, terminate current callout
          if (i + 1 < lines.length && isCalloutHeader(lines[i + 1])) {
            break;
          }
          // If the next line continues standard blockquote text
          if (i + 1 < lines.length && lines[i + 1].trim().startsWith('>')) {
            bqLines.push('');
            i++;
            continue;
          } else {
            break;
          }
        }

        // Neither '>' nor empty line inside blockquote
        break;
      }

      const firstLine = (bqLines[0] || '').trim();
      const calloutMatch = firstLine.match(
        /^\[!(warning|caution|important|danger|tip|note|abstract|info)\](?:\s+(.*))?$/i
      );

      if (calloutMatch) {
        const calloutType = calloutMatch[1].toLowerCase();
        const calloutTitle = calloutMatch[2]?.trim() || '';
        const bodyLines = bqLines.slice(1);
        elements.push(
          <MarkdownCallout
            key={`callout-${i}`}
            type={calloutType}
            title={calloutTitle}
            bodyLines={bodyLines}
            isDark={isDark}
          />
        );
      } else {
        // Standard non-callout blockquote
        elements.push(
          <blockquote
            key={`bq-${i}`}
            className="border-l-4 pl-4 py-2.5 my-3 text-xs leading-relaxed rounded-r-xl"
            style={{
              borderColor: isDark ? '#9aa59d' : '#515b55',
              color: isDark ? '#dde1d9' : '#1a2420',
              background: isDark ? 'rgba(102, 113, 106,0.10)' : 'rgba(81, 91, 85,0.05)',
            }}
          >
            {renderSubContent(bqLines, isDark)}
          </blockquote>
        );
      }
      continue;
    }

    // 5. Unordered Lists
    if (/^\s*[-*]\s+/.test(line)) {
      const listItems: string[] = [];
      while (i < lines.length && /^\s*[-*]\s+/.test(lines[i])) {
        listItems.push(lines[i].replace(/^\s*[-*]\s+/, ''));
        i++;
      }
      elements.push(
        <ul
          key={`ul-${i}`}
          className="ml-5 text-sm mb-2 list-disc leading-relaxed font-normal space-y-1.5"
          style={{ color: isDark ? '#dde1d9' : '#1a2420' }}
        >
          {listItems.map((item, idx) => (
            <li key={`uli-${i}-${idx}`} className="break-words [overflow-wrap:break-word] [word-break:normal]">
              {renderInlineContent(item, isDark)}
            </li>
          ))}
        </ul>
      );
      continue;
    }

    // 6. Ordered Lists
    if (/^\s*\d+\.\s+/.test(line)) {
      const firstMatch = line.match(/^\s*(\d+)\.\s+(.*)$/);
      const startNum = firstMatch ? parseInt(firstMatch[1], 10) : 1;
      const listItems: { num: number; text: string }[] = [];

      while (i < lines.length && /^\s*\d+\.\s+/.test(lines[i])) {
        const m = lines[i].match(/^\s*(\d+)\.\s+(.*)$/);
        if (m) {
          listItems.push({ num: parseInt(m[1], 10), text: m[2] });
        }
        i++;
      }

      elements.push(
        <ol
          key={`ol-${i}`}
          start={startNum}
          className="ml-5 text-sm mb-2 list-decimal leading-relaxed font-medium space-y-1.5"
          style={{ color: isDark ? '#dde1d9' : '#1a2420' }}
        >
          {listItems.map((item, idx) => (
            <li key={`oli-${i}-${idx}`} value={item.num} className="break-words [overflow-wrap:break-word] [word-break:normal]">
              {renderInlineContent(item.text, isDark)}
            </li>
          ))}
        </ol>
      );
      continue;
    }

    // 7. Blank Spacers
    if (line.trim() === '') {
      elements.push(<div key={`sp-${i}`} className="h-2" />);
      i++;
      continue;
    }

    // 8. Regular Paragraphs
    elements.push(
      <p
        key={`p-${i}`}
        className="text-sm leading-relaxed mb-2 font-normal break-words [overflow-wrap:break-word] [word-break:normal]"
        style={{ color: isDark ? '#dde1d9' : '#1a2420' }}
      >
        {renderInlineContent(line, isDark)}
      </p>
    );
    i++;
  }

  return <div className="leading-relaxed break-words [overflow-wrap:break-word] [word-break:normal] min-w-0 max-w-full">{elements}</div>;
}
