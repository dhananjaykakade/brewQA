import { maxBytes, readSummary } from '../app/reports/summary.ts';
import { strict as assert } from 'node:assert';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

const sample = JSON.parse(
  readFileSync(new URL('../app/reports/sample.json', import.meta.url), 'utf8'),
);
const load = (text) => readSummary(new Blob([text]));
function sign(report) {
  const body = { ...sample, report };
  delete body.checksum;
  const checksum = createHash('sha256').update(JSON.stringify(body)).digest('hex');
  return JSON.stringify({ ...body, checksum });
}
test('opens the exact v1 summary, including an expected 404', async () => {
  const result = await load(JSON.stringify(sample));
  assert.deepEqual(result, sample);
});
test('opens a failed browser retest with precise scope and failing step', async () => {
  const report = {
    runId: '1'.repeat(32),
    totalTasks: 2,
    retestOf: sample.report.runId,
    selected: ['greeting'],
    planId: 'greeting-smoke',
    sha256: 'a'.repeat(64),
    verdict: 'NOT READY',
    results: [
      {
        id: 'greeting',
        required: true,
        browser: 'chrome',
        steps: 3,
        failedStep: 3,
        outcome: 'FAIL',
        code: 'TEXT_MISMATCH',
        expectedStatus: 200,
        actualStatus: 200,
        durationMs: 2040,
      },
    ],
  };
  assert.deepEqual((await load(sign(report))).report, report);
  report.results[0].failedStep = 5;
  await assert.rejects(load(sign(report)));
});
test('rejects corrupt, re-encoded, unsupported or oversized input before display', async () => {
  const input = JSON.stringify(sample);
  for (const invalid of [
    '{',
    input + '\n',
    input.replace('home', 'new-home'),
    input.replace('"schemaVersion":1', '"schemaVersion":2'),
    input.replace('{"schemaVersion"', '{"schemaVersion":1,"schemaVersion"'),
    '\ufeff' + input,
  ]) {
    await assert.rejects(load(invalid));
  }
  let read = false;
  await assert.rejects(
    readSummary({
      size: maxBytes + 1,
      arrayBuffer() {
        read = true;
      },
    }),
  );
  assert.equal(read, false);
});
test('a valid checksum cannot authorize unknown fields, unsafe labels or contradictory results', async () => {
  const source = sample.report;
  for (const change of [
    { planId: '<img src=x>' },
    { verdict: 'INCOMPLETE' },
    { totalTasks: 1 },
    { url: 'http://localhost:3000' },
    { selected: ['home'] },
    { results: [source.results[0], source.results[0]] },
    { results: [source.results[0], { ...source.results[1], actualStatus: 500 }] },
  ]) {
    await assert.rejects(load(sign({ ...source, ...change })));
  }
});

test('mixes build exits and HTTP results only for application plans', async () => {
  const build = {
    id: 'compile',
    required: true,
    kind: 'build',
    outcome: 'PASS',
    exitCode: 0,
    durationMs: 78,
  };
  const check = {
    id: 'menu',
    required: true,
    kind: 'api',
    outcome: 'PASS',
    expectedStatus: 200,
    actualStatus: 200,
    durationMs: 4,
  };
  const report = { ...sample.report, totalTasks: 2, results: [build, check] };
  assert.deepEqual((await load(sign(report))).report, report);
  for (const results of [
    [{ ...build, exitCode: 2 }, check],
    [{ ...build, exitCode: undefined }, check],
    [{ ...build, kind: 'login' }, check],
    [build, { ...check, kind: undefined }],
    [build, { ...check, exitCode: 0 }],
    [build, { ...check, expectedStatus: undefined }],
  ]) {
    await assert.rejects(load(sign({ ...report, results })));
  }
});
