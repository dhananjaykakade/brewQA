/**
 * The benchmark measures five fresh starts and twenty follow-up trials. Failed attempts stay
 * visible alongside the timings of successful attempts.
 */

/** Start five separate groups so the first trial in each can be compared. */
export const batches = 5;
/** Make five attempts per group. Only its first attempt is classified as cold. */
export const trialsPerBatch = 5;
/**
 * Collect time spent on discovery, first result, the full suite and reporting, plus bytes
 * allocated.
 */
const metrics = ['discoveryNs', 'firstResultNs', 'suiteNs', 'reportNs', 'allocatedBytes'];
/** Keep only recognized failure reasons for the basic measurements. */
const failures = ['DISCOVERY_FAILED', 'SUITE_FAILED', 'REPORT_FAILED', 'CANCELLED'];
/**
 * Add browser measurements for processor time, resident memory and the number of child
 * processes.
 */
const resources = [
  'runnerCpuNs',
  'runnerRssBytes',
  'browserCpuNs',
  'browserRssBytes',
  'childrenCpuNs',
  'childrenRssBytes',
  'childCount',
];
/** Combine the basic and browser measurements so the same summary rules apply to both. */
const browserMetrics = [...metrics, ...resources];
/** Recognize browser-specific interruptions, such as a missing browser. */
const browserFailures = [...failures, 'RESOURCE_FAILED', 'BROWSER_MISSING'];
/**
 * Accept bounded browser version strings so a change of software can be detected between
 * batches.
 */
const version = /^(?:Chrome|Chromium|HeadlessChrome|Edg)\/\d{1,6}(?:\.\d{1,6}){3}$/;

/**
 * Use the basic test by default. Accept an explicit supported browser such as --browser chrome.
 */
export function parseBrowser(args) {
  if (args.length === 0) return null;
  if (
    args.length !== 2 ||
    args[0] !== '--browser' ||
    !['chrome', 'chromium', 'edge'].includes(args[1])
  ) {
    throw new Error('Usage: benchmark [--browser chrome|chromium|edge]');
  }
  return args[1];
}

// Keep only known measurements. Never copy subprocess diagnostics into the report.
/**
 * Check five readings and keep only known fields. A first result cannot arrive later than
 * completion of its whole suite.
 */
export function readBatch(raw, browser, previousVersion) {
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
  const outcomes = browser ? browserFailures : failures;
  const trials = data.trials.map((row) => {
    const trial = {};
    if (row?.error !== undefined) {
      if (!outcomes.includes(row.error)) throw new Error('Invalid benchmark outcome');
      trial.error = row.error;
    }
    for (const key of browser ? browserMetrics : metrics) {
      const value = row?.[key];
      if (trial.error && value === undefined && resources.includes(key)) continue;
      const minimum = trial.error || key.endsWith('CpuNs') ? 0 : 1;
      if (!Number.isSafeInteger(value) || value < minimum || (key === 'childCount' && value > 63)) {
        throw new Error('Invalid benchmark measurement');
      }
      trial[key] = value;
    }
    if (trial.firstResultNs > trial.suiteNs) throw new Error('Inconsistent suite timing');
    return trial;
  });
  const batch = { goVersion: data.goVersion, planSha256: data.planSha256, trials };
  if (browser && trials.some((row) => !row.error)) {
    if (typeof data.browserVersion !== 'string' || !version.test(data.browserVersion)) {
      throw new Error('Invalid browser version');
    }
    if (previousVersion && previousVersion !== data.browserVersion) {
      throw new Error('Browser version changed between batches');
    }
    batch.browserVersion = data.browserVersion;
  }
  return batch;
}

/** Sort successful readings and report the midpoint and the value at the 95th percentile. */
function percentiles(values) {
  values.sort((a, b) => a - b);
  /**
   * Pick the nearest rank by rounding up. In five ordered readings the middle value is the
   * third one.
   */
  const rank = (p) => values[Math.ceil((p * values.length) / 100) - 1] ?? null;
  return { count: values.length, p50: rank(50), p95: rank(95) };
}

// Startup and the Go suite are independent. A failure in one does not
// invalidate the other. Exclude incomplete suites from all suite metrics.
/**
 * Count failed attempts alongside valid timings. A startup measurement can succeed even when a
 * later page check fails.
 */
export function summarize(rows, browser) {
  const started = rows.filter((row) => !row.startupError);
  const completed = rows.filter((row) => !row.error);
  /**
   * Detect a mixture of successes and failures, such as four working startups and one failed
   * startup.
   */
  const mixed = (n) => n > 0 && n < rows.length;
  return {
    attempts: rows.length,
    startupFailures: rows.length - started.length,
    suiteFailures: rows.length - completed.length,
    flakyScenarios: Number(mixed(started.length)) + Number(mixed(completed.length)),
    startupNs: percentiles(started.map((row) => row.startupNs)),
    ...Object.fromEntries(
      (browser ? browserMetrics : metrics).map((key) => [
        key,
        percentiles(completed.map((row) => row[key])),
      ]),
    ),
  };
}

/**
 * Separate each group's first attempt from the remaining attempts. A failed first attempt still
 * counts as cold.
 */
export function aggregate(series, browser) {
  if (series.length !== batches || series.some((group) => group.length !== trialsPerBatch)) {
    throw new Error('Incomplete benchmark series');
  }
  const cold = series.map(([first]) => first);
  const warm = series.flatMap((group) => group.slice(1));
  return {
    cold: { ...summarize(cold, browser), trials: cold },
    warm: { ...summarize(warm, browser), trials: warm },
  };
}
