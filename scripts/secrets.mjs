import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { suspicious } from './secret-rules.mjs';

const staged = process.argv.includes('--staged');
const git = (...args) => execFileSync('git', args, { maxBuffer: 16 * 1024 * 1024 });
const paths = staged
  ? git('diff', '--cached', '--name-only', '-z', '--diff-filter=ACMRT')
  : git('ls-files', '--cached', '--others', '--exclude-standard', '-z');

const findings = [];
for (const path of paths.toString().split('\0').filter(Boolean)) {
  const data = staged ? git('show', ':' + path) : readFileSync(path);
  const content = data.includes(0) ? '' : data.toString();
  if (suspicious(path, content)) findings.push(path);
}
if (findings.length) throw new Error('Review potential secrets in ' + findings.join(', '));
console.info('Local secret checks passed for ' + (staged ? 'staged files.' : 'workspace files.'));
