'use client';

/**
 * A reader can open the sample or choose a local summary. The viewer explains the decision, the
 * checks that ran and anything that needs attention.
 *
 * @see https://react.dev/reference/react
 */

import {
  browsers,
  type Check,
  compareRuns,
  type Comparison,
  outcomes,
  type Report,
  type Sample,
} from './retest';
import { maxBytes, readSummary, type Summary } from './summary';
import { type ReactNode, useEffect, useRef, useState } from 'react';
import { Chevron } from '../components/icons';
import coffee from './coffee.json';
import { Evidence } from './evidence';
import example from './sample.json';
import { Guidance } from './guidance';
import Link from 'next/link';

/** Describe one owner-approved example, such as a group at the upper limit. */
type Rule = NonNullable<Check['rule']>;

/** Keep the scenario separate from its result. An invalid example can pass. */
const caseLabels = { valid: 'Valid case', invalid: 'Invalid case', boundary: 'Boundary case' };

/** Give every allowed signal a short explanation. The original answers stay in the plan. */
const ruleLabels: Record<Rule['expected'] | Rule['observed'], string> = {
  valid: 'No field error',
  invalid: 'A field error',
  valueMissing: 'Required answer missing',
  typeMismatch: 'Wrong answer type',
  patternMismatch: 'Wrong format',
  tooShort: 'Too short',
  tooLong: 'Too long',
  rangeUnderflow: 'Below the minimum',
  rangeOverflow: 'Above the maximum',
  stepMismatch: 'Between allowed values',
  badInput: 'Unreadable answer',
  customError: 'Custom validation error',
  ariaInvalid: 'App marked the field invalid',
  approvedText: 'Text from the plan',
  differentText: 'Different text',
  approvedValue: 'Value from the plan',
  differentValue: 'Different value',
  notChecked: 'Not checked',
};

/** Describe the comparison without printing a name, message or amount from the page. */
function observedLabel(rule: Rule) {
  if (rule.observed === 'approvedText') return 'Text matched';
  if (rule.observed === 'approvedValue') return 'Value matched';
  return ruleLabels[rule.observed];
}

/** Point to the original plan, for example the drink checks at steps 1, 3, 5 and 7. */
function expectedResult(row: Check) {
  if (row.workflow) {
    const steps = row.workflow.checkpoints;
    return steps.length === 1
      ? 'Visible text at step 1'
      : 'Visible text at steps ' + steps.join(', ');
  }
  if (row.rule) return ruleLabels[row.rule.expected];
  return row.kind === 'build' ? 'Exit 0' : row.expectedStatus;
}

/** Separate what someone saw, such as three confirmed results, from the HTTP status. */
function actualResult(row: Check) {
  if (row.workflow)
    return row.workflow.matched + ' of ' + row.workflow.checkpoints.length + ' confirmed';
  if (row.rule) return observedLabel(row.rule);
  return row.exitCode !== undefined ? 'Exit ' + row.exitCode : (row.actualStatus ?? '—');
}

/** Give task types such as login or build a label for the results list. */
const kinds = {
  build: 'Build',
  start: 'App startup',
  login: 'Sign-in',
  logout: 'Sign-out',
  api: 'API',
  browser: 'Browser',
};
/**
 * Write a headline that reflects the outcome and scope. A successful retest describes only the
 * repeated checks.
 */
function verdict({ verdict, results, retestOf }: Report) {
  switch (verdict) {
    case 'PASSED CHECKED SCOPE':
      if (retestOf) return 'Retest passed';
      return results.length === 1 ? 'Check passed' : 'All checks passed';
    case 'NOT READY':
      return results.filter((row) => row.required && row.outcome === 'FAIL').length === 1
        ? 'A required check failed'
        : 'Required checks failed';
    case 'INCOMPLETE':
      return 'The run is incomplete';
    case 'REVIEW':
      return 'Review the optional checks';
  }
}

/** Connect known reason codes to explanations a reader can act on. */
const reasons: Record<string, string> = {
  STATUS_MISMATCH: 'The server returned a different status than expected.',
  REPLAY_TARGET_CHANGED:
    'Replay stopped because a control changed. Check its label and purpose. If the change was intentional, record a new visit and review it before replaying.',
  SCREEN_ERROR: 'The page opened, but the app showed the warning marked in your plan.',
  SCREEN_UNSETTLED: 'The page stayed busy or the expected text did not stay visible long enough.',
  HEADER_MISMATCH: 'A response header didn’t match the plan.',
  MEDIA_TYPE_MISMATCH: 'The server sent an unexpected type of content.',
  INVALID_JSON_RESPONSE: 'The response wasn’t valid JSON.',
  SESSION_COOKIE_MISSING: 'The app didn’t send the expected sign-in cookie.',
  SESSION_NOT_CLEARED: 'The app didn’t clear the session at sign-out.',
  TEXT_MISMATCH: 'The text on the page didn’t match the expected wording.',
  INPUT_MISMATCH: 'The field showed a different value than expected.',
  CHECKED_MISMATCH: 'The control was in the wrong state.',
  REQUIRED_MISMATCH: 'The field’s required setting differed from the plan.',
  VALIDITY_MISMATCH: 'The field did not show the expected validation result.',
  FORM_INVALID: 'A browser rule prevented the local submit rehearsal. Check the field rules.',
  ELEMENT_VISIBLE: 'The control was still visible when it should have been hidden.',
  ELEMENT_MISSING: 'The browser couldn’t find the element on the page.',
  ELEMENT_HIDDEN: 'The element was hidden.',
  ELEMENT_COVERED: 'Another element covered the control.',
  ELEMENT_DISABLED: 'The control was disabled.',
  ELEMENT_AMBIGUOUS: 'More than one element matched this step.',
  OPTION_UNAVAILABLE: 'The requested option wasn’t available.',
  ASSET_UNAVAILABLE: 'A file needed by the page failed to load.',
  CONSOLE_ERROR: 'The page logged an error in the browser.',
  PAGE_EXCEPTION: 'A script on the page ran into an error.',
  DOM_ISSUES: 'The page checks found a problem with the content or layout.',
  VISUAL_MISMATCH: 'More pixels changed than the plan allows.',
  SCREENSHOT_MASK_FAILED: 'BrewQA couldn’t hide the selected areas in the screenshot.',
  BUILD_FAILED: 'The build ended with an error.',
  APP_EXITED: 'The app stopped during the run.',
  PREREQUISITE_FAILED: 'An earlier check had to pass first.',
  BROWSER_MISSING: 'BrewQA couldn’t find the selected browser.',
  BROWSER_PROFILE_CLEANUP:
    'BrewQA could not remove the temporary browser profile. Verify cleanup on the test computer before repeating the check.',
  HTTP_UNAVAILABLE: 'Check that the app is running at the approved address.',
  REDIRECT_DENIED: 'BrewQA stopped at a redirect.',
  TARGET_BUSY: 'Another app is using the selected port.',
  START_TIMEOUT: 'The app took too long to start.',
  BUILD_TIMEOUT: 'The build ran out of time.',
  TEST_TIMEOUT: 'The check ran out of time.',
  RUN_TIMEOUT: 'The run reached its time limit.',
  CANCELLED: 'The run was cancelled.',
};

/** Choose the explanation for one result, including a fallback for an unfamiliar code. */
function explain(row: Check) {
  if (row.workflow && row.code === 'TEXT_MISMATCH')
    return 'The visible text differed from your plan. Compare this step with the page.';
  if (row.workflow && row.code === 'ELEMENT_COVERED')
    return 'Another part of the page covered the expected result.';
  if (row.rule?.observed === 'notChecked') {
    const reason = reasons[row.code ?? ''] ?? 'Review the failed step or prerequisite.';
    return 'The rule could not be checked. ' + reason;
  }
  if (row.rule && row.code === 'VALIDITY_MISMATCH') {
    if (row.rule.observed === 'valid') return 'The field showed no error when one was expected.';
    if (row.rule.expected === 'valid') return 'The field flagged an answer that should work.';
    return 'The field showed a different error than expected.';
  }
  if (row.outcome === 'PASS') {
    if (row.actualStatus === 404) return 'The plan expected “Not found” (404) for this address.';
    if (row.actualStatus === 401) return 'The plan expected a sign-in requirement (401).';
    return '';
  }
  if (row.code?.startsWith('JSON_MISMATCH_'))
    return 'A value in the response didn’t match the plan.';
  if (row.code?.endsWith('_DENIED') && !reasons[row.code])
    return 'This action fell outside the approved limits.';
  return reasons[row.code ?? ''] ?? 'Check the error code below in the local run log.';
}

/**
 * Show the actual observation with its outcome. For example, HTTP 200 can
 * accompany a failed order when only three of four screen checks matched.
 */
function Observation({ row }: { row: Check }) {
  return (
    <>
      {actualResult(row)}
      {(row.workflow || (row.rule && row.actualStatus !== 200)) &&
        row.actualStatus !== undefined && <small>HTTP {row.actualStatus}</small>}
    </>
  );
}

/** Keep the failed step alongside the outcome, including on a narrow screen. */
function Outcome({ row }: { row: Check }) {
  return (
    <span data-outcome={row.outcome}>
      <strong className="outcome">{outcomes[row.outcome]}</strong>
      {row.failedStep && ` at step ${row.failedStep} of ${row.steps}`}
    </span>
  );
}

/**
 * Show the counts, selected checks and evidence together. In a retest, distinguish the original
 * plan size from the checks repeated.
 */
function Results({
  data,
  sample,
  earlier,
  busy,
  close,
  children,
}: {
  data: Summary;
  sample: Sample;
  earlier: Report | undefined;
  busy: boolean;
  close: () => void;
  children: ReactNode;
}) {
  const { report } = data;
  const { results, selected, totalTasks } = report;
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => heading.current?.focus(), []);
  const counts = (['PASS', 'FAIL', 'BLOCKED', 'ERROR'] as const).flatMap((outcome) => {
    const count = results.filter((row) => row.outcome === outcome).length;
    if (!count) return [];
    if (outcome === 'ERROR') return [count === 1 ? '1 error' : count + ' errors'];
    return [count + ' ' + outcomes[outcome].toLowerCase()];
  });
  return (
    <section className="result" data-verdict={report.verdict}>
      <div className="result-title">
        <div>
          <p>
            {sample
              ? 'Sample report'
              : earlier
                ? 'Retest comparison'
                : report.retestOf
                  ? 'Retest'
                  : 'Local report'}{' '}
            for {report.planId}
          </p>
          <h1 ref={heading} tabIndex={-1}>
            {verdict(report)}
          </h1>
        </div>
        <button type="button" className="text-link" onClick={close} disabled={busy}>
          Close report
        </button>
      </div>
      <p className="result-scope" role="status">
        {new Intl.ListFormat('en').format(counts)}.
        {selected &&
          (totalTasks === 1
            ? ' This retest covered the only planned check.'
            : ` Retested ${results.length} of ${totalTasks} planned checks.`)}
      </p>
      <Guidance report={report} earlier={earlier} sample={sample}>
        {children}
      </Guidance>
      {report.verdict === 'REVIEW' && results.some((row) => row.outcome !== 'PASS') && (
        <p className="result-note">
          {results.some((row) => row.required)
            ? 'The required checks passed. At least one optional check didn’t pass.'
            : 'All checks in this run were optional. Decide which results you need before proceeding.'}
        </p>
      )}
      {results[0]?.rule && (
        <p className="result-note">
          An invalid example passes when the app rejects it as expected. Check the original plan for
          the exact answers and wording. The report keeps those private.
        </p>
      )}
      {results[0]?.workflow && (
        <p className="result-note">
          HTTP 200 means the page opened. A match also needs the expected text with no warning.
        </p>
      )}
      {results.some(
        (row) =>
          !row.workflow &&
          !row.rule &&
          row.failedStep &&
          row.expectedStatus === 200 &&
          row.actualStatus === 200,
      ) && (
        <p className="result-note">
          A 200 in both columns means the page opened as expected. The failed step tells you what
          went wrong on the page.
        </p>
      )}
      <div className="scroll-table" tabIndex={0} role="region" aria-label="Task results">
        <table>
          <thead>
            <tr>
              <th scope="col">Check</th>
              <th scope="col">{earlier ? 'Earlier result' : 'Result'}</th>
              <th scope="col">Expected</th>
              <th scope="col">{earlier ? 'Retest' : 'Actual'}</th>
              <th scope="col">{earlier ? 'Retest time' : 'Time'}</th>
            </tr>
          </thead>
          <tbody>
            {results.map((row) => {
              const before = earlier?.results.find((item) => item.id === row.id);
              const reason = explain(row);
              const previousReason = before && explain(before);
              const type = row.browser
                ? browsers[row.browser]
                : row.kind
                  ? kinds[row.kind]
                  : 'HTTP';
              return (
                <tr key={row.id}>
                  <th scope="row" data-label="Check">
                    {row.id}
                    {row.rule && <small>{caseLabels[row.rule.case]}</small>}
                    <small>
                      {type}, {row.required ? 'required' : 'optional'}
                      {row.audit && ', page checks'}
                      {row.steps && `, ${row.steps} ${row.steps === 1 ? 'step' : 'steps'}`}
                    </small>
                    {selected && (
                      <small>
                        {selected.includes(row.id) ? 'Selected for retest' : 'Prerequisite'}
                      </small>
                    )}
                  </th>
                  <td data-label={before ? 'Earlier' : 'Result'}>
                    <Outcome row={before ?? row} />
                    {before && (
                      <small>
                        <Observation row={before} />
                      </small>
                    )}
                    {previousReason && <small>{previousReason}</small>}
                    {!before && reason && <small>{reason}</small>}
                  </td>
                  <td data-label="Expected">{expectedResult(row)}</td>
                  <td data-label={before ? 'Retest' : 'Actual'}>
                    {before && <Outcome row={row} />}
                    <div>
                      <Observation row={row} />
                    </div>
                    {before && reason && <small>{reason}</small>}
                  </td>
                  <td data-label={before ? 'Retest time' : 'Time'}>{row.durationMs} ms</td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
      <Evidence rows={results} />
      <details className="run-details">
        <summary>Run details</summary>
        <p>
          Finished {new Date(data.finishedAt).toLocaleString()} with BrewQA {data.engineVersion}
        </p>
        <p>
          Verdict <code>{report.verdict}</code>
        </p>
        <p>
          Run ID <code>{report.runId}</code>
        </p>
        {report.retestOf && (
          <p>
            Retest of <code>{report.retestOf}</code>
          </p>
        )}
        <p>
          Plan SHA-256 <code>{report.sha256}</code>
        </p>
        {earlier && (
          <p>
            The earlier run ID, plan fingerprint and recorded expectations match. The test computer
            checks the full plan before running it.
          </p>
        )}
        {results.map(
          (row) =>
            row.code && (
              <p key={row.id}>
                {row.id} · <code>{row.code}</code>
              </p>
            ),
        )}
        <p>The checksum matches the file contents. It cannot prove who created the report.</p>
      </details>
    </section>
  );
}

/**
 * Choose a local summary, then optionally compare its direct retest. For
 * example, an unrelated second file leaves the original result on screen.
 */
export function Viewer() {
  const input = useRef<HTMLInputElement>(null);
  const choose = useRef<HTMLButtonElement>(null);
  const showSample = useRef<HTMLButtonElement>(null);
  const showCoffee = useRef<HTMLButtonElement>(null);
  const [data, setData] = useState<Summary | null>(null);
  const [pair, setPair] = useState<Comparison | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [sample, setSample] = useState<Sample>(null);
  const [over, setOver] = useState(false);

  /** Dismiss the current results and return to the file chooser. */
  function close() {
    setPair(null);
    setData(null);
    setError('');
    const button = sample === 'coffee' ? showCoffee : sample ? showSample : choose;
    setSample(null);
    requestAnimationFrame(() => button.current?.focus());
  }

  /**
   * Validate a single file before displaying it. A changed checksum prompts the reader to find
   * the original saved copy.
   */
  async function open(file: Blob | undefined, demo: Sample = null) {
    if (busy) return;
    setError('');
    if (!file || !file.size || file.size > maxBytes) {
      setError('Choose one nonempty summary.json file up to 64 KiB.');
      return;
    }
    if (!window.crypto.subtle) {
      setError('Open this page over HTTPS or on localhost to check the file’s integrity.');
      return;
    }
    setBusy(true);
    try {
      const checked = await readSummary(file);
      if (data) setPair(compareRuns(data, checked));
      else {
        setSample(demo);
        setData(checked);
      }
    } catch (cause) {
      const reason = cause instanceof Error ? cause.message : '';
      if (reason === 'unlinked') {
        setError(
          'These runs aren’t linked. Choose the summary that this retest came from, or the retest of the open run.',
        );
      } else if (reason === 'plan' || reason === 'expectations') {
        setError(
          'The plan, browser or expected results differ. Choose the matching file or start a new full run if the plan changed.',
        );
      } else if (reason === 'checksum' || reason === 'encoding') {
        setError(
          'The file didn’t pass the integrity check. Choose the original summary.json without editing or reformatting it.',
        );
      } else {
        setError(
          'This file couldn’t be verified. Choose the original summary.json from a saved run. Plans and benchmark results use a different format.',
        );
      }
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <input
        hidden
        type="file"
        ref={input}
        accept=".json,application/json"
        aria-label={data ? 'Choose related summary.json' : 'Choose summary.json'}
        disabled={busy || !!pair || !!sample}
        onChange={(event) => {
          const file = event.currentTarget.files?.[0];
          event.currentTarget.value = '';
          if (file) void open(file);
        }}
      />
      {!data ? (
        <>
          <h1>Report viewer</h1>
          <p className="lead">
            Find what went wrong and check the fix. Your files stay on this device.
          </p>
          <div
            className={'dropzone' + (over ? ' over' : '')}
            onDragOver={(event) => {
              event.preventDefault();
              setOver(true);
            }}
            onDragLeave={() => setOver(false)}
            onDrop={(event) => {
              event.preventDefault();
              setOver(false);
              void open(
                event.dataTransfer.files.length === 1 ? event.dataTransfer.files[0] : undefined,
              );
            }}
          >
            <svg
              width="48"
              height="48"
              viewBox="0 0 48 48"
              stroke="currentColor"
              strokeWidth="2.4"
              fill="none"
              strokeLinejoin="round"
              strokeLinecap="round"
              aria-hidden="true"
            >
              <path d="M29 4H10v40h28V13L29 4v10h9M16 22h16M16 29h16M16 36h9" />
            </svg>
            <h2>Drop your summary.json here</h2>
            <p>Open a version 1 report up to 64 KiB.</p>
            <button
              ref={choose}
              className="button"
              type="button"
              disabled={busy}
              onClick={() => input.current?.click()}
            >
              {busy ? 'Checking…' : 'Choose file'}
            </button>
            {error && <p role="alert">{error}</p>}
          </div>
          <div className="actions">
            <button
              ref={showSample}
              type="button"
              className="text-link"
              disabled={busy}
              onClick={() => void open(new Blob([JSON.stringify(example)]), 'pages')}
            >
              View a sample report <Chevron />
            </button>
            <button
              ref={showCoffee}
              type="button"
              className="text-link"
              disabled={busy}
              onClick={() => void open(new Blob([JSON.stringify(coffee.earlier)]), 'coffee')}
            >
              Try a failed order <Chevron />
            </button>
            <Link className="text-link" href="/docs#reports" prefetch={false}>
              Where to find your file <Chevron />
            </Link>
          </div>
        </>
      ) : (
        <Results
          key={pair ? 'comparison' : 'single'}
          data={pair?.retest ?? data}
          earlier={pair?.earlier.report}
          sample={sample}
          busy={busy}
          close={close}
        >
          {sample !== 'pages' && (
            <div className="compare-actions">
              {pair ? (
                <button type="button" className="text-link" onClick={() => setPair(null)}>
                  Back to first report
                </button>
              ) : (
                <button
                  type="button"
                  className="button"
                  disabled={busy}
                  onClick={() => {
                    if (sample === 'coffee') void open(new Blob([JSON.stringify(coffee.retest)]));
                    else input.current?.click();
                  }}
                >
                  {busy
                    ? 'Checking…'
                    : sample
                      ? 'See the fix'
                      : data.report.retestOf
                        ? 'Compare reports'
                        : 'Compare a retest'}
                </button>
              )}
              {!pair && !sample && (
                <small>
                  {data.report.retestOf
                    ? 'Choose the previous run or a direct retest.'
                    : 'Choose the new summary.json after a fix.'}
                </small>
              )}
              {error && <p role="alert">{error}</p>}
            </div>
          )}
        </Results>
      )}
    </>
  );
}
