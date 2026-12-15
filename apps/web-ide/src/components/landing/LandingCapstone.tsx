import React from 'react';

const MODULES = [
  { name: 'xmpp_sup', role: 'Supervises everything below it with rest_for_one.' },
  { name: 'xmpp_stream_parser', role: 'Turns raw TCP chunks into complete XML stanzas.' },
  { name: 'xmpp_session_registry', role: 'Tracks who is online in ETS and cleans up when a session dies.' },
  { name: 'xmpp_c2s_statem', role: 'Walks each connection through stream setup, authentication and binding.' },
  { name: 'xmpp_router', role: 'Delivers messages and presence, or spools them for offline users.' },
];

export function LandingCapstone() {
  return (
    <section id="capstone" className="lp-section scroll-mt-16">
      <div className="lp-wrap grid gap-12 lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)] lg:gap-16">
        <div>
          <h2 className="lp-h2">The last chapter is a chat server.</h2>
          <p className="lp-body mt-5">
            In chapter 12 you build a working XMPP server from five modules, send real stanzas through it, and
            watch the supervision tree keep sessions alive when parts of it crash.
          </p>
        </div>

        <dl className="border-t" style={{ borderColor: 'var(--lp-rule)' }}>
          {MODULES.map((m) => (
            <div
              key={m.name}
              className="grid gap-1 border-b py-4 sm:grid-cols-[minmax(0,15rem)_minmax(0,1fr)] sm:gap-6"
              style={{ borderColor: 'var(--lp-rule)' }}
            >
              <dt className="lp-mono text-[0.9rem]">{m.name}</dt>
              <dd className="lp-body text-[0.975rem]">{m.role}</dd>
            </div>
          ))}
        </dl>
      </div>
    </section>
  );
}
