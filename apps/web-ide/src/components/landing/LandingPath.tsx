import React from 'react';
import Link from 'next/link';

/**
 * The five worlds, in order. Lesson counts match the lesson IDs in
 * src/data/chapters/ch01.ts–ch12.ts (87 lessons plus 6 capstone milestones).
 */
const WORLDS = [
  {
    title: 'Terms, patterns and recursion',
    outcome: 'Write loops without loops: pattern matching, guards, accumulators, higher-order functions and bit syntax.',
    chapters: 'Chapters 1–4',
    count: '31 lessons',
  },
  {
    title: 'Processes and messages',
    outcome: 'Spawn processes, pass messages, and decide what happens when one dies, with links, monitors and trapped exits.',
    chapters: 'Chapters 5–6',
    count: '18 lessons',
  },
  {
    title: 'OTP in production',
    outcome: 'Build gen_servers, state machines and supervision trees, plus ETS tables that outlive the process that owns them.',
    chapters: 'Chapters 7–9',
    count: '23 lessons',
  },
  {
    title: 'TCP and wire protocols',
    outcome: 'Accept sockets with backpressure, frame XML over raw TCP, and parse addresses without leaking memory.',
    chapters: 'Chapters 10–11',
    count: '15 lessons',
  },
  {
    title: 'Capstone: an XMPP server',
    outcome: 'Put a stream parser, session registry, connection state machine and router under one supervisor.',
    chapters: 'Chapter 12',
    count: '6 milestones',
  },
];

export function LandingPath() {
  return (
    <section id="path" className="lp-section scroll-mt-16">
      <div className="lp-wrap">
        <div className="max-w-3xl">
          <h2 className="lp-h2">Twelve chapters, taken in order.</h2>
          <p className="lp-body mt-5">
            Each lesson builds on the one before it, so later chapters open as you finish earlier ones.
          </p>
        </div>

        <ol className="mt-12 border-b" style={{ borderColor: 'var(--lp-rule)' }}>
          {WORLDS.map((w, i) => (
            <li key={w.title} className="lp-path-row">
              <span className="lp-path-num" aria-hidden="true">
                {i + 1}
              </span>
              <div className="min-w-0">
                <h3 className="lp-h3">{w.title}</h3>
                <p className="lp-body mt-1">{w.outcome}</p>
              </div>
              <p className="lp-path-meta">
                {w.chapters}
                <br />
                {w.count}
              </p>
            </li>
          ))}
        </ol>

        <p className="mt-8">
          <Link href="/syllabus" className="lp-link">
            See every lesson in the syllabus
          </Link>
        </p>
      </div>
    </section>
  );
}
