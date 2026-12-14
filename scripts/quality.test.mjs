import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { strict as assert } from 'node:assert';
import { join } from 'node:path';
import { spawnSync } from 'node:child_process';
import { suspicious } from './secret-rules.mjs';
import { test } from 'node:test';
import { tmpdir } from 'node:os';

function policy(...args) {
  return spawnSync(process.execPath, ['scripts/policy.mjs', ...args], { encoding: 'utf8' }).status;
}

test('work branches exclude main, invalid prefixes and empty slugs', () => {
  for (const branch of ['chore/bootstrap', 'fix/http-redirect', 'test/contract-v1']) {
    assert.equal(policy('branch', branch), 0);
  }
  for (const branch of ['main', 'feature/new', 'docs/', 'fix/../main']) {
    assert.equal(policy('branch', branch), 1);
  }
});

test('Conventional Commit checks apply only to the subject', (t) => {
  const directory = mkdtempSync(join(tmpdir(), 'brewqa-message-'));
  t.after(() => rmSync(directory, { recursive: true, force: true }));
  const file = join(directory, 'COMMIT_EDITMSG');
  writeFileSync(file, 'build(web)!: pin Node\n\nExplanation\n');
  assert.equal(policy('message', file), 0);
  writeFileSync(file, 'unscoped change\n\ndocs: ignored body');
  assert.equal(policy('message', file), 1);
});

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

test('secret checks flag key material and evidence without rejecting templates', () => {
  assert.ok(suspicious('app/.env.local', ''));
  assert.ok(suspicious('engine/.brewqa/runs/report.json', '{}'));
  assert.ok(suspicious('config.txt', 'ghp_' + 'a'.repeat(36)));
  assert.ok(suspicious('cert.txt', ['-----BEGIN', 'PRIVATE KEY-----'].join(' ')));
  assert.equal(suspicious('.env.example', 'TOKEN='), false);
  assert.equal(suspicious('app.ts', 'const value = process.env.API_KEY'), false);
});
