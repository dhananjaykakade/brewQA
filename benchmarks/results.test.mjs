/**
 * The tests use small sets of known numbers so that each expected benchmark statistic can be
 * checked by hand.
 *
 * @see https://nodejs.org/api/test.html
 */

import { aggregate, parseBrowser, readBatch, summarize } from './results.mjs';
import assert from 'node:assert/strict';
import { test } from 'node:test';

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
