/**
 * Run a repeatable benchmark in a temporary directory. The output records the software and
 * computer used so readers can judge which results are comparable.
 *
 * @see https://nodejs.org/api/
 */

import { aggregate, batches, parseBrowser, readBatch, trialsPerBatch } from './results.mjs';
import { copyFileSync, mkdtempSync, rmSync } from 'node:fs';
import { cpus, release, tmpdir, totalmem } from 'node:os';
import { execFileSync, spawnSync } from 'node:child_process';
import { join } from 'node:path';

/** Add the executable file ending required on Windows. */
const suffix = process.platform === 'win32' ? '.exe' : '';
/** Limit how long commands can take and how much text they can return. */
const options = { encoding: 'utf8', windowsHide: true, maxBuffer: 64 * 1024, timeout: 10000 };

/**
 * Measure a fresh launch by asking the command for its version. A failed launch is counted
 * separately.
 */
function startup(cli) {
  const start = process.hrtime.bigint();
  const run = spawnSync(cli, ['--version'], { ...options, timeout: 5000, killSignal: 'SIGKILL' });
  const startupNs = Number(process.hrtime.bigint() - start);
  if (run.error?.code === 'ETIMEDOUT') return { startupNs, startupError: 'TIMEOUT' };
  if (run.error || run.status !== 0 || !/^brewqa \d+\.\d+\.\d+[-.\w]*$/.test(run.stdout.trim())) {
    return { startupNs, startupError: 'STARTUP_FAILED' };
  }
  return { startupNs };
}

/**
 * Build the tools, collect the groups of trials and pair their numbers with the environment
 * that produced them.
 */
function measure(dir, browser) {
  /** Read the code revision and flag local changes that could affect the benchmark. */
  const git = (...args) => execFileSync('git', args, options).trim();
  const revision = git('rev-parse', '--verify', 'HEAD');
  const modified = git('status', '--porcelain', '--', 'engine', 'benchmarks') !== '';
  const cpusInfo = cpus();
  const platform = {
    os: process.platform,
    release: release(),
    arch: process.arch,
    cpu: cpusInfo[0]?.model ?? 'unknown',
    logicalCpus: cpusInfo.length,
    memoryBytes: totalmem(),
    node: process.version,
  };
  execFileSync('go', ['build', '-trimpath', '-o', dir, './cmd/brewqa', './cmd/bench'], {
    ...options,
    cwd: 'engine',
    timeout: 180000,
    stdio: ['ignore', 'ignore', 'inherit'],
  });

  const measuredAt = new Date().toISOString();
  const series = [];
  const planSha256 = [];
  let goVersion;
  const workerArgs = browser ? ['--browser', browser] : [];
  if (browser) platform.browserVersion = null;
  for (let batch = 0; batch < batches; batch++) {
    // First invocation at a fresh path, followed by four launches at that path.
    const cli = join(dir, 'brewqa-' + batch + suffix);
    copyFileSync(join(dir, 'brewqa' + suffix), cli);
    const launches = Array.from({ length: trialsPerBatch }, () => startup(cli));
    const worker = spawnSync(join(dir, 'bench' + suffix), workerArgs, {
      ...options,
      // Keep fixtures under the parent's cleanup boundary even on a hard timeout.
      env: { ...process.env, TMPDIR: dir, TEMP: dir, TMP: dir },
      timeout: browser ? 110000 : 60000,
      killSignal: 'SIGKILL',
    });
    if (worker.error || worker.status !== 0) throw new Error('Benchmark worker did not finish');
    const data = readBatch(worker.stdout, browser, platform.browserVersion);
    if (data.browserVersion) platform.browserVersion = data.browserVersion;
    goVersion = data.goVersion;
    planSha256.push(data.planSha256);
    series.push(data.trials.map((trial, i) => ({ batch, ...launches[i], ...trial })));
  }
  return {
    measuredAt,
    revision,
    modified,
    platform: { ...platform, goVersion },
    ...(browser ? { browser } : {}),
    taskCount: browser ? 1 : 2,
    workerCap: 1,
    planSha256,
    ...aggregate(series, browser),
  };
}

/** Use an explicitly named browser or the default local HTTP checks. */
const browser = parseBrowser(process.argv.slice(2));
/** Keep the temporary programs in their own directory and clean it up when measurement ends. */
const dir = mkdtempSync(join(tmpdir(), 'brewqa-bench-'));
try {
  const report = measure(dir, browser);
  console.info(JSON.stringify(report, null, 2));
  if ([report.cold, report.warm].some((group) => group.startupFailures || group.suiteFailures)) {
    process.exitCode = 1;
  }
} finally {
  rmSync(dir, { recursive: true, force: true });
}
