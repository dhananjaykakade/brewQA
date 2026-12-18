/**
 * Check proposed files for signs of private material. For example, an accidentally included
 * local settings file should be identified by path without printing its contents.
 *
 * @see https://nodejs.org/api/
 */

import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { suspicious } from './secret-rules.mjs';

/** Select the staged version of files when Git is about to make a commit. */
const staged = process.argv.includes('--staged');
/**
 * Read paths or file bytes directly from Git, keeping file names separate even when they
 * contain spaces.
 */
const git = (...args) => execFileSync('git', args, { maxBuffer: 16 * 1024 * 1024 });
/**
 * Choose files included in the pending commit or the wider set of non-ignored workspace files.
 */
const paths = staged
  ? git('diff', '--cached', '--name-only', '-z', '--diff-filter=ACMRT')
  : git('ls-files', '--cached', '--others', '--exclude-standard', '-z');

/**
 * Collect only flagged paths for review. Binary contents are skipped while file names are still
 * checked.
 */
const findings = [];
for (const path of paths.toString().split('\0').filter(Boolean)) {
  const data = staged ? git('show', ':' + path) : readFileSync(path);
  const content = data.includes(0) ? '' : data.toString();
  if (suspicious(path, content)) findings.push(path);
}
if (findings.length) throw new Error('Review potential secrets in ' + findings.join(', '));
console.info('Local secret checks passed for ' + (staged ? 'staged files.' : 'workspace files.'));
