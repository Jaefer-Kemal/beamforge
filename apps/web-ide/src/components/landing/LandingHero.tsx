import React from 'react';
import Link from 'next/link';
import { SupervisorPlayground } from './SupervisorPlayground';

export function LandingHero() {
  return (
    <section className="pt-14 pb-20 sm:pt-20 lg:pt-24 lg:pb-28">
      <div className="lp-wrap grid items-center gap-12 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)] lg:gap-16">
        <div>
          <h1 className="lp-h1">
            Processes crash.
            <br />
            Your system doesn&rsquo;t.
          </h1>
          <p className="lp-lede mt-6">
            Learn Erlang and OTP by writing code that a real BEAM compiles, runs and grades. Twelve chapters take
            you from pattern matching to a working XMPP server.
          </p>
          <div className="mt-8 flex flex-wrap gap-3">
            <Link href="/learn/ch01-l01" className="lp-btn lp-btn-primary">
              Start chapter 1
            </Link>
            <Link href="/syllabus" className="lp-btn">
              See the syllabus
            </Link>
          </div>
          <p className="lp-fine mt-4">Chapters 1&ndash;4 are free and need no account.</p>
        </div>

        <div>
          <p className="lp-fine mb-3">Click a process to kill it. Its supervisor brings it back.</p>
          <SupervisorPlayground />
        </div>
      </div>
    </section>
  );
}
