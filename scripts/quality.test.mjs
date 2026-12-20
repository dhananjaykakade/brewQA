/**
 * These tests exercise the same repository rules used by contributors. Examples include a
 * correct work branch with a poorly formatted pull request title.
 *
 * @see https://nodejs.org/api/test.html
 * @see https://www.conventionalcommits.org/en/v1.0.0/
 */

import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { strict as assert } from 'node:assert';
import { join } from 'node:path';
import { spawnSync } from 'node:child_process';
import { suspicious } from './secret-rules.mjs';
import { test } from 'node:test';
import { tmpdir } from 'node:os';

/** Run the policy script as a separate command so the tests see the same exit status as Git. */
function policy(...args) {
  return spawnSync(process.execPath, ['scripts/policy.mjs', ...args], { encoding: 'utf8' }).status;
}

/** Accept names such as fix/http-redirect and reject protected or unfinished branch names. */
test('work branches exclude main, invalid prefixes and empty slugs', () => {
  for (const branch of ['chore/bootstrap', 'fix/http-redirect', 'test/contract-v1']) {
    assert.equal(policy('branch', branch), 0);
  }
  for (const branch of ['main', 'feature/new', 'docs/', 'fix/../main']) {
    assert.equal(policy('branch', branch), 1);
  }
});

/**
 * Check only the first line of a commit message. The explanation below it can be ordinary
 * prose.
 */
test('Conventional Commit checks apply only to the subject', (t) => {
  const directory = mkdtempSync(join(tmpdir(), 'brewqa-message-'));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const file = join(directory, 'COMMIT_EDITMSG');
  writeFileSync(file, 'build(web)!: pin Node\n\nExplanation\n');
  assert.equal(policy('message', file), 0);
  writeFileSync(file, 'unscoped change\n\ndocs: ignored body');
  assert.equal(policy('message', file), 1);
});

/** Prove that a valid branch still needs a correctly formatted pull request title. */
test('PR titles require a conventional subject even when a work branch is valid', (t) => {
  const directory = mkdtempSync(join(tmpdir(), 'brewqa-title-'));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const file = join(directory, 'pr-title.txt');
  assert.equal(policy('branch', 'feat/local-discovery'), 0);
  writeFileSync(file, 'Feat/local discovery\n');
  assert.equal(policy('message', file), 1);
  writeFileSync(file, 'feat(local-discovery): add local discovery support\n');
  assert.equal(policy('message', file), 0);
});

/**
 * Check that sample key material and private evidence paths raise warnings while a safe
 * template remains usable.
 */
test('secret checks flag key material and evidence without rejecting templates', () => {
  assert.ok(suspicious('app/.env.local', ''));
  assert.ok(suspicious('engine/.brewqa/runs/report.json', '{}'));
  assert.ok(suspicious('config.txt', 'ghp_' + 'a'.repeat(36)));
  assert.ok(suspicious('cert.txt', ['-----BEGIN', 'PRIVATE KEY-----'].join(' ')));
  assert.equal(suspicious('.env.example', 'TOKEN='), false);
  assert.equal(suspicious('app.ts', 'const value = process.env.API_KEY'), false);
});

/** Check that the offline example matches a real in-memory query and simulated access decisions. */
test('the security example reproduces the documented isolated observations', () => {
  const run = spawnSync(process.execPath, ['fixtures/security/observe.mjs'], {
    encoding: 'utf8',
    timeout: 10000,
  });
  assert.equal(run.status, 0, run.stderr);
  const example = JSON.parse(readFileSync('fixtures/security/controls.json', 'utf8'));
  assert.deepEqual(JSON.parse(run.stdout), example);
});
