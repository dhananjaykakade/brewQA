import { mkdir, writeFile } from 'node:fs/promises';
import { createHash } from 'node:crypto';
const { BREWQA_TEST_USER: user, BREWQA_TEST_PASSWORD: password } = process.env;
if (!user || !password) throw new Error('Set a disposable test identity first');
const hash = createHash('sha256')
  .update(JSON.stringify([user, password]))
  .digest('hex');
const directory = new URL('./.brewqa/', import.meta.url);
await mkdir(directory, { recursive: true, mode: 0o700 });
await writeFile(new URL('identity', directory), hash, { mode: 0o600 });
