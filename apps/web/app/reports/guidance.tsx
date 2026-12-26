/**
 * Help a tester decide what to do with a result. For example, if only a
 * discount was retested, a different failure on the invoice stays visible.
 *
 * @see https://react.dev/reference/react
 * @see https://developer.mozilla.org/en-US/docs/Web/API/Clipboard/writeText
 */
import {
  browsers,
  type Check,
  firstProblem,
  nextStep,
  outcomes,
  type Report,
  type Sample,
} from './retest';
import { type ReactNode, useRef, useState } from 'react';
import { Chevron } from '../components/icons';
import { CopyButton } from '../components/copy';
import Link from 'next/link';

/**
 * Keep the request in plain language. A selected task name may come from a
 * stranger's file, so it never becomes a command, a URL or an approval.
 * For example, choose "cart" to ask a teammate to check it after fixing login.
 */
function RetestGuide({ report, start }: { report: Report; start: Check }) {
  const [choice, setChoice] = useState(start.id);
  const note = useRef<HTMLParagraphElement>(null);
  const task = report.results.find((row) => row.id === choice) ?? start;
  const text = [
    'Please repeat “' + task.id + '” from run ' + report.runId + ' on the local test copy.',
    task.failedStep ? 'Check step ' + task.failedStep + ' of ' + task.steps + '.' : '',
    task.workflow
      ? 'The previous run confirmed ' +
        task.workflow.matched +
        ' of ' +
        task.workflow.checkpoints.length +
        ' expected results.'
      : '',
    'Use the original “' + report.planId + '” plan and keep its expectations unchanged.',
    task.browser ? 'Use ' + browsers[task.browser] + ' again.' : '',
    'Review any earlier steps and permissions with me first. Save a new summary for comparison.',
  ]
    .filter(Boolean)
    .join(' ');
  return (
    <details className="retest-guide">
      <summary>How to retest a check</summary>
      <p>
        After a fix, ask the person running BrewQA to repeat the check. If the plan changed, start a
        new full run instead.
      </p>
      <label>
        Check to repeat
        <select value={choice} onChange={(event) => setChoice(event.target.value)}>
          {report.results.map((row) => (
            <option key={row.id} value={row.id}>
              {row.id} · {outcomes[row.outcome]}
            </option>
          ))}
        </select>
      </label>
      {task !== start && task.outcome !== 'PASS' && <p>{nextStep(task)}</p>}
      <p className="retest-request" ref={note}>
        {text}
      </p>
      <div className="retest-actions">
        <CopyButton
          key={choice}
          text={text}
          label="Copy request"
          className="text-link"
          onBlocked={() => {
            if (note.current) window.getSelection()?.selectAllChildren(note.current);
          }}
        />
        <Link className="text-link" href="/docs#reports" prefetch={false}>
          Local retest instructions <Chevron />
        </Link>
      </div>
      <p>
        Share the names and run ID only with someone you trust. When the retest finishes, choose its
        new <code>summary.json</code> here.
      </p>
    </details>
  );
}

/**
 * Highlight the next decision and retain earlier problems outside the retest.
 * For example, a passing invoice total cannot clear an untested discount error.
 */
export function Guidance({
  report,
  earlier,
  sample,
  children,
}: {
  report: Report;
  earlier: Report | undefined;
  sample: Sample;
  children: ReactNode;
}) {
  const issue = firstProblem(report.results);
  const omitted =
    earlier?.results.filter(
      (row) => row.outcome !== 'PASS' && !report.results.some((repeat) => repeat.id === row.id),
    ) ?? [];
  const improved = report.results.filter(
    (row) =>
      row.outcome === 'PASS' &&
      earlier?.results.some((prior) => prior.id === row.id && prior.outcome !== 'PASS'),
  );
  return (
    <div className="guidance">
      <div className="next-step">
        <div>
          {sample === 'coffee' ? (
            <>
              <h2>
                {earlier ? 'The café confirmed the whole order' : 'The café couldn’t add milk'}
              </h2>
              <p>
                {earlier
                  ? 'The order now shows “Decaf with milk” without the warning. All four screen checks passed under the same plan.'
                  : 'The drink name looked right, but the shop also said “Milk is unavailable”. The check stopped at step 7. See what happened after the shop fixed the warning.'}
              </p>
            </>
          ) : issue ? (
            <>
              <h2>
                Start with {issue.id}
                {issue.failedStep && ' at step ' + issue.failedStep}
              </h2>
              <p>{nextStep(issue)}</p>
            </>
          ) : earlier && report.verdict !== 'REVIEW' ? (
            <h2>What changed</h2>
          ) : (
            <>
              <h2>
                {report.verdict === 'REVIEW'
                  ? 'Decide which checks are essential'
                  : 'What this covers'}
              </h2>
              <p>
                {report.verdict === 'REVIEW'
                  ? 'This run contains only optional checks. Agree on the required ones before relying on these results.'
                  : 'Only the checks listed here passed. Review any other important parts of the app separately.'}
              </p>
            </>
          )}
          {earlier && !sample && <p>The repeated checks kept the same plan and expectations.</p>}
          {improved.length > 0 && !sample && (
            <p>
              <strong>Now passing</strong> · {improved.map((row) => row.id).join(', ')}
            </p>
          )}
          {omitted.length > 0 && (
            <p className="unrepeated">
              <strong>Still unverified</strong> · {omitted.map((row) => row.id).join(', ')}. Repeat{' '}
              {omitted.length === 1 ? 'this check' : 'these checks'} from the earlier run.
            </p>
          )}
        </div>
        {children}
      </div>
      {!sample && !earlier && report.results[0] && (
        <RetestGuide report={report} start={issue ?? report.results[0]} />
      )}
    </div>
  );
}
