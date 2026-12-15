export const batches = 5;
export const trialsPerBatch = 5;
const metrics = ['discoveryNs', 'firstResultNs', 'suiteNs', 'reportNs', 'allocatedBytes'];
const failures = ['DISCOVERY_FAILED', 'SUITE_FAILED', 'REPORT_FAILED', 'CANCELLED'];

// Keep only known measurements. Never copy subprocess diagnostics into the report.
export function readBatch(raw) {
  let data;
  try {
    data = JSON.parse(raw);
  } catch {
    throw new Error('Invalid benchmark JSON');
  }
  if (
    typeof data?.goVersion !== 'string' ||
    !/^go\d+\.\d+(?:\.\d+)?$/.test(data.goVersion) ||
    typeof data.planSha256 !== 'string' ||
    !/^[a-f0-9]{64}$/.test(data.planSha256) ||
    !Array.isArray(data.trials) ||
    data.trials.length !== trialsPerBatch
  ) {
    throw new Error('Invalid benchmark batch');
  }
  const trials = data.trials.map((row) => {
    const trial = {};
    if (row?.error !== undefined) {
      if (!failures.includes(row.error)) throw new Error('Invalid benchmark outcome');
      trial.error = row.error;
    }
    for (const key of metrics) {
      if (!Number.isSafeInteger(row?.[key]) || row[key] < (trial.error ? 0 : 1)) {
        throw new Error('Invalid benchmark measurement');
      }
      trial[key] = row[key];
    }
    if (trial.firstResultNs > trial.suiteNs) throw new Error('Inconsistent suite timing');
    return trial;
  });
  return { goVersion: data.goVersion, planSha256: data.planSha256, trials };
}

function percentiles(values) {
  values.sort((a, b) => a - b);
  const rank = (p) => values[Math.ceil((p * values.length) / 100) - 1] ?? null;
  return { count: values.length, p50: rank(50), p95: rank(95) };
}

// Startup and the Go suite are independent. A failure in one does not
// invalidate the other. Exclude incomplete suites from all suite metrics.
export function summarize(rows) {
  const started = rows.filter((row) => !row.startupError);
  const completed = rows.filter((row) => !row.error);
  const mixed = (n) => n > 0 && n < rows.length;
  return {
    attempts: rows.length,
    startupFailures: rows.length - started.length,
    suiteFailures: rows.length - completed.length,
    flakyScenarios: Number(mixed(started.length)) + Number(mixed(completed.length)),
    startupNs: percentiles(started.map((row) => row.startupNs)),
    ...Object.fromEntries(
      metrics.map((key) => [key, percentiles(completed.map((row) => row[key]))]),
    ),
  };
}

export function aggregate(series) {
  if (series.length !== batches || series.some((group) => group.length !== trialsPerBatch)) {
    throw new Error('Incomplete benchmark series');
  }
  const cold = series.map(([first]) => first);
  const warm = series.flatMap((group) => group.slice(1));
  return {
    cold: { ...summarize(cold), trials: cold },
    warm: { ...summarize(warm), trials: warm },
  };
}
