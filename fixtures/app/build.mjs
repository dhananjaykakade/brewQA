/**
 * This sample build turns a small coffee menu into a file the local server can import. It
 * writes only to the sample app’s .brewqa folder. Editing this file changes the fingerprint in
 * the 1.3 example.
 *
 * @see https://nodejs.org/api/
 */

import { mkdir, readFile, writeFile } from 'node:fs/promises';

/**
 * Read the blend names and require a nonempty list of short lowercase words. For example, decaf
 * passes and an empty name stops the build.
 */
const { blends } = JSON.parse(await readFile('menu.json', 'utf8'));
if (
  !Array.isArray(blends) ||
  !blends.length ||
  !blends.every((item) => typeof item === 'string' && /^[a-z]{1,24}$/.test(item))
)
  throw new Error('Invalid menu');
await mkdir('.brewqa', { recursive: true, mode: 0o700 });
await writeFile('.brewqa/menu.mjs', 'export default ' + JSON.stringify(blends) + ';\n', {
  mode: 0o600,
});
