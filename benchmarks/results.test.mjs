import { aggregate, readBatch, summarize } from './results.mjs';
import assert from 'node:assert/strict';
import { test } from 'node:test';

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

test('nearest ranks use successful samples without reordering raw trials', () => {
  const rows = Array.from({ length: 20 }, (_, i) => ({ ...batch().trials[0], startupNs: 20 - i }));
  assert.deepEqual(summarize(rows).startupNs, { count: 20, p50: 10, p95: 19 });
  assert.deepEqual(summarize(rows.slice(0, 5)).startupNs, { count: 5, p50: 18, p95: 20 });
  assert.equal(rows[0].startupNs, 20);
});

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
