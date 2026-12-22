'use client';

/**
 * A local teaching tool. Changing the example swaps public text in the browser.
 * For example, the invoice and exam examples never contact those applications.
 *
 * @see https://react.dev/reference/react/useSyncExternalStore
 * @see https://developer.mozilla.org/en-US/docs/Web/API/Window/hashchange_event
 * @see https://developer.mozilla.org/en-US/docs/Web/API/History/pushState
 * @see https://developer.mozilla.org/en-US/docs/Web/API/Clipboard/writeText
 */
import { checklist, checks, selection } from './checks';
import { useEffect, useRef, useState, useSyncExternalStore } from 'react';
import { Chevron } from '../components/icons';
import { CopyButton } from '../components/copy';
import Link from 'next/link';

/** One simple outline per check. The adjacent names provide the accessible labels. */
const symbols = {
  workflows: 'M4 5h4v4H4zM16 15h4v4h-4zM8 7h8a2.5 2.5 0 0 1 0 5H8a2.5 2.5 0 0 0 0 5h8',
  forms: 'M4 4h16v6H4zM4 14h11v6H4zM8 7h4M18 17l1 1 3-3',
  rules: 'M5 3h14v18H5zM8 7h8M9 11h.5M14.5 11h.5M9 14.5h.5M14.5 14.5h.5M9 18h.5M14.5 18h.5',
  http: 'M3 4h18v16H3zM3 9h18M6 6.5h.5M9 6.5h.5M7 14h5',
  visual: 'M3 4h18v16H3zM12 2v20M3 17l5-5 4 4M12 16l4-5 5 6',
  app: 'M5 10h14v11H5zM8 10V7a4 4 0 0 1 8 0v3M12 14v3',
  recording: 'M4 10a8 8 0 1 1 1 6M4 5v5h5M10 9l5 3-5 3z',
  security: 'M12 2l8 3v6q0 7-8 11-8-4-8-11V5zM8.5 12l2.5 2.5 4.5-5',
  readiness: 'M8 5H5v16h14V5h-3M8 3h8v4H8zM8.5 14l2.5 2.5 4.5-5',
};

/** Browser history remembers only public example choices, e.g. #workflows/exam/2. */
function subscribe(update: () => void) {
  window.addEventListener('hashchange', update);
  return () => window.removeEventListener('hashchange', update);
}

/**
 * Keep the page and the example together in browser history. For example,
 * Back from the guide restores the exact form and email case in the dashboard.
 * The router tracks pushState entries. This API needs an explicit notification
 * for the current page because only later history visits fire hashchange.
 */
function choose(fragment: string) {
  const oldURL = window.location.href;
  if (window.location.hash === '#' + fragment) return;
  window.history.pushState(null, '', '#' + fragment);
  window.dispatchEvent(new HashChangeEvent('hashchange', { oldURL, newURL: window.location.href }));
}

/**
 * Only copy the selected example on request. For example, if a phone denies
 * clipboard access, select the same text so the reader can copy it manually.
 */
function CopyChecklist({ text }: { text: string }) {
  const [manual, setManual] = useState(false);
  const field = useRef<HTMLTextAreaElement>(null);
  useEffect(() => {
    if (manual) {
      field.current?.focus();
      field.current?.select();
    }
  }, [manual]);

  return (
    <>
      <CopyButton
        text={text}
        label="Copy checklist"
        className="button"
        onBlocked={() => setManual(true)}
      />
      {manual && (
        <label className="manual-copy">
          Automatic copy was blocked. Copy this checklist manually.
          <textarea ref={field} rows={7} readOnly value={text} />
        </label>
      )}
    </>
  );
}

/** Pair the written result with a shape, e.g. a tick for a matching total. */
function Mark({ good }: { good: boolean }) {
  return (
    <svg
      aria-hidden="true"
      width="19"
      height="19"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
    >
      <circle cx="12" cy="12" r="9.5" />
      <path d={good ? 'm7.7 12 3 3 5.6-6' : 'M12 7.5v5M12 16v.1'} />
    </svg>
  );
}

/**
 * Choose a check, compare the sample outcomes and take the instructions to
 * the local runner. For example, Back restores the original invoice total
 * after someone switches to a discount above the limit.
 */
export function Planner() {
  const hash = useSyncExternalStore(
    subscribe,
    () => window.location.hash,
    () => '',
  );
  const active = selection(hash);
  const { check, example, scenario } = active;
  const tone =
    scenario.outcome === 'Matched'
      ? 'match'
      : scenario.outcome === 'Mismatch' || scenario.outcome === 'Stopped'
        ? 'problem'
        : 'attention';
  const rows = [...(example.start ?? []), ...scenario.rows];

  return (
    <div className="planner">
      <nav className="check-picker" aria-label="Available checks">
        <h2>What to test</h2>
        {checks.map(({ id, name }) => (
          <Link
            key={id}
            href={'#' + id}
            prefetch={false}
            aria-current={check.id === id ? 'true' : undefined}
            onNavigate={(event) => {
              event.preventDefault();
              choose(id);
            }}
          >
            <svg
              aria-hidden="true"
              width="22"
              height="22"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.7"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <path d={symbols[id]} />
            </svg>
            {name}
            {check.id === id && <Chevron />}
          </Link>
        ))}
      </nav>
      <label className="mobile-picker">
        What to test
        <select value={check.id} onChange={(event) => choose(event.target.value)}>
          {checks.map(({ id, name }) => (
            <option key={id} value={id}>
              {name}
            </option>
          ))}
        </select>
      </label>

      <section className="check-detail" aria-labelledby="check-title">
        <h2 id="check-title" aria-live="polite">
          {check.question}
        </h2>
        <div className="example-bar">
          {check.examples.length > 1 ? (
            <label>
              Example
              <select
                value={example.id}
                onChange={(event) => choose(check.id + '/' + event.target.value)}
              >
                {check.examples.map((item) => (
                  <option key={item.id} value={item.id}>
                    {item.name}
                  </option>
                ))}
              </select>
            </label>
          ) : (
            <p>
              Example <strong>{example.name}</strong>
            </p>
          )}
          <div className="case-switch" role="group" aria-label="Sample case">
            {example.cases.map((item, index) => (
              <button
                type="button"
                key={index}
                aria-pressed={scenario === item}
                onClick={() => choose(check.id + '/' + example.id + (index ? '/2' : ''))}
              >
                {item.label}
              </button>
            ))}
          </div>
        </div>

        <table className="check-results">
          <caption className="sr-only">
            {example.name} example, {scenario.label}
          </caption>
          <thead>
            <tr>
              <th scope="col">Action</th>
              <th scope="col">Expected</th>
              <th scope="col">Observed</th>
            </tr>
          </thead>
          <tbody>
            {rows.map(([action, expected, observed], index) => (
              <tr key={action}>
                <th scope="row">{action}</th>
                <td>
                  <span className="row-label" aria-hidden="true">
                    Expected
                  </span>
                  {expected}
                </td>
                <td>
                  <span className="row-label" aria-hidden="true">
                    Observed
                  </span>
                  <span className={index === rows.length - 1 ? tone : 'match'}>
                    <Mark good={index !== rows.length - 1 || tone === 'match'} />
                    {observed}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <div role="status" aria-atomic="true" className={'sample-outcome ' + tone}>
          <strong>{scenario.outcome}</strong>
          <span>{scenario.note}</span>
        </div>
        <section className="check-permissions">
          <h3>Before testing locally</h3>
          <p>
            <strong>Prepare</strong> {check.prepare}
          </p>
          <p>
            <strong>Permissions</strong> {check.permission}
          </p>
          <div className="actions">
            <CopyChecklist key={example.id + scenario.label} text={checklist(active)} />
            <Link className="text-link" href={'/docs#' + check.id} prefetch={false}>
              Read the guide <Chevron />
            </Link>
          </div>
          <p className="local-note">
            This page uses examples only. Copying a checklist grants no access and runs no tests.
          </p>
        </section>
      </section>
    </div>
  );
}
