import React from 'react';

export function LandingGrader() {
  return (
    <section id="grading" className="lp-section scroll-mt-16">
      <div className="lp-wrap">
        <div className="max-w-3xl">
          <h2 className="lp-h2">Passing the tests isn&rsquo;t enough.</h2>
          <p className="lp-body mt-5">
            Every submission is compiled with <code>erlc</code>, checked against the lesson&rsquo;s rules, run against
            visible and hidden tests, and disassembled. If a loop that should run in constant memory grows the stack,
            the grader points at the instruction that gave it away.
          </p>
        </div>

        <div className="mt-12 grid gap-8 md:grid-cols-2">
          <figure className="min-w-0">
            <figcaption className="lp-h3 mb-3">Body recursion</figcaption>
            <pre className="lp-code">{`sum([]) -> 0;
sum([H | T]) -> H + sum(T).`}</pre>
            <pre className="lp-code mt-2" aria-label="Disassembly of the body-recursive version">
              <span className="c">{'%% beam_disasm, sum/1\n'}</span>
              {'{allocate,1,1}.\n'}
              <span className="hit">{'{call,1,{f,2}}.'}</span>
              {'\n{gc_bif,\'+\',{f,0},1,[{y,0},{x,0}],{x,0}}.\n{deallocate,1}.\nreturn.'}
            </pre>
            <p className="lp-verdict is-bad mt-3">Rejected: the addition still waits after the call, so the stack grows with the list.</p>
          </figure>

          <figure className="min-w-0">
            <figcaption className="lp-h3 mb-3">Tail recursion</figcaption>
            <pre className="lp-code">{`sum(L) -> sum(L, 0).
sum([], Acc) -> Acc;
sum([H | T], Acc) -> sum(T, Acc + H).`}</pre>
            <pre className="lp-code mt-2" aria-label="Disassembly of the tail-recursive version">
              <span className="c">{'%% beam_disasm, sum/2\n'}</span>
              {'{gc_bif,\'+\',{f,0},3,[{x,1},{x,2}],{x,1}}.\n'}
              <span className="ok">{'{call_only,2,{f,4}}.'}</span>
            </pre>
            <p className="lp-verdict is-good mt-3">Accepted: <code>call_only</code> reuses the frame, so memory stays constant.</p>
          </figure>
        </div>
      </div>
    </section>
  );
}
