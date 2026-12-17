import { execFile } from 'node:child_process';
import { verifiedBinary } from './binary.mjs';

const runId = /^[0-9a-f]{32}$/;
const identifier = /^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$/;

export class BrewQAError extends Error {
  constructor(code, message, details) {
    super(code + ': ' + message);
    this.name = 'BrewQAError';
    this.code = code;
    Object.assign(this, details);
  }
}

function requireOption(valid, key) {
  if (!valid) throw new TypeError('BrewQA: invalid ' + key + '.');
}

function options(input, keys) {
  requireOption(input && typeof input === 'object' && !Array.isArray(input), 'options');
  // Never let a permission inherited from a prototype turn into a CLI flag.
  const out = Object.assign(Object.create(null), input);
  requireOption(
    Object.keys(out).every((key) => keys.includes(key)),
    'option name',
  );
  return out;
}

function string(value, key) {
  requireOption(
    typeof value === 'string' && value.length > 0 && value.length <= 4096 && !value.includes('\0'),
    key,
  );
  return value;
}

function invalidOutput() {
  throw new BrewQAError('INVALID_OUTPUT', 'Expected a complete result from the installed runner.');
}

async function execute(command, args, signal) {
  if (signal !== undefined) {
    requireOption(signal instanceof AbortSignal, 'signal');
    if (signal.aborted) throw new BrewQAError('CANCELLED', 'Check cancelled.');
  }
  let executable;
  try {
    executable = verifiedBinary();
  } catch (error) {
    throw new BrewQAError('INSTALLATION_ERROR', error.message);
  }
  // execFile errors may contain the entire command line. Only expose runner codes.
  const { status, stdout } = await new Promise((resolve, reject) => {
    execFile(
      executable,
      [command, '--json', ...args],
      {
        signal,
        windowsHide: true,
        shell: false,
        encoding: 'utf8',
        timeout: command === 'espresso' ? 10000 : 225000,
        maxBuffer: 256 * 1024,
      },
      (error, stdout) => {
        if (error?.name === 'AbortError')
          return reject(new BrewQAError('CANCELLED', 'Check cancelled.'));
        const status = error ? error.code : 0;
        if (![0, 1, 2, 3].includes(status))
          return reject(
            new BrewQAError('RUNNER_ERROR', 'The local runner could not complete the check.'),
          );
        resolve({ status, stdout });
      },
    );
  });
  let output;
  try {
    output = JSON.parse(stdout);
  } catch {
    invalidOutput();
  }
  if (output?.command !== command) invalidOutput();
  if (output.error !== undefined) {
    if (status !== 2 || !validCode(output.error)) invalidOutput();
    throw new BrewQAError(
      output.error,
      'The runner rejected the check. Review the plan and its permissions.',
    );
  }
  return { status, output };
}

function validCode(code) {
  return typeof code === 'string' && /^[A-Z][A-Z0-9_]{0,63}$/.test(code);
}

function validResult(row) {
  return (
    ['PASS', 'FAIL', 'ERROR', 'BLOCKED'].includes(row?.outcome) &&
    Number.isSafeInteger(row.durationMs) &&
    row.durationMs >= 0 &&
    Number.isInteger(row.expectedStatus) &&
    (row.actualStatus === undefined || Number.isInteger(row.actualStatus)) &&
    (row.outcome === 'PASS'
      ? row.code === undefined && row.expectedStatus === row.actualStatus
      : validCode(row.code))
  );
}

function describe(row) {
  if (row.code === 'STATUS_MISMATCH')
    return 'Expected HTTP ' + row.expectedStatus + ', received ' + row.actualStatus + '.';
  if (row.failedStep) return 'Step ' + row.failedStep + ' failed.';
  return 'Check ' + row.outcome.toLowerCase() + '.';
}

export async function expectStatus(input) {
  const {
    target,
    path = '/',
    expectedStatus = 200,
    signal,
  } = options(input, ['target', 'path', 'expectedStatus', 'signal']);
  requireOption(
    Number.isInteger(expectedStatus) && expectedStatus >= 200 && expectedStatus <= 599,
    'expectedStatus',
  );
  const { status, output } = await execute(
    'espresso',
    [
      '--target=' + string(target, 'target'),
      '--path=' + string(path, 'path'),
      '--expect=' + expectedStatus,
    ],
    signal,
  );
  const row = output.result;
  if (
    !validResult(row) ||
    row.expectedStatus !== expectedStatus ||
    status !== (row.outcome === 'PASS' ? 0 : row.outcome === 'FAIL' ? 1 : 2)
  )
    invalidOutput();
  if (status !== 0) throw new BrewQAError(row.code, describe(row), { result: row });
  return row;
}

async function checkPlan(command, input) {
  const keys = [
    'root',
    'plan',
    'target',
    'approve',
    'profile',
    'browser',
    'save',
    'allowScreenshots',
    'signal',
  ];
  if (command === 'retest') keys.push('run', 'only');
  const {
    root,
    plan,
    target,
    approve,
    profile = 'espresso',
    browser,
    save = false,
    allowScreenshots = false,
    signal,
    run,
    only,
  } = options(input, keys);
  requireOption(typeof approve === 'string' && /^[0-9a-f]{64}$/.test(approve), 'approve');
  requireOption(['espresso', 'americano'].includes(profile), 'profile');
  requireOption(typeof save === 'boolean', 'save');
  requireOption(
    typeof allowScreenshots === 'boolean' && (!allowScreenshots || (save && browser !== undefined)),
    'allowScreenshots',
  );
  const args = [
    '--root=' + string(root, 'root'),
    '--plan=' + string(plan, 'plan'),
    '--target=' + string(target, 'target'),
    '--approve=' + approve,
    '--profile=' + profile,
  ];
  if (browser !== undefined) {
    requireOption(
      profile === 'americano' && ['chrome', 'chromium', 'edge'].includes(browser),
      'browser',
    );
    args.push('--browser=' + browser);
  }
  if (save) args.push('--save');
  if (allowScreenshots) args.push('--allow-screenshots');
  if (command === 'retest') {
    requireOption(typeof run === 'string' && runId.test(run), 'run');
    requireOption(Array.isArray(only) && only.length > 0 && only.length <= 16, 'only');
    args.push('--run=' + run);
    for (const id of only) {
      requireOption(typeof id === 'string' && identifier.test(id), 'only');
      args.push('--only=' + id);
    }
  }
  const { status, output } = await execute(command, args, signal);
  const report = output.report;
  const verdict = ['PASSED CHECKED SCOPE', 'NOT READY', 'INCOMPLETE', 'REVIEW'][status];
  if (
    report?.verdict !== verdict ||
    report.sha256 !== approve ||
    typeof report.planId !== 'string' ||
    !identifier.test(report.planId) ||
    (save
      ? typeof report.runId !== 'string' || !runId.test(report.runId)
      : report.runId !== undefined) ||
    report.retestOf !== run ||
    !Number.isInteger(report.totalTasks) ||
    report.totalTasks > 16 ||
    !Array.isArray(report.results) ||
    !report.results.length ||
    report.results.length > report.totalTasks ||
    (!run && report.results.length !== report.totalTasks) ||
    !report.results.every(
      (row) =>
        validResult(row) &&
        typeof row.id === 'string' &&
        identifier.test(row.id) &&
        typeof row.required === 'boolean',
    )
  )
    invalidOutput();
  if (status === 0) {
    if (report.results.some((row) => row.outcome !== 'PASS')) invalidOutput();
    return report;
  }
  const row =
    report.results.find((row) => row.required && row.outcome === 'FAIL') ??
    report.results.find((row) => row.outcome !== 'PASS');
  const reason = row ? row.id + '. ' + describe(row) : 'The plan had no required checks.';
  throw new BrewQAError(row?.code ?? 'REVIEW', verdict + '. ' + reason, { report });
}

export function expectPlan(input) {
  return checkPlan('test', input);
}

export function expectRetest(input) {
  return checkPlan('retest', input);
}
