/**
 * Make sure someone reviewing a new guide can read it before it reaches main.
 * These checks compare addresses without visiting GitHub.
 *
 * @see https://nodejs.org/api/test.html
 */

import { strict as assert } from 'node:assert';
import { sourceRoot } from '../app/components/links.ts';
import { test } from 'node:test';

/** Use a made-up full commit ID to represent a preview of the site. */
const commit = '1a'.repeat(20);
/** Keep the repository fixed even if a build supplies an unexpected value. */
const files = 'https://github.com/dhananjaykakade/brewQA/blob/';

/** A guide that exists only on the proposed branch should open at the reviewed commit. */
test('a preview links to the matching guide revision', () => {
  assert.equal(
    sourceRoot('preview', commit) + 'docs/code-guide.md',
    files + commit + '/docs/code-guide.md',
  );
});

/** Local builds, the published site and malformed preview IDs all use main. */
test('only a preview with a full commit ID can change the source revision', () => {
  assert.equal(sourceRoot(), files + 'main/');
  assert.equal(sourceRoot('production', commit), files + 'main/');
  assert.equal(sourceRoot('development', commit), files + 'main/');
  for (const value of [undefined, '', 'a'.repeat(39), 'z'.repeat(40), commit + '/extra']) {
    assert.equal(sourceRoot('preview', value), files + 'main/');
  }
});
