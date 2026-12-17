import { BrewQAError, expectPlan, expectRetest, expectStatus } from '@brewqa/test';
import type { PlanOptions, Report } from '@brewqa/test';

const target = 'http://127.0.0.1:3000';
const status: number = (await expectStatus({ target })).actualStatus;
const options: PlanOptions = { root: '.', plan: 'checks.json', target, approve: 'a'.repeat(64) };
const report = await expectPlan({ ...options, save: true });
const retest: Report = await expectRetest({ ...options, run: report.runId, only: ['home'] });
// @ts-expect-error An unsaved run has no guaranteed ID.
await expectRetest({ ...options, run: retest.runId, only: ['home'] });
await expectPlan({ ...options, profile: 'americano', browser: 'chrome' }).catch(
  (error: unknown) => {
    if (error instanceof BrewQAError) return error.report?.verdict;
    throw error;
  },
);

// @ts-expect-error An origin is mandatory.
await expectStatus({ expectedStatus: status });
// @ts-expect-error Explicit approval cannot be inferred from a file.
await expectPlan({ root: '.', plan: 'checks.json', target });
// @ts-expect-error A retest cannot silently turn into a full test.
await expectRetest({ ...options, run: 'a'.repeat(32) });
// @ts-expect-error No arbitrary command surface.
await expectPlan({ ...options, command: 'node' });
