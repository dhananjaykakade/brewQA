/**
 * The page example must keep the answer a visitor chose, even when that answer is wrong. This
 * prevents a copied test from silently changing the expectation.
 *
 * @see https://nodejs.org/api/test.html
 */

import { pages, statusExample } from '../app/examples/status.ts';
import { strict as assert } from 'node:assert';
import { test } from 'node:test';

/** Check the saved 200 for the home page and 404 for the missing page. */
test('the example pairs each page with its recorded response', () => {
  assert.deepEqual(
    pages.map(({ id, path, actualStatus }) => [id, path, actualStatus]),
    [
      ['home', '/', 200],
      ['missing-page', '/brewqa-missing-page', 404],
    ],
  );
});

for (const page of pages) {
  /**
   * Try both choices for each page and compare the displayed verdict with the status written in
   * the copyable test.
   */
  test(
    'the ' + page.label + ' example keeps the expected status in the test even on a mismatch',
    () => {
      for (const expected of [200, 404]) {
        const { code, passed } = statusExample(page, expected);
        assert.equal(passed, page.id === 'home' ? expected === 200 : expected === 404);
        assert.ok(code.includes("from '@brewqa/test'"));
        assert.ok(code.includes('await expectStatus('));
        assert.ok(code.includes("target: 'http://127.0.0.1:3000'"));
        assert.ok(code.includes("path: '" + page.path + "'"));
        assert.ok(code.includes('expectedStatus: ' + expected + ','));
      }
    },
  );
}
