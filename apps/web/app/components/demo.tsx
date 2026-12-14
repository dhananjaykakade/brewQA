'use client';

import { useEffect, useState } from 'react';
import { Chevron } from './icons';
import Link from 'next/link';
import plan from '../../../../packages/contracts/examples/americano-browser.v1.1.json';

const flow = plan.tasks[0]!;
const name = flow.steps[0]!.value!;
const expected = flow.steps[2]!.value!;
const actions = ['Enter “' + name + '”', 'Click “Say hello”', 'Expect “' + expected + '”'];
type Run = { fixed: boolean; step: number };
const initial = { fixed: false, step: 0 };

export function Demo() {
  const [run, setRun] = useState<Run>(initial);
  const { fixed, step } = run;
  const [entry, setEntry] = useState('');
  const [manual, setManual] = useState<string | null>(null);
  const running = step > 0 && step < 4;
  const finished = step === 4;
  function greet() {
    if (entry.trim() && !running)
      setManual(fixed ? 'Hello, ' + entry.trim() + '!' : 'Hello, stranger!');
  }
  const greeting = fixed ? expected : 'Hello, stranger!';
  const summary = finished
    ? fixed
      ? 'Passed all 3 steps.'
      : 'Step 3 failed. The greeting used the wrong name.'
    : '';
  useEffect(() => {
    if (!running) return;
    const timer = window.setTimeout(() => setRun({ fixed, step: step + 1 }), 850);
    return () => window.clearTimeout(timer);
  }, [step, fixed, running]);
  function play() {
    setEntry(name);
    setManual(null);
    const reduce = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    setRun({ fixed: finished && !fixed, step: reduce ? 4 : 1 });
  }
  return (
    <section className="demo" id="demo" aria-labelledby="demo-title">
      <div className="shell split">
        <div>
          <h2 id="demo-title">See a test in action.</h2>
          <p className="lead">Replay a sample browser check. Can the app greet Sam by name?</p>
          <ol className="steps">
            {actions.map((label, i) => {
              const failed = finished && !fixed && i === 2;
              const done = step > i + 1;
              return (
                <li
                  key={label}
                  className={failed ? 'failed' : done ? 'done' : step === i + 1 ? 'current' : ''}
                >
                  <span aria-hidden="true">{failed ? '×' : done ? '✓' : i + 1}</span>
                  <span className="sr-only">
                    {failed ? 'Failed. ' : done ? 'Passed. ' : step === i + 1 ? 'Checking. ' : ''}
                  </span>
                  {label}
                </li>
              );
            })}
          </ol>
          <div className="actions">
            <button type="button" className="button" onClick={play} disabled={running}>
              {running
                ? 'Playing…'
                : finished
                  ? fixed
                    ? 'Replay demo'
                    : 'Apply fix and retest'
                  : 'Run demo'}
            </button>
            <Link href="/docs#browser" className="text-link">
              View plan <Chevron />
            </Link>
          </div>
        </div>
        <div className="example">
          <div className="window">
            <div className="chrome">
              <span aria-hidden="true" />
              <span>Example · {plan.target.replace('http://', '')}</span>
            </div>
            <div className="mock">
              <h3>Try a greeting</h3>
              <label htmlFor="sample-name" className="mock-label">
                Test name
              </label>
              <input
                type="text"
                autoComplete="off"
                maxLength={32}
                id="sample-name"
                value={entry}
                disabled={running}
                className={'mock-input' + (step === 1 ? ' active' : '')}
                onChange={(event) => {
                  setEntry(event.currentTarget.value);
                  setManual('');
                }}
                onKeyDown={(event) => {
                  if (event.key === 'Enter') greet();
                }}
              />
              <button
                type="button"
                disabled={!entry.trim() || running}
                onClick={greet}
                className={'mock-button' + (step === 2 ? ' active' : '')}
              >
                Say hello
              </button>
              <div className="output" aria-live="polite">
                {manual ?? (step >= 3 ? greeting : '')}
              </div>
            </div>
          </div>
          <p className="demo-status" role="status">
            {manual !== null
              ? fixed
                ? 'Manual example with the fix applied.'
                : 'Manual example with the original bug.'
              : summary ||
                (running ? actions[step - 1] : 'Simulated replay. No browser session starts.')}
          </p>
        </div>
      </div>
    </section>
  );
}
