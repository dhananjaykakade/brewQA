import { pages, statusExample } from '../app/examples/status.ts';
import { strict as assert } from 'node:assert';
import { test } from 'node:test';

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
