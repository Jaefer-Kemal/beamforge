import React from 'react';
import Link from 'next/link';

export function LandingFooterCTA() {
  return (
    <>
      <section className="lp-section">
        <div className="lp-wrap flex flex-col gap-8 md:flex-row md:items-end md:justify-between">
          <div className="max-w-2xl">
            <h2 className="lp-h2">Start with chapter 1.</h2>
            <p className="lp-body mt-4">
              It runs in your browser. Chapters 1&ndash;4 need no account, and a free account saves your progress from
              chapter 5 on.
            </p>
          </div>
          <Link href="/learn/ch01-l01" className="lp-btn lp-btn-primary self-start md:self-auto">
            Start chapter 1
          </Link>
        </div>
      </section>
      <footer className="border-t py-8" style={{ borderColor: 'var(--lp-rule)' }}>
        <div className="lp-wrap flex flex-col gap-2 text-[0.9rem] sm:flex-row sm:justify-between" style={{ color: 'var(--lp-graphite)' }}>
          <span>BeamForge is MIT licensed.</span>
          <a href="https://github.com/Jaefer-Kemal/beamforge" className="lp-link">
            Source on GitHub
          </a>
        </div>
      </footer>
    </>
  );
}
