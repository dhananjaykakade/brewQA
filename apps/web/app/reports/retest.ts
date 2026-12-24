/**
 * A retest can repeat only some checks. Comparing two saved summaries must
 * never turn an earlier failure into a pass just because it was left out.
 * The runner checks the actual plan in engine/internal/plan/retest.go.
 */
import type { Summary } from './summary';

/** Use the checked report inside the file as the source of the overall decision. */
export type Report = Summary['report'];
/** Only the two built-in examples may show sample-specific instructions. */
export type Sample = 'coffee' | 'pages' | null;
/** Read one row at a time so each explanation stays with the correct task. */
export type Check = Report['results'][number];
/** Translate short outcomes such as BLOCKED into readable labels. */
export const outcomes = { PASS: 'Passed', FAIL: 'Failed', BLOCKED: 'Blocked', ERROR: 'Error' };
/** Display the familiar browser name next to a browser check. */
export const browsers = { chrome: 'Chrome', edge: 'Edge', chromium: 'Chromium' };

/** A direct parent and child, regardless of which file the reader opened first. */
export type Comparison = { earlier: Summary; retest: Summary };

/**
 * Keep the original question fixed. For example, the invoice can go from two
 * matches to three. The steps where its amounts are checked must stay the same.
 * A check that stopped before taking a screenshot has no recorded pixel limit.
 */
function sameExpectation(before: Check, after: Check) {
  return (
    before.required === after.required &&
    before.kind === after.kind &&
    before.browser === after.browser &&
    before.steps === after.steps &&
    before.audit === after.audit &&
    before.capture === after.capture &&
    before.expectedStatus === after.expectedStatus &&
    before.rule?.case === after.rule?.case &&
    before.rule?.expected === after.rule?.expected &&
    before.workflow?.checkpoints.join(',') === after.workflow?.checkpoints.join(',') &&
    (!before.visual ||
      !after.visual ||
      before.visual.maxChangedPixels === after.visual.maxChangedPixels)
  );
}

/**
 * Pair two independently checked summaries. For example, the same plan run
 * twice is not a retest unless one file explicitly refers to the other run.
 * A summary cannot confirm who ran it or reveal the full dependency graph.
 */
export function compareRuns(first: Summary, second: Summary): Comparison {
  const [earlier, retest] =
    first.report.retestOf === second.report.runId ? [second, first] : [first, second];
  const from = earlier.report;
  const to = retest.report;
  if (to.retestOf !== from.runId || from.retestOf === to.runId) throw new Error('unlinked');
  if (from.planId !== to.planId || from.sha256 !== to.sha256 || from.totalTasks !== to.totalTasks)
    throw new Error('plan');

  // The runner retains the order of the earlier visit, including prerequisites.
  let last = -1;
  for (const row of to.results) {
    const position = from.results.findIndex((prior) => prior.id === row.id);
    const prior = from.results[position];
    if (!prior || position <= last || !sameExpectation(prior, row)) throw new Error('expectations');
    last = position;
  }
  return { earlier, retest };
}

/**
 * Find the best place to start. For example, if checkout was blocked because
 * sign-in failed, explain sign-in before asking someone to try checkout again.
 */
export function firstProblem(rows: Check[]) {
  const problems = rows.filter((row) => row.outcome !== 'PASS');
  const direct = problems.filter((row) => row.code !== 'PREREQUISITE_FAILED');
  return (
    direct.find((row) => row.required && row.outcome === 'FAIL') ??
    direct.find((row) => row.required) ??
    direct[0] ??
    problems[0]
  );
}

/**
 * Recommend a concrete action, without guessing what a private page said.
 * The same rule can apply to both a corrected email and an invoice discount.
 */
export function nextStep(row: Check): string {
  switch (row.code) {
    case 'PREREQUISITE_FAILED':
      return 'Resolve the earlier check first. BrewQA will repeat the steps this check needs.';
    case 'SCREEN_ERROR':
      return 'Check the warning at this step in the test app. Repeat the same actions after the warning is resolved.';
    case 'SCREEN_UNSETTLED':
      return 'Check that the expected message stays visible after the page finishes loading.';
    case 'REPLAY_TARGET_CHANGED':
      return 'Check the changed control with the person who recorded the visit. If the change was intentional, record and review a new visit.';
    case 'VALIDITY_MISMATCH':
    case 'FORM_INVALID':
    case 'REQUIRED_MISMATCH':
      return 'Check which answers the field should accept. Keep the same practice answer when you test the correction.';
    case 'TEXT_MISMATCH':
    case 'INPUT_MISMATCH':
      return 'Compare the displayed value with the original plan. Correct the app if the expectation still applies.';
    case 'DOM_ISSUES':
      return 'Review the page findings below. Fix the listed items and repeat this page check.';
    case 'VISUAL_MISMATCH':
      return 'Open the matching images below. Check each change against the approved design before deciding what to fix.';
    case 'STATUS_MISMATCH':
      return 'Check the test address and whether this page should open. Compare the expected and actual responses below.';
    case 'BROWSER_MISSING':
      return 'Ask your teammate to make the original browser available on the test computer. A different browser needs a new run.';
    case 'HTTP_UNAVAILABLE':
    case 'APP_EXITED':
    case 'START_TIMEOUT':
      return 'Ask your teammate to check that the test app stays open at the original address. Try again when it is ready.';
    case 'REDIRECT_DENIED':
      return 'Check where the page tried to go with the person who prepared the test. Review any new address before testing it.';
    case 'ELEMENT_HIDDEN':
    case 'ELEMENT_COVERED':
    case 'ELEMENT_DISABLED':
    case 'ELEMENT_MISSING':
      return 'Follow the earlier steps in the test copy. Check whether the control is visible and usable at this point.';
    case 'BUILD_FAILED':
    case 'BUILD_TIMEOUT':
      return 'Ask the person building the app to check the local build log. Repeat the check after the app builds successfully.';
    case 'CANCELLED':
    case 'RUN_TIMEOUT':
    case 'TEST_TIMEOUT':
      return 'Check that the test app is ready. Repeat the unfinished check before drawing a conclusion.';
    case 'BROWSER_PROFILE_CLEANUP':
      return 'Ask the person running the check to verify that the temporary browser profile is gone before trying again.';
    default:
      if (row.outcome === 'BLOCKED' || row.outcome === 'ERROR')
        return 'Ask the person running the test to resolve the reported obstacle before retrying. This check could not finish.';
      return 'Review this check with the person who prepared the test. If the expected behavior has changed, review a new plan and start a full run.';
  }
}
