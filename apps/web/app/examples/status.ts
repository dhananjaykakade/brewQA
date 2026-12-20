/**
 * The practice check joins the example plan to a recorded report. If the saved reply is 404,
 * changing the expectation from 200 to 404 should turn the result into a pass.
 *
 * @see https://nodejs.org/api/test.html
 */

import plan from '../../../../packages/contracts/examples/espresso-dependencies.v1.json' with { type: 'json' };
import sample from '../reports/sample.json' with { type: 'json' };

// Match the saved results by task ID. The sample never contacts the target.
/**
 * Find each response by task name and stop if the report has lost a page. This works even if
 * the saved rows are reordered.
 */
export const pages = plan.tasks.map(({ id, path }) => {
  const result = sample.report.results.find((row) => row.id === id);
  if (!result) throw new Error('No sample response for ' + id);
  return {
    id,
    path,
    label: id === 'home' ? 'Home page' : 'Missing page',
    actualStatus: result.actualStatus,
  };
});

/**
 * Compare the chosen expectation with the saved reply and build a matching Node test the reader
 * can copy.
 */
export function statusExample(page: (typeof pages)[number], expectedStatus: number) {
  const { path, actualStatus } = page;
  const code = `import { test } from 'node:test';
import { expectStatus } from '@brewqa/test';

test('GET ${path} returns ${expectedStatus}', async () => {
  await expectStatus({
    target: '${plan.target}',
    path: '${path}',
    expectedStatus: ${expectedStatus},
  });
});`;

  return { code, passed: actualStatus === expectedStatus };
}
