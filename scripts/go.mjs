import { mkdtempSync, readdirSync, rmSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import { join } from 'node:path';
import { tmpdir } from 'node:os';

const staged = process.argv[2] === '--format';
const files = staged
  ? process.argv.slice(3)
  : readdirSync('engine', { recursive: true })
      .filter((file) => file.endsWith('.go'))
      .map((file) => join('engine', file));

if (files.length === 0) throw new Error('No Go files found.');
for (const file of files) {
  const changed = execFileSync('gofmt', ['-l', file], { encoding: 'utf8' }).trim();
  if (changed) throw new Error(`Run gofmt -w on ${changed}`);
}

if (!staged) {
  const go = (...args) => execFileSync('go', args, { cwd: 'engine', stdio: 'inherit' });
  go('vet', './...');
  go('test', '-count=1', './...');
  go('build', './...');
  // The bootstrap module has tests only. Compile the test binary explicitly.
  const output = mkdtempSync(join(tmpdir(), 'brewqa-check-'));
  try {
    go('test', '-c', '-o', join(output, 'contract.test'), '.');
  } finally {
    rmSync(output, { recursive: true, force: true });
  }
}
