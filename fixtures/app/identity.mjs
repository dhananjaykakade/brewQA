/**
 * Prepare a temporary sign-in for the local menu example. Use fresh throwaway values for one
 * test. This sample comparison is unsuitable for storing real account passwords.
 *
 * @see https://nodejs.org/api/
 */

import { mkdir, writeFile } from 'node:fs/promises';
import { createHash } from 'node:crypto';
/** Read both test values from the environment. A missing username or password stops setup. */
const { BREWQA_TEST_USER: user, BREWQA_TEST_PASSWORD: password } = process.env;
if (!user || !password) throw new Error('Set a disposable test identity first');
/**
 * Make one fingerprint from the pair. The server compares the fingerprint of a submitted pair
 * with this one.
 */
const hash = createHash('sha256')
  .update(JSON.stringify([user, password]))
  .digest('hex');
/**
 * Keep the comparison file beside the sample app in .brewqa so it can be removed after the
 * test.
 */
const directory = new URL('./.brewqa/', import.meta.url);
await mkdir(directory, { recursive: true, mode: 0o700 });
await writeFile(new URL('identity', directory), hash, { mode: 0o600 });
