'use client';

import React, { useCallback, useEffect, useRef, useState } from 'react';

type Strategy = 'one_for_one' | 'one_for_all' | 'rest_for_one';
type Status = 'up' | 'down' | 'starting';

interface Worker {
  name: string;
  pid: number;
  status: Status;
}

interface LogLine {
  id: number;
  text: string;
  tone: 'crash' | 'restart' | 'info' | 'escalate';
}

const STRATEGIES: Strategy[] = ['one_for_one', 'one_for_all', 'rest_for_one'];

const STRATEGY_NOTES: Record<Strategy, string> = {
  one_for_one: 'Only the process that crashed is restarted.',
  one_for_all: 'When one child crashes, every child is restarted.',
  rest_for_one: 'The crashed child and every child started after it are restarted.',
};

const INITIAL_WORKERS: Worker[] = [
  { name: 'session_registry', pid: 84, status: 'up' },
  { name: 'c2s_listener', pid: 85, status: 'up' },
  { name: 'router', pid: 87, status: 'up' },
  { name: 'offline_spool', pid: 90, status: 'up' },
];

/** Restart intensity, as in a supervisor's {intensity, period} flags. */
const MAX_RESTARTS = 3;
const PERIOD_MS = 10_000;

const pidLabel = (pid: number) => `<0.${pid}.0>`;

export function SupervisorPlayground() {
  const [strategy, setStrategy] = useState<Strategy>('one_for_one');
  const [workers, setWorkers] = useState<Worker[]>(INITIAL_WORKERS);
  const [supPid, setSupPid] = useState(80);
  const [supStatus, setSupStatus] = useState<Status>('up');
  const [log, setLog] = useState<LogLine[]>([
    { id: 0, text: 'chat_sup <0.80.0> started 4 children', tone: 'info' },
  ]);
  const [restartTimes, setRestartTimes] = useState<number[]>([]);
  const [now, setNow] = useState(0);

  const workersRef = useRef(workers);
  workersRef.current = workers;
  const strategyRef = useRef(strategy);
  strategyRef.current = strategy;
  const pidRef = useRef(90);
  const logId = useRef(1);
  const timers = useRef<number[]>([]);
  const busy = useRef(false);
  const interacted = useRef(false);
  const restartsRef = useRef<number[]>([]);

  const nextPid = () => {
    pidRef.current += 1 + Math.floor(Math.random() * 4);
    return pidRef.current;
  };

  const pushLog = useCallback((text: string, tone: LogLine['tone']) => {
    setLog((l) => [...l.slice(-4), { id: logId.current++, text, tone }]);
  }, []);

  const later = (fn: () => void, ms: number) => {
    timers.current.push(window.setTimeout(fn, ms));
  };

  useEffect(() => {
    const t = timers.current;
    return () => t.forEach((id) => window.clearTimeout(id));
  }, []);

  // Keep the restart-intensity meter decaying while there are recent restarts.
  useEffect(() => {
    if (restartTimes.length === 0) return;
    setNow(Date.now());
    const id = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(id);
  }, [restartTimes]);

  const kill = useCallback(
    (index: number, isDemo = false) => {
      if (busy.current) return;
      if (!isDemo) interacted.current = true;
      busy.current = true;

      const current = workersRef.current;
      const victim = current[index];
      const strat = strategyRef.current;
      const t0 = Date.now();

      setWorkers((ws) => ws.map((w, i) => (i === index ? { ...w, status: 'down' } : w)));
      pushLog(`${victim.name} ${pidLabel(victim.pid)} exited: killed`, 'crash');

      restartsRef.current = [...restartsRef.current.filter((t) => t0 - t < PERIOD_MS), t0];
      setRestartTimes(restartsRef.current);

      // Too many restarts in the period: the supervisor gives up and its parent restarts it.
      if (restartsRef.current.length > MAX_RESTARTS) {
        later(() => {
          setWorkers((ws) => ws.map((w) => ({ ...w, status: 'down' })));
          setSupStatus('down');
          pushLog(`chat_sup hit its restart limit (${MAX_RESTARTS} in 10 s) and shut down`, 'escalate');
        }, 450);
        later(() => {
          const newSup = nextPid();
          setSupPid(newSup);
          setSupStatus('starting');
          setWorkers((ws) => ws.map((w) => ({ ...w, pid: nextPid(), status: 'starting' })));
          pushLog(`chat_app restarted chat_sup as ${pidLabel(newSup)} with fresh children`, 'restart');
          restartsRef.current = [];
          setRestartTimes([]);
        }, 1500);
        later(() => {
          setSupStatus('up');
          setWorkers((ws) => ws.map((w) => ({ ...w, status: 'up' })));
          busy.current = false;
        }, 2000);
        return;
      }

      const affected =
        strat === 'one_for_one'
          ? [index]
          : strat === 'one_for_all'
            ? current.map((_, i) => i)
            : current.map((_, i) => i).filter((i) => i >= index);
      const siblings = affected.filter((i) => i !== index);

      if (siblings.length > 0) {
        later(() => {
          setWorkers((ws) => ws.map((w, i) => (siblings.includes(i) ? { ...w, status: 'down' } : w)));
          pushLog(
            `chat_sup stopped ${siblings.map((i) => current[i].name).join(', ')} (${strat})`,
            'info',
          );
        }, 350);
      }

      const restartAt = siblings.length > 0 ? 850 : 550;
      later(() => {
        const fresh: Record<number, number> = {};
        affected.forEach((i) => {
          fresh[i] = nextPid();
        });
        setWorkers((ws) => ws.map((w, i) => (i in fresh ? { ...w, pid: fresh[i], status: 'starting' } : w)));
        pushLog(
          affected.length === 1
            ? `chat_sup restarted ${victim.name} as ${pidLabel(fresh[index])}`
            : `chat_sup restarted ${affected.map((i) => current[i].name).join(', ')}`,
          'restart',
        );
      }, restartAt);
      later(() => {
        setWorkers((ws) => ws.map((w) => (w.status === 'starting' ? { ...w, status: 'up' } : w)));
        busy.current = false;
      }, restartAt + 450);
    },
    [pushLog],
  );

  // One demonstration crash shortly after load, unless the visitor acts first or prefers reduced motion.
  useEffect(() => {
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    if (reduce) return;
    const id = window.setTimeout(() => {
      if (!interacted.current) kill(2, true);
    }, 2800);
    return () => window.clearTimeout(id);
  }, [kill]);

  const changeStrategy = (s: Strategy) => {
    interacted.current = true;
    if (s === strategy) return;
    setStrategy(s);
    pushLog(`chat_sup strategy is now ${s}`, 'info');
  };

  const onRadioKey = (e: React.KeyboardEvent<HTMLDivElement>) => {
    if (!['ArrowRight', 'ArrowLeft', 'ArrowDown', 'ArrowUp'].includes(e.key)) return;
    e.preventDefault();
    const dir = e.key === 'ArrowRight' || e.key === 'ArrowDown' ? 1 : -1;
    const next = STRATEGIES[(STRATEGIES.indexOf(strategy) + dir + STRATEGIES.length) % STRATEGIES.length];
    changeStrategy(next);
    const el = e.currentTarget.querySelector<HTMLButtonElement>(`[data-strategy="${next}"]`);
    el?.focus();
  };

  const recent = restartTimes.filter((t) => now - t < PERIOD_MS).length;

  return (
    <div className="pg">
      <div className="pg-toolbar">
        <span id="pg-strategy-label" className="pg-caption">
          Restart strategy
        </span>
        <div
          role="radiogroup"
          aria-labelledby="pg-strategy-label"
          className="pg-seg"
          onKeyDown={onRadioKey}
        >
          {STRATEGIES.map((s) => (
            <button
              key={s}
              type="button"
              role="radio"
              aria-checked={s === strategy}
              tabIndex={s === strategy ? 0 : -1}
              data-strategy={s}
              className="pg-seg-btn"
              onClick={() => changeStrategy(s)}
            >
              {s}
            </button>
          ))}
        </div>
      </div>
      <p className="pg-note">{STRATEGY_NOTES[strategy]}</p>

      <div className="pg-tree">
        <div className="pg-node pg-root">chat_app</div>
        <div className="pg-stem" aria-hidden="true" />
        <div className={`pg-node pg-sup is-${supStatus}`}>
          chat_sup <span className="pg-pid">{supStatus === 'down' ? 'shut down' : pidLabel(supPid)}</span>
        </div>
        <svg className="pg-branches" viewBox="0 0 100 24" preserveAspectRatio="none" aria-hidden="true">
          <path
            d="M50 0 V10 M12.5 10 H87.5 M12.5 10 V24 M37.5 10 V24 M62.5 10 V24 M87.5 10 V24"
            vectorEffect="non-scaling-stroke"
          />
        </svg>
        <div className="pg-stem pg-stem-mobile" aria-hidden="true" />
        <ul className="pg-workers">
          {workers.map((w, i) => (
            <li key={w.name}>
              <button
                type="button"
                className={`pg-worker is-${w.status}`}
                onClick={() => kill(i)}
                aria-label={`Kill ${w.name}, process ${pidLabel(w.pid)}`}
              >
                <span className="pg-dot" aria-hidden="true" />
                <span className="pg-name">
                  {w.name.split('_').map((part, j, arr) => (
                    <React.Fragment key={j}>
                      {part}
                      {j < arr.length - 1 && (
                        <>
                          _<wbr />
                        </>
                      )}
                    </React.Fragment>
                  ))}
                </span>
                <span className="pg-pid">
                  {w.status === 'down' ? 'killed' : w.status === 'starting' ? 'starting' : pidLabel(w.pid)}
                </span>
              </button>
            </li>
          ))}
        </ul>
      </div>

      <div className="pg-meter">
        <span>
          Restarts in the last 10 s: {recent} of {MAX_RESTARTS} allowed
        </span>
        <span className="pg-meter-bar" aria-hidden="true">
          {Array.from({ length: MAX_RESTARTS }).map((_, i) => (
            <span key={i} className={i < recent ? 'is-on' : ''} />
          ))}
        </span>
      </div>

      <ol className="pg-log" aria-live="polite" aria-label="Supervisor log">
        {log.map((l) => (
          <li key={l.id} className={`is-${l.tone}`}>
            {l.text}
          </li>
        ))}
      </ol>
    </div>
  );
}
