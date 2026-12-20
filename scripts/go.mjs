/**
 * The commit check looks at Go formatting. The full verification also tests and builds the
 * engine, then exercises discovery, plan review and assistant connections.
 *
 * @see https://go.dev/doc/
 * @see https://nodejs.org/api/
 */

import { mkdtempSync, readdirSync, rmSync } from 'node:fs';
import { execFileSync } from 'node:child_process';
import { join } from 'node:path';
import { tmpdir } from 'node:os';

/** Recognize the formatting-only mode used before a commit. */
const staged = process.argv[2] === '--format';
/**
 * Use the selected file paths for a commit or collect all Go source files for full
 * verification.
 */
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
  if (process.env.GITHUB_ACTIONS === 'true') process.env.BREWQA_TEST_BROWSER = 'chrome';
  /**
   * Run Go commands inside the engine module and pass errors back to the caller. For example, a
   * failed test stops the build.
   */
  const go = (...args) => execFileSync('go', args, { cwd: 'engine', stdio: 'inherit' });
  go('vet', './...');
  // Both the CLI and browser packages launch Chromium. Avoid simultaneous
  // cold starts competing for a hosted runner within the same task deadline.
  const scheduling = process.env.BREWQA_TEST_BROWSER ? ['-p=1'] : [];
  go('test', ...scheduling, '-count=1', './...');
  if (process.env.BREWQA_TEST_BROWSER)
    console.info(
      'Verified live Chromium interactions, visual regression, page diagnostics and retests.',
    );
  else console.info('Live Chromium fixture skipped. Set BREWQA_TEST_BROWSER=chrome to enable it.');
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
    execFileSync(process.execPath, ['scripts/agents.mjs', cli, output], {
      stdio: 'inherit',
      timeout: 90000,
    });
  } finally {
    rmSync(output, { recursive: true, force: true });
  }
}
