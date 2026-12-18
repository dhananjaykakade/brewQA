/**
 * These tests try both original and deliberately changed report files. For example, a passing
 * summary that contains a required failure should be rejected even if its checksum was
 * recalculated.
 *
 * @see https://nodejs.org/api/test.html
 */

import { maxBytes, readScreenshot, readSummary } from '../app/reports/summary.ts';
import { strict as assert } from 'node:assert';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

/** Start with the same saved report that visitors can open on the website. */
const sample = JSON.parse(
  readFileSync(new URL('../app/reports/sample.json', import.meta.url), 'utf8'),
);
/** Present text as a local file so the test uses the same reader as the file picker. */
const load = (text) => readSummary(new Blob([text]));
/**
 * Recalculate a test checksum after an edit. This lets a test reach the rules beyond a simple
 * byte comparison.
 */
function sign(report) {
  const body = { ...sample, report };
  delete body.checksum;
  const checksum = createHash('sha256').update(JSON.stringify(body)).digest('hex');
  return JSON.stringify({ ...body, checksum });
}
/** Check that an expected 404 is shown as a success in the original summary. */
test('opens the exact v1 summary, including an expected 404', async () => {
  const result = await load(JSON.stringify(sample));
  assert.deepEqual(result, sample);
});
/**
 * Read a Go-generated retest with a prerequisite, then change field order and verify the reader
 * rejects it.
 */
test('reads canonical Go retest bytes with a prerequisite and rejects reordered fields', async () => {
  // Encoded by engine/internal/evidence.summary.encode for the two-check Espresso example.
  // Keep the original bytes and checksum independent of the viewer's serialization.
  const raw =
    '{"schemaVersion":1,"engineVersion":"0.1.0-dev","startedAt":"2026-12-16T08:00:00.123456789Z",' +
    '"finishedAt":"2026-12-16T08:00:00.177Z","report":{"runId":"02db613071debcd781945634111a440a",' +
    '"retestOf":"aea123ee83719bdd37f74e256d40d0be","selected":["missing-page"],"totalTasks":2,' +
    '"planId":"preview-smoke","sha256":"efcc8c3ddde03f0f24edcb6e2f44e5580a79ee4da50fe6b577bb3872d3865321",' +
    '"verdict":"PASSED CHECKED SCOPE","results":[{"id":"home","required":true,"outcome":"PASS",' +
    '"expectedStatus":200,"actualStatus":200,"durationMs":23},{"id":"missing-page","required":true,' +
    '"outcome":"PASS","expectedStatus":404,"actualStatus":404,"durationMs":14}]},' +
    '"checksum":"514ab1154e53e9944f8c5936a4f94b055dafeb648ea4cf7ef437a9be1f7c372a"}';
  const { report } = await load(raw);
  assert.deepEqual(report.selected, ['missing-page']);
  assert.deepEqual(
    report.results.map((row) => row.id),
    ['home', 'missing-page'],
  );
  const { runId, retestOf, selected, totalTasks, ...rest } = report;
  await assert.rejects(load(sign({ runId, totalTasks, retestOf, selected, ...rest })), /encoding/);
  for (const change of [
    { retestOf: runId },
    { selected: ['unknown'] },
    { selected: ['home', 'home'] },
    { selected: undefined },
  ]) {
    await assert.rejects(load(sign({ ...report, ...change })));
  }
});
/** Keep a failed browser step attached to the correct task and retest selection. */
test('opens a failed browser retest with precise scope and failing step', async () => {
  const report = {
    runId: '1'.repeat(32),
    retestOf: sample.report.runId,
    selected: ['greeting'],
    totalTasks: 2,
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
/** Reject damaged, unsupported or oversized files before their contents are shown. */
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
      /** Make the test fail if the viewer tries to read an oversized file into memory. */
      arrayBuffer() {
        read = true;
      },
    }),
  );
  assert.equal(read, false);
});
/** Try unsafe names, unknown fields and inconsistent outcomes with valid checksums. */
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

/**
 * Confirm that a suite can contain both a build exit code and page statuses without confusing
 * them.
 */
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

/** Check that image fingerprints, changed pixel counts and comparison outcomes agree. */
test('reports keep screenshot hashes, diagnostics and threshold outcomes consistent', async () => {
  const image = {
    sha256: 'b'.repeat(64),
    diffSha256: 'c'.repeat(64),
    changedPixels: 42,
    maxChangedPixels: 2,
  };
  const row = {
    id: 'receipt',
    required: true,
    kind: 'browser',
    browser: 'chrome',
    audit: true,
    capture: true,
    visual: image,
    outcome: 'FAIL',
    code: 'VISUAL_MISMATCH',
    expectedStatus: 200,
    actualStatus: 200,
    durationMs: 90,
  };
  const report = { ...sample.report, totalTasks: 1, verdict: 'NOT READY', results: [row] };
  assert.deepEqual((await load(sign(report))).report, report);
  for (const change of [
    { visual: { ...image, changedPixels: 2 } },
    { visual: { ...image, diffSha256: undefined } },
    { visual: { ...image, sha256: '../../other.png' } },
    { capture: undefined },
    { browser: undefined },
    { code: 'DOM_ISSUES' },
  ]) {
    await assert.rejects(load(sign({ ...report, results: [{ ...row, ...change }] })));
  }
  const audit = {
    id: 'menu',
    required: true,
    kind: 'browser',
    browser: 'edge',
    audit: true,
    issues: [{ code: 'DUPLICATE_ID', count: 2 }],
    outcome: 'FAIL',
    code: 'DOM_ISSUES',
    expectedStatus: 200,
    actualStatus: 200,
    durationMs: 18,
  };
  assert.deepEqual((await load(sign({ ...report, results: [audit] }))).report.results[0], audit);
  audit.issues[0].code = 'PRIVATE_PAGE_DATA';
  await assert.rejects(load(sign({ ...report, results: [audit] })));
});

/**
 * Try a different picture, invalid format and oversized file to ensure they cannot be displayed
 * as the approved screenshot.
 */
test('rejects a different image, non-PNG or oversized image before display', async () => {
  const data = Buffer.alloc(40);
  Buffer.from('89504e470d0a1a0a0000000d49484452', 'hex').copy(data);
  data.writeUInt32BE(1280, 16);
  data.writeUInt32BE(900, 20);
  await assert.rejects(readScreenshot(new Blob([data]), 'a'.repeat(64)), /checksum/);
  await assert.rejects(readScreenshot(new Blob([Buffer.alloc(48)]), 'a'.repeat(64)), /format/);
  await assert.rejects(readScreenshot({ size: 5 * 1024 * 1024 + 1 }, 'a'.repeat(64)), /size/);
});
