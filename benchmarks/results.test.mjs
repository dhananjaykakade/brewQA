/**
 * The tests use small sets of known numbers so that each expected benchmark statistic can be
 * checked by hand.
 *
 * @see https://nodejs.org/api/test.html
 */

import { adapterBrowser, receiptPlan, receipts } from './adapters.mjs';
import { aggregate, parseBrowser, readBatch, summarize } from './results.mjs';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { spawnSync } from 'node:child_process';
import { test } from 'node:test';

/** Only the fixed comparison can run. A URL or an implicit screenshot grant must fail. */
test('the adapter comparison requires a browser and explicit screenshot permission', () => {
  const args = ['--browser', 'chrome', '--allow-screenshots'];
  for (const name of ['chrome', 'chromium', 'edge'])
    assert.equal(adapterBrowser([args[0], name, args[2]]), name);
  for (const invalid of [
    [],
    args.slice(0, 2),
    ['--browser', 'other', args[2]],
    [...args, '--target', 'http://127.0.0.1:3000'],
    ['--browser', 'chrome', '--save'],
  ]) {
    assert.throws(() => adapterBrowser(invalid), /--allow-screenshots/);
  }
});

/** Refuse a custom target before building anything, without printing a user's private URL. */
test('the adapter command rejects extra arguments without emitting a report or echoing input', () => {
  const script = fileURLToPath(new URL('./adapters.mjs', import.meta.url));
  const attempt = spawnSync(
    process.execPath,
    [script, '--browser', 'chrome', '--allow-screenshots', '--target', 'https://private.invalid'],
    { encoding: 'utf8', timeout: 5000, windowsHide: true },
  );
  assert.equal(attempt.status, 1);
  assert.equal(attempt.stdout, '');
  assert.match(attempt.stderr, /^Comparison incomplete\. Use --browser /);
  assert.doesNotMatch(attempt.stderr, /private\.invalid/);
});

/** Each tool sees the same single change. A faded footer must not alter the order text. */
test('the receipt controls isolate naming, visibility, keyboard and order changes', () => {
  const pages = receipts();
  assert.equal(new Set(Object.values(pages)).size, 8);
  assert.ok(pages.clean.includes('>Mark as ready<'));
  assert.equal(
    pages.button.replace('data-testid="pay"></button>', 'data-testid="pay">Mark as ready</button>'),
    pages.clean,
  );
  assert.equal(pages.field.replace('<input>', ''), pages.clean);
  assert.equal(pages.language.replace('<html>', '<html lang="en">'), pages.clean);
  assert.equal(pages.contrast.replace('#eeeeee', '#626e67'), pages.clean);
  assert.equal(pages.keyboard.replace(' tabindex="-1"', ''), pages.clean);
  assert.equal(pages.color.replaceAll('#912d31', '#21483b'), pages.clean);
  assert.equal(pages.message.replace("'Order delayed'", "'Order ready'"), pages.clean);
});

/** A timing comparison must never give a read-only audit the receipt's click or capture grants. */
test('each receipt plan keeps only its intended checks and pins the original screenshot', () => {
  const task = (mode, reference) => receiptPlan(4173, mode, reference).tasks[0];
  assert.equal(receiptPlan(4173, 'audit').target, 'http://127.0.0.1:4173');
  for (const port of ['https://example.invalid', 0, 1.5, 65536])
    assert.throws(() => receiptPlan(port, 'audit'));
  const audit = task('audit');
  assert.equal(audit.audit, true);
  assert.ok(!audit.steps && !audit.visual);
  const text = task('text');
  assert.ok(!text.audit && !text.visual);
  assert.equal(text.steps.at(-1).value, 'Order ready');
  const capture = task('capture');
  assert.deepEqual(capture.steps, text.steps);
  assert.deepEqual(capture.visual, { mode: 'capture' });
  const runId = '1'.repeat(32);
  const sha256 = 'a'.repeat(64);
  const compare = task('pixels', { runId, results: [{ visual: { sha256 } }] });
  assert.deepEqual(compare.steps, text.steps);
  assert.deepEqual(compare.visual, {
    mode: 'compare',
    baselineRun: runId,
    sha256,
    maxChangedPixels: 0,
  });
  assert.throws(() => task('pixels'));
  assert.throws(() => task('pixels', { runId: 'invalid', results: [{ visual: { sha256 } }] }));
  assert.throws(() => task('pixels', { runId, results: [{ visual: { sha256: [sha256] } }] }));
  assert.throws(() => task('pixels', { runId, results: [{ visual: { sha256: 'missing' } }] }));
  assert.throws(() => task('upload'));
});

/** Create a complete sample group of basic measurements. */
function batch() {
  return {
    goVersion: 'go1.26.12',
    planSha256: 'b'.repeat(64),
    trials: Array.from({ length: 5 }, () => ({
      discoveryNs: 10,
      firstResultNs: 20,
      suiteNs: 30,
      reportNs: 40,
      allocatedBytes: 50,
    })),
  };
}

/** Add the version and resource readings needed for a browser group. */
function browserBatch() {
  const data = batch();
  data.browserVersion = 'Chrome/143.0.123.4';
  for (const trial of data.trials) {
    Object.assign(trial, {
      runnerCpuNs: 0,
      runnerRssBytes: 100,
      browserCpuNs: 12,
      browserRssBytes: 200,
      childrenCpuNs: 25,
      childrenRssBytes: 300,
      childCount: 3,
    });
  }
  return data;
}

/** Reject an unknown browser or an extra argument before running a measurement. */
test('browser measurement requires one explicit supported browser', () => {
  assert.equal(parseBrowser([]), null);
  for (const browser of ['chrome', 'chromium', 'edge']) {
    assert.equal(parseBrowser(['--browser', browser]), browser);
  }
  for (const args of [
    ['chrome'],
    ['--browser'],
    ['--browser=chrome'],
    ['--target', 'chrome'],
    ['--browser', './chrome'],
    ['--browser', 'firefox'],
    ['--browser', 'chrome', '--browser', 'edge'],
  ]) {
    assert.throws(() => parseBrowser(args), /Usage/);
  }
});

/** Check the limits on browser measurements and remove unrelated diagnostic fields. */
test('browser batches require bounded resources and remove unrelated diagnostics', () => {
  const input = browserBatch();
  input.path = 'private-input';
  input.trials[0].stderr = 'private-input';
  assert.deepEqual(readBatch(JSON.stringify(input), 'chrome'), browserBatch());
  assert.deepEqual(readBatch(JSON.stringify(input)), batch());
  for (const change of [
    { runnerCpuNs: undefined },
    { runnerRssBytes: 0 },
    { browserCpuNs: -1 },
    { browserRssBytes: '56' },
    { childrenCpuNs: 0.5 },
    { childrenRssBytes: Number.MAX_SAFE_INTEGER + 1 },
    { childCount: 0 },
    { childCount: 64 },
    { error: 'RESOURCE_FAILED', childCount: 64 },
  ]) {
    const bad = browserBatch();
    Object.assign(bad.trials[0], change);
    assert.throws(() => readBatch(JSON.stringify(bad), 'chrome'), /Invalid benchmark measurement/);
  }
});

/** Refuse to combine successful browser readings from different versions. */
test('successful browser trials require a consistent, bounded product version', () => {
  const data = browserBatch();
  for (const version of [
    undefined,
    null,
    1,
    'private-input',
    'Chrome/1.2.3',
    'Chrome/1.2.3.1234567',
  ]) {
    data.browserVersion = version;
    assert.throws(
      () => readBatch(JSON.stringify(data), 'chrome'),
      /^Error: Invalid browser version$/,
    );
  }
  data.browserVersion = 'Edg/146.0.111.1';
  const first = readBatch(JSON.stringify(data), 'edge');
  assert.deepEqual(readBatch(JSON.stringify(data), 'edge', first.browserVersion), data);
  data.browserVersion = 'Edg/146.0.111.2';
  assert.throws(
    () => readBatch(JSON.stringify(data), 'edge', first.browserVersion),
    /version changed/,
  );
});

/**
 * Include a valid zero processor reading while excluding incomplete measurements from failed
 * runs.
 */
test('browser percentiles count zero CPU and exclude failed trials with partial resources', () => {
  const data = browserBatch();
  data.trials[0] = { ...batch().trials[0], error: 'BROWSER_MISSING' };
  data.trials[1] = { ...batch().trials[1], error: 'RESOURCE_FAILED', childCount: 0 };
  data.trials[2].childCount = 63;
  assert.throws(() => readBatch(JSON.stringify(data)), /Invalid benchmark outcome/);
  const rows = readBatch(JSON.stringify(data), 'chrome').trials.map((row) => ({
    ...row,
    startupNs: 1,
  }));
  const { cold, warm } = aggregate(
    Array.from({ length: 5 }, () => rows),
    'chrome',
  );
  assert.equal(cold.suiteFailures, 5);
  assert.equal(cold.startupNs.count, 5);
  assert.deepEqual(cold.browserRssBytes, { count: 0, p50: null, p95: null });
  assert.equal(warm.suiteFailures, 5);
  assert.deepEqual(warm.runnerCpuNs, { count: 15, p50: 0, p95: 0 });
  assert.deepEqual(warm.childCount, { count: 15, p50: 3, p95: 63 });
  const failed = batch();
  for (const row of failed.trials) row.error = 'BROWSER_MISSING';
  assert.deepEqual(readBatch(JSON.stringify(failed), 'chrome'), failed);
  const stale = { ...failed, browserVersion: data.browserVersion };
  assert.deepEqual(readBatch(JSON.stringify(stale), 'chrome'), failed);
});

/** Require a complete group of five attempts and discard unrecognized fields. */
test('worker input requires five complete measurements and strips unrelated fields', () => {
  const input = batch();
  input.trials[0].diagnostic = 'private-input';
  assert.deepEqual(readBatch(JSON.stringify(input)), batch());
  assert.throws(() => readBatch('private-input'), /^Error: Invalid benchmark JSON$/);
  for (const change of [
    (data) => data.trials.pop(),
    (data) => (data.trials[0] = null),
    (data) => (data.trials[0].error = 'private-input'),
    (data) => (data.trials[0].firstResultNs = 31),
    (data) => (data.trials[0].allocatedBytes = -1),
    (data) => (data.trials[0].reportNs = '40'),
    (data) => (data.trials[0].suiteNs = 0),
    (data) => (data.planSha256 = 'wrong'),
    (data) => (data.goVersion = null),
  ]) {
    const bad = batch();
    change(bad);
    assert.throws(() => readBatch(JSON.stringify(bad)), /Invalid|Inconsistent/);
  }
});

/** Verify midpoint and high-percentile values while preserving the original trial order. */
test('nearest ranks use successful samples without reordering raw trials', () => {
  const rows = Array.from({ length: 20 }, (_, i) => ({ ...batch().trials[0], startupNs: 20 - i }));
  assert.deepEqual(summarize(rows).startupNs, { count: 20, p50: 10, p95: 19 });
  assert.deepEqual(summarize(rows.slice(0, 5)).startupNs, { count: 5, p50: 18, p95: 20 });
  assert.equal(rows[0].startupNs, 20);
});

/**
 * Confirm that a failed first trial cannot turn a later warm trial into a fresh-start
 * measurement.
 */
test('only the first sample in each process is cold, even if it fails', () => {
  const series = Array.from({ length: 5 }, () =>
    batch().trials.map((trial, i) => ({ ...trial, startupNs: i + 1 })),
  );
  series[0][0].error = 'CANCELLED';
  const { cold, warm } = aggregate(series);
  assert.equal(cold.attempts, 5);
  assert.equal(cold.suiteFailures, 1);
  assert.equal(cold.startupNs.p95, 1);
  assert.equal(warm.attempts, 20);
  assert.equal(warm.suiteFailures, 0);
  assert.ok(warm.trials.every((row) => row.startupNs > 1));
  assert.throws(() => aggregate(series.slice(1)), /Incomplete/);
  series[2].pop();
  assert.throws(() => aggregate(series), /Incomplete/);
});

/**
 * Keep startup and suite failures separate. If every attempt fails, leave the timing
 * percentiles empty.
 */
test('failures stay visible and independent, with no percentiles for a failed series', () => {
  const data = batch();
  Object.assign(data.trials[0], { error: 'REPORT_FAILED', reportNs: 0 });
  const rows = readBatch(JSON.stringify(data)).trials.map((trial) => ({ ...trial, startupNs: 1 }));
  rows[1].startupError = 'TIMEOUT';
  const result = summarize(rows);
  assert.equal(result.attempts, 5);
  assert.equal(result.suiteFailures, 1);
  assert.equal(result.startupFailures, 1);
  assert.equal(result.flakyScenarios, 2);
  assert.equal(result.startupNs.count, 4);
  assert.equal(result.suiteNs.count, 4);
  assert.deepEqual(result.reportNs, { count: 4, p50: 40, p95: 40 });
  const failed = summarize([rows[0]]);
  assert.equal(failed.flakyScenarios, 0);
  assert.deepEqual(failed.reportNs, { count: 0, p50: null, p95: null });
});
