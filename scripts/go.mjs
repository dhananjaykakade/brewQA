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
  const output = mkdtempSync(join(tmpdir(), 'brewqa-check-'));
  try {
    const cli = join(output, process.platform === 'win32' ? 'brewqa.exe' : 'brewqa');
    go('build', '-trimpath', '-o', cli, './cmd/brewqa');
    execFileSync(cli, ['--version'], { stdio: 'inherit' });
    const inventory = JSON.parse(
      execFileSync(cli, ['discover', '--root', 'apps/web', '--json'], { encoding: 'utf8' }),
    );
    if (
      inventory.project.framework !== 'Next.js' ||
      !inventory.project.candidateRoutes.some(
        (route) => route.path === '/' && route.kind === 'page',
      )
    ) {
      throw new Error('BrewQA did not recognize the Next.js preview home page.');
    }
    console.info('Verified native CLI discovery on apps/web.');
    const plan = 'packages/contracts/examples/espresso-dependencies.v1.json';
    const preview = JSON.parse(
      execFileSync(cli, ['plan', '--root', '.', '--plan', plan, '--json'], { encoding: 'utf8' }),
    );
    if (
      !/^[a-f0-9]{64}$/.test(preview.review.sha256) ||
      preview.review.executionOrder.join(',') !== 'home,missing-page'
    ) {
      throw new Error('The CLI did not produce the expected dependency preview.');
    }
    console.info('Verified offline plan preview.');
  } finally {
    rmSync(output, { recursive: true, force: true });
  }
}
