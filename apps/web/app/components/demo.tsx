'use client';

/**
 * The homepage lets visitors practice finding a wrong greeting and checking a fix. This
 * simulation runs inside the page and never opens another website.
 *
 * @see https://react.dev/reference/react
 * @see https://nextjs.org/docs/app
 */

import { Chevron, Cup } from './icons';
import { useEffect, useState } from 'react';
import Link from 'next/link';
import plan from '../../../../packages/contracts/examples/americano-browser.v1.1.json';

/** Read the first check from the same sample plan used by the local browser runner. */
const flow = plan.tasks[0]!;
/** Use the name from the typing step, currently Sam. */
const name = flow.steps[0]!.value!;
/** Read the exact greeting the last step expects to see. */
const expected = flow.steps[2]!.value!;
/** Turn the plan into three instructions a reader can follow on screen. */
const actions = ['Enter “' + name + '”', 'Click “Say hello”', 'Expect “' + expected + '”'];
/**
 * Remember which version of the greeting is showing and how far the demonstration has
 * progressed.
 */
type Run = { fixed: boolean; step: number };
/** Begin before the first step with the deliberately broken reply. */
const initial = { fixed: false, step: 0 };

/** Show the practice form, play each step and explain which comparison passed or failed. */
export function Demo() {
  const [run, setRun] = useState<Run>(initial);
  const { fixed, step } = run;
  const [entry, setEntry] = useState('');
  const [manual, setManual] = useState<string | null>(null);
  const running = step > 0 && step < 4;
  const finished = step === 4;
  /**
   * Let a visitor try a name manually. The broken version answers “Hello, stranger!” even when
   * the person typed Sam.
   */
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
  /**
   * Replay the plan with the sample name and switch to the corrected version after the first
   * failure. Reduced motion jumps to the result.
   */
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
          <h2 id="demo-title">Can it greet Sam?</h2>
          <p className="lead">
            Run this sample to catch a name mix-up. Then apply the fix and see if it works.
          </p>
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
          <p className="step-label">What the demo does</p>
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
        </div>
        <div className="example">
          <h3>
            <Cup /> Try a greeting
          </h3>
          <noscript>
            <p>
              Enable JavaScript to run the demo. The original greeting says “Hello, stranger!” and
              the fix changes it to “Hello, Sam!”
            </p>
          </noscript>
          <label htmlFor="sample-name" className="mock-label">
            Test name
          </label>
          <div className="entry">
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
                setManual(null);
                setRun({ fixed, step: 0 });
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
          </div>
          <div className="output" aria-live="polite">
            <p>
              Expected <strong>{entry.trim() ? 'Hello, ' + entry.trim() + '!' : expected}</strong>
            </p>
            <p>
              Actual <strong>{manual ?? (step >= 3 ? greeting : 'Waiting for a greeting')}</strong>
            </p>
          </div>
          <p
            className="demo-status"
            role="status"
            data-state={finished ? (fixed ? 'passed' : 'failed') : undefined}
          >
            {manual !== null
              ? fixed
                ? 'Manual example with the fix applied.'
                : 'Manual example with the original bug.'
              : summary ||
                (running ? actions[step - 1] : 'This demo simulates a check in this tab.')}
          </p>
        </div>
      </div>
    </section>
  );
}
