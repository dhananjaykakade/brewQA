/**
 * This file is compiled as a teaching example for TypeScript. Lines marked @ts-expect-error
 * must be rejected by the compiler, so a missing safety requirement would break the test.
 *
 * @see https://www.typescriptlang.org/docs/
 */

import { BrewQAError, expectPlan, expectRetest, expectStatus } from '@brewqa/test';
import type { PlanOptions, Report, RuleResult } from '@brewqa/test';

/** Use an explicit local address in every example. */
const target = 'http://127.0.0.1:3000';
/** A successful single-page check guarantees a numeric status. */
const status: number = (await expectStatus({ target })).actualStatus;
/**
 * Describe the minimum review details. The repeated letter is a placeholder for type checking
 * only.
 */
const options: PlanOptions = { root: '.', plan: 'checks.json', target, approve: 'a'.repeat(64) };
/** Ask to save the result so the compiler knows a run ID will be available. */
const report = await expectPlan({ ...options, save: true });
/** A valid report may include a rejected example such as a one-letter name. */
const rule: RuleResult | undefined = report.results[0]?.rule;
if (rule) {
  // @ts-expect-error A raw field answer cannot stand in for a result label.
  rule.observed = 'someone@example.test';
  // @ts-expect-error An unchecked comparison is never an expected result.
  rule.expected = 'notChecked';
}
/** Use that ID to repeat the home check. The new run is unsaved, so its own ID is optional. */
const retest: Report = await expectRetest({ ...options, run: report.runId, only: ['home'] });
// @ts-expect-error An unsaved run has no guaranteed ID.
await expectRetest({ ...options, run: retest.runId, only: ['home'] });
await expectPlan({ ...options, profile: 'americano', browser: 'chrome' }).catch(
  (error: unknown) => {
    if (error instanceof BrewQAError) return error.report?.verdict;
    throw error;
  },
);

/** A reviewed form rehearsal needs a separate boolean grant, even with a browser. */
await expectPlan({ ...options, profile: 'americano', browser: 'chrome', allowSubmit: true });
// @ts-expect-error A string cannot stand in for the boolean approval.
await expectPlan({ ...options, profile: 'americano', browser: 'chrome', allowSubmit: 'true' });
// @ts-expect-error An origin is mandatory.
await expectStatus({ expectedStatus: status });
// @ts-expect-error Explicit approval cannot be inferred from a file.
await expectPlan({ root: '.', plan: 'checks.json', target });
// @ts-expect-error A retest cannot silently turn into a full test.
await expectRetest({ ...options, run: 'a'.repeat(32) });
// @ts-expect-error No arbitrary command surface.
await expectPlan({ ...options, command: 'node' });
