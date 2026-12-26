/**
 * These tests try both original and deliberately changed report files. For example, a passing
 * summary that contains a required failure should be rejected even if its checksum was
 * recalculated.
 *
 * @see https://nodejs.org/api/test.html
 */

import { compareRuns, firstProblem, nextStep } from '../app/reports/retest.ts';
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

/** The café always expects the same drink, including when milk is unavailable. */
test('compares both sample files in either order and keeps the failed step', async () => {
  const coffee = JSON.parse(readFileSync(new URL('../app/reports/coffee.json', import.meta.url)));
  const earlier = await load(JSON.stringify(coffee.earlier));
  const retest = await load(JSON.stringify(coffee.retest));
  for (const pair of [compareRuns(earlier, retest), compareRuns(retest, earlier)]) {
    assert.equal(pair.earlier.report.results[0].failedStep, 7);
    assert.equal(pair.earlier.report.results[0].workflow.matched, 3);
    assert.equal(pair.retest.report.results[0].workflow.matched, 4);
    assert.match(nextStep(firstProblem(pair.earlier.report.results)), /warning/);
    assert.equal(firstProblem(pair.retest.report.results), undefined);
  }
  // Each change can pass a single-file check. The pair must still agree.
  for (const fields of [
    { browser: 'edge' },
    { workflow: { checkpoints: [1, 4, 5, 7], matched: 4 } },
    { steps: 8, workflow: { checkpoints: [1, 3, 5, 8], matched: 4 } },
  ]) {
    const changed = await load(
      sign({
        ...retest.report,
        results: [{ ...retest.report.results[0], ...fields }],
      }),
    );
    assert.throws(() => compareRuns(earlier, changed), /expectations/);
  }
});

/** An identical plan name or a fresh checksum cannot link independent runs. */
test('requires a direct link, matching scope and unchanged expectations', async () => {
  const { runId, ...rest } = sample.report;
  const [home, missing] = rest.results;
  const retest = { runId: '4'.repeat(32), retestOf: runId, selected: ['missing-page'], ...rest };
  const first = await load(JSON.stringify(sample));
  const repeat = await load(sign(retest));
  assert.equal(compareRuns(repeat, first).earlier, first);
  assert.throws(() => compareRuns(first, first), /unlinked/);
  for (const change of [
    { retestOf: '5'.repeat(32) },
    { sha256: '0'.repeat(64) },
    { totalTasks: 3 },
    { planId: 'different' },
    { results: [missing, home] },
    { results: [home, { ...missing, required: false }] },
    { results: [home, { ...missing, expectedStatus: 200, actualStatus: 200 }] },
  ]) {
    const other = await load(sign({ ...retest, ...change }));
    assert.throws(() => compareRuns(first, other), /unlinked|plan|expectations/);
  }
  // When someone rechecks a retest, the immediate parent limits the selection.
  const part = await load(sign({ ...retest, selected: ['home'], results: [home] }));
  const next = await load(sign({ ...part.report, runId: '6'.repeat(32), retestOf: retest.runId }));
  assert.equal(compareRuns(part, next).earlier, part);
  assert.throws(() => compareRuns(first, next), /unlinked/);
  const wider = await load(sign({ ...next.report, results: [home, missing] }));
  assert.throws(() => compareRuns(part, wider), /expectations/);
  const cycle = await load(sign({ ...part.report, retestOf: next.report.runId }));
  assert.throws(() => compareRuns(cycle, next), /unlinked/);
});

/** Prefer the failed sign-in to a blocked basket and keep optional issues visible. */
test('guidance points to the earlier cause, cancellation and optional checks', () => {
  const blocked = { required: true, outcome: 'BLOCKED', code: 'PREREQUISITE_FAILED' };
  const optional = { required: false, outcome: 'FAIL', code: 'VISUAL_MISMATCH' };
  const signIn = { required: true, outcome: 'FAIL', code: 'STATUS_MISMATCH' };
  const app = { required: true, outcome: 'ERROR', code: 'HTTP_UNAVAILABLE' };
  assert.equal(firstProblem([optional, blocked, signIn]), signIn);
  assert.equal(firstProblem([app, signIn]), signIn);
  assert.match(nextStep(app), /original address/);
  assert.equal(firstProblem([optional]), optional);
  assert.equal(firstProblem([blocked]), blocked);
  assert.match(nextStep(blocked), /earlier check/);
  assert.match(nextStep({ code: 'CANCELLED' }), /unfinished/);
  assert.match(nextStep({ code: 'REPLAY_TARGET_CHANGED' }), /record and review/);
  assert.match(nextStep({ code: 'VALIDITY_MISMATCH' }), /practice answer/);
  assert.match(nextStep({ outcome: 'ERROR', code: 'OTHER' }), /could not finish/);
});
/** Check that even a re-signed report cannot skip a screen or count a failed result. */
test('workflow progress follows the approved steps and keeps private text out', async () => {
  const row = {
    id: 'coffee',
    required: true,
    kind: 'browser',
    browser: 'chrome',
    steps: 5,
    failedStep: 3,
    audit: true,
    workflow: { checkpoints: [1, 3, 5], matched: 1 },
    outcome: 'FAIL',
    code: 'SCREEN_ERROR',
    expectedStatus: 200,
    actualStatus: 200,
    durationMs: 100,
  };
  const report = { ...sample.report, totalTasks: 1, verdict: 'NOT READY', results: [row] };
  /** Load the same coffee report after one change, such as a different failed step. */
  const changed = (fields) => load(sign({ ...report, results: [{ ...row, ...fields }] }));
  assert.deepEqual((await load(sign(report))).report, report);
  await changed({ failedStep: 2 });
  await changed({ code: 'SCREEN_UNSETTLED' });
  for (const fields of [
    { workflow: undefined },
    { workflow: { ...row.workflow, text: 'private' } },
    { workflow: { ...row.workflow, matched: 2 } },
    { workflow: { ...row.workflow, matched: 0 } },
    { workflow: { checkpoints: [1, 1, 5], matched: 2 } },
    { workflow: { checkpoints: [1, 4, 3, 5], matched: 1 } },
    { workflow: { checkpoints: [2, 5], matched: 1 } },
    { workflow: { checkpoints: [1, 3], matched: 1 } },
    { audit: undefined },
    { failedStep: undefined },
    { actualStatus: 404 },
    { failedStep: 2, code: 'SCREEN_UNSETTLED' },
    { failedStep: 2, code: 'TEXT_MISMATCH' },
  ])
    await assert.rejects(changed(fields));
  const passed = { ...row, failedStep: undefined, code: undefined, outcome: 'PASS' };
  const good = { ...passed, workflow: { ...row.workflow, matched: 3 } };
  await assert.rejects(
    load(sign({ ...report, verdict: 'PASSED CHECKED SCOPE', results: [passed] })),
  );
  await load(sign({ ...report, verdict: 'PASSED CHECKED SCOPE', results: [good] }));
  const plain = { ...good, id: 'other', workflow: undefined };
  await assert.rejects(load(sign({ ...report, totalTasks: 2, results: [row, plain] })));
});

/** An altered milk checkbox can block step 2, never the opening or final text check. */
test('a changed replay control can only block an action between two text checks', async () => {
  const row = {
    id: 'drink',
    required: true,
    kind: 'browser',
    browser: 'chrome',
    steps: 4,
    failedStep: 2,
    audit: true,
    workflow: { checkpoints: [1, 4], matched: 1 },
    outcome: 'BLOCKED',
    code: 'REPLAY_TARGET_CHANGED',
    expectedStatus: 200,
    actualStatus: 200,
    durationMs: 90,
  };
  const report = { ...sample.report, totalTasks: 1, verdict: 'INCOMPLETE', results: [row] };
  assert.deepEqual((await load(sign(report))).report, report);
  for (const fields of [
    { workflow: undefined },
    { workflow: { checkpoints: [1, 3, 4], matched: 1 } },
    { workflow: { checkpoints: [1, 4], matched: 2 } },
    { failedStep: 1 },
    { failedStep: 4 },
    { outcome: 'ERROR' },
    { actualStatus: 403 },
    { choice: 1 },
    { targetSHA256: 'secret' },
  ])
    await assert.rejects(load(sign({ ...report, results: [{ ...row, ...fields }] })));
});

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
  const saved = await load(raw);
  const { report } = saved;
  assert.equal(compareRuns(await load(JSON.stringify(sample)), saved).retest, saved);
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
/**
 * An invalid answer can be a successful test. Recalculate the checksum on each
 * mutation to prove the viewer also checks the meaning of the observed result.
 */
test('keeps rule outcomes private and rejects impossible or unverified passes', async () => {
  const result = {
    id: 'one-letter',
    required: true,
    kind: 'browser',
    browser: 'chrome',
    steps: 2,
    audit: true,
    rule: { case: 'invalid', expected: 'invalid', observed: 'ariaInvalid' },
    outcome: 'PASS',
    expectedStatus: 200,
    actualStatus: 200,
    durationMs: 43,
  };
  const report = { ...sample.report, totalTasks: 1, results: [result] };
  assert.deepEqual((await load(sign(report))).report, report);
  for (const rule of [
    { case: 'valid', expected: 'valid', observed: 'valid' },
    { case: 'boundary', expected: 'rangeOverflow', observed: 'rangeOverflow' },
    { case: 'invalid', expected: 'approvedText', observed: 'approvedText' },
    { case: 'valid', expected: 'approvedValue', observed: 'approvedValue' },
  ]) {
    const data = await load(sign({ ...report, results: [{ ...result, rule }] }));
    assert.deepEqual(data.report.results[0].rule, rule);
  }
  for (const change of [
    { audit: undefined },
    { steps: undefined },
    { rule: { ...result.rule, case: 'valid' } },
    { rule: { ...result.rule, case: 'unspecified' } },
    { rule: { ...result.rule, value: 'private' } },
    { rule: { ...result.rule, observed: 'private' } },
    { rule: { ...result.rule, observed: 'notChecked' } },
    { rule: { ...result.rule, observed: 'valid' } },
    { rule: { ...result.rule, observed: 'differentText' } },
    { rule: { ...result.rule, expected: 'typeMismatch' } },
  ]) {
    await assert.rejects(load(sign({ ...report, results: [{ ...result, ...change }] })));
  }
  const other = { ...result, id: 'second', rule: undefined };
  await assert.rejects(load(sign({ ...report, totalTasks: 2, results: [result, other] })));
});

/** A final assertion that disagrees and an unreachable assertion need different explanations. */
test('distinguishes a rule mismatch from an incomplete comparison and a failed page audit', async () => {
  const row = {
    id: 'group',
    required: true,
    kind: 'browser',
    browser: 'chrome',
    steps: 2,
    failedStep: 2,
    audit: true,
    issues: undefined,
    rule: { case: 'invalid', expected: 'rangeOverflow', observed: 'stepMismatch' },
    outcome: 'FAIL',
    code: 'VALIDITY_MISMATCH',
    expectedStatus: 200,
    actualStatus: 200,
    durationMs: 2112,
  };
  /** Replace one part of a verified failure, for example the reported step. */
  const read = (change) =>
    load(
      sign({
        ...sample.report,
        totalTasks: 1,
        verdict: 'NOT READY',
        results: [{ ...row, ...change }],
      }),
    );
  const original = await read({});
  // The same input can show a different error after a change. A different
  // expected error, even one that makes the new result pass, changes the test.
  const { runId, ...plan } = original.report;
  const retry = { runId: '7'.repeat(32), retestOf: runId, selected: [row.id], ...plan };
  const otherRule = { ...row.rule, expected: 'typeMismatch' };
  const altered = await load(sign({ ...retry, results: [{ ...row, rule: otherRule }] }));
  assert.throws(() => compareRuns(original, altered), /expectations/);
  const unchecked = { ...row.rule, observed: 'notChecked' };
  await read({ rule: unchecked, code: 'ELEMENT_MISSING' });
  await read({ rule: unchecked, failedStep: 1 });
  await read({
    rule: { ...row.rule, observed: 'rangeOverflow' },
    failedStep: undefined,
    code: 'DOM_ISSUES',
    issues: [{ code: 'UNLABELED_FIELD', count: 1 }],
  });
  await read({
    rule: { ...row.rule, observed: 'rangeOverflow' },
    failedStep: undefined,
    code: 'CONSOLE_ERROR',
  });
  await read({
    rule: { case: 'boundary', expected: 'approvedText', observed: 'differentText' },
    code: 'TEXT_MISMATCH',
  });
  await assert.rejects(read({ rule: unchecked }));
  await assert.rejects(read({ failedStep: 1 }));
  await assert.rejects(read({ code: 'INPUT_MISMATCH' }));
  await assert.rejects(read({ rule: { ...row.rule, observed: 'rangeOverflow' } }));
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
  // A receipt may change, but raising the allowed difference is a new plan.
  const { runId, ...plan } = report;
  const retry = { runId: '8'.repeat(32), retestOf: runId, selected: [row.id], ...plan };
  const altered = await load(
    sign({
      ...retry,
      results: [{ ...row, visual: { ...image, maxChangedPixels: 12 } }],
    }),
  );
  const earlier = await load(sign(report));
  assert.throws(() => compareRuns(earlier, altered), /expectations/);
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
