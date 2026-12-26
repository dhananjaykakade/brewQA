/**
 * The viewer checks a local file before showing any results. A checksum can catch a damaged
 * copy. It cannot tell you who created the report.
 *
 * @see https://github.com/colinhacks/zod
 * @see https://developer.mozilla.org/en-US/docs/Web/API/Web_Crypto_API
 */

import { z } from 'zod';

/**
 * Reject empty or oversized summaries before reading the contents. The upper limit is 64 KiB.
 */
export const maxBytes = 64 * 1024;
/** Allow short plan and task names that can be displayed as plain text, such as home-200. */
const id = z.string().regex(/^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$/);
/** Recognize a 64-character SHA-256 fingerprint for a report, plan or screenshot. */
const digest = z.string().regex(/^[a-f0-9]{64}$/);
/** Recognize the shorter identifier that links a saved run to its retest. */
const runId = z.string().regex(/^[a-f0-9]{32}$/);
/** Bound the size of a checklist to between one and sixteen tasks. */
const count = z.int().min(1).max(16);
/** Number browser steps from one, with at most twelve in a task. */
const step = z.int().min(1).max(12);

/**
 * Pair a known audit problem with its count. For example, three unnamed buttons can appear as
 * one finding.
 */
const issue = z.strictObject({
  code: z.enum([
    'DUPLICATE_ID',
    'MISSING_IMAGE_ALT',
    'BROKEN_IMAGE',
    'UNLABELED_FIELD',
    'UNNAMED_BUTTON',
    'HORIZONTAL_OVERFLOW',
  ]),
  count: z.int().min(1).max(5000),
});
/**
 * Keep image evidence consistent. If pixels changed, the report must also identify the
 * difference map.
 */
const visual = z
  .strictObject({
    sha256: digest,
    diffSha256: digest.optional(),
    changedPixels: z.int().min(0).max(1152000).optional(),
    maxChangedPixels: z.int().min(0).max(115200).optional(),
  })
  .refine(
    (row) =>
      (row.changedPixels === undefined) === (row.maxChangedPixels === undefined) &&
      !!row.diffSha256 === !!row.changedPixels,
  );

/**
 * Only known error categories can leave a tested page. A control may be above
 * its maximum without sharing either the entered number or the limit.
 * @see https://developer.mozilla.org/en-US/docs/Web/API/ValidityState
 */
const fieldErrors = [
  'valueMissing',
  'typeMismatch',
  'patternMismatch',
  'tooShort',
  'tooLong',
  'rangeUnderflow',
  'rangeOverflow',
  'stepMismatch',
  'badInput',
  'customError',
] as const;

/** A rule contains no selector, proposed answer, page message or other free text. */
const rule = z.strictObject({
  case: z.enum(['valid', 'invalid', 'boundary']),
  expected: z.enum(['valid', 'invalid', ...fieldErrors, 'approvedText', 'approvedValue']),
  observed: z.enum([
    'notChecked',
    'valid',
    ...fieldErrors,
    'ariaInvalid',
    'approvedText',
    'approvedValue',
    'differentText',
    'differentValue',
  ]),
});

// Field order matches engine/internal/evidence. Re-encoding below rejects
// duplicate keys and alternate encodings, just like the CLI's summary reader.
/**
 * Check the fields in a single result together. A build has a process exit code while a page
 * request has an HTTP status.
 */
const taskFields = z.strictObject({
  id,
  required: z.boolean(),
  kind: z.enum(['build', 'start', 'api', 'login', 'logout', 'browser']).optional(),
  browser: z.enum(['chrome', 'chromium', 'edge']).optional(),
  steps: step.optional(),
  failedStep: step.optional(),
  audit: z.literal(true).optional(),
  capture: z.literal(true).optional(),
  issues: z.array(issue).min(1).max(6).optional(),
  visual: visual.optional(),
  rule: rule.optional(),
  // A list such as [1, 3, 5] identifies checks without exposing the text or selectors.
  workflow: z
    .strictObject({
      checkpoints: z.array(step).min(1).max(12),
      matched: z.int().min(0).max(12),
    })
    .optional(),
  outcome: z.enum(['PASS', 'FAIL', 'BLOCKED', 'ERROR']),
  code: z
    .string()
    .regex(/^[A-Z][A-Z0-9_]{0,63}$/)
    .optional(),
  expectedStatus: z.int().min(200).max(599).optional(),
  actualStatus: z.int().min(100).max(999).optional(),
  exitCode: z.int().nonnegative().optional(),
  durationMs: z.int().nonnegative(),
});

/**
 * A correct rejection can be a pass. For instance, an app marking a one-letter
 * name invalid satisfies a general error check. A missing control proves nothing.
 */
function consistentRule(row: z.infer<typeof taskFields>) {
  if (!row.rule) return true;
  if (row.kind !== 'browser' || !row.audit || row.capture || !row.steps) return false;
  const { case: kind, expected, observed } = row.rule;
  const text = expected === 'approvedText';
  const value = expected === 'approvedValue';
  if (
    !text &&
    !value &&
    ((kind === 'valid' && expected !== 'valid') || (kind === 'invalid' && expected === 'valid'))
  )
    return false;
  if (observed === 'notChecked')
    return (
      row.outcome !== 'PASS' &&
      !(
        row.failedStep === row.steps &&
        ['TEXT_MISMATCH', 'INPUT_MISMATCH', 'VALIDITY_MISMATCH'].includes(row.code ?? '')
      )
    );
  if (
    row.actualStatus !== 200 ||
    text !== (observed === 'approvedText' || observed === 'differentText') ||
    value !== (observed === 'approvedValue' || observed === 'differentValue')
  )
    return false;
  const matches = observed === expected || (expected === 'invalid' && observed !== 'valid');
  // A late page error can fail the visit even when the comparison matched.
  if (matches)
    return (
      !row.failedStep &&
      (row.outcome !== 'FAIL' ||
        ['DOM_ISSUES', 'PAGE_EXCEPTION', 'CONSOLE_ERROR', 'ASSET_UNAVAILABLE'].includes(
          row.code ?? '',
        ))
    );
  const code = text ? 'TEXT_MISMATCH' : value ? 'INPUT_MISMATCH' : 'VALIDITY_MISMATCH';
  return row.failedStep === row.steps && row.outcome === 'FAIL' && row.code === code;
}

/**
 * Match the saved progress to the failed step. For example, an error at step 3
 * cannot count the text at step 3 or any later result as a success.
 */
function consistentWorkflow(row: z.infer<typeof taskFields>) {
  const screenFailure = row.code === 'SCREEN_ERROR' || row.code === 'SCREEN_UNSETTLED';
  const changed = row.code === 'REPLAY_TARGET_CHANGED';
  if (!row.workflow) return !screenFailure && !changed;
  if (row.kind !== 'browser' || !row.audit || row.capture || row.rule || !row.steps) return false;
  const { checkpoints, matched } = row.workflow;
  if (
    checkpoints[0] !== 1 ||
    checkpoints.at(-1) !== row.steps ||
    checkpoints.some((n, i) => n <= (checkpoints[i - 1] ?? 0)) ||
    (matched > 0 && !row.actualStatus) ||
    matched > checkpoints.length
  )
    return false;
  // A changed button stops replay after the opening check, before the closing check.
  if (changed)
    return (
      row.required &&
      row.outcome === 'BLOCKED' &&
      row.actualStatus === 200 &&
      checkpoints.length === 2 &&
      matched === 1 &&
      !!row.failedStep &&
      row.failedStep > 1 &&
      row.failedStep < row.steps &&
      !row.issues
    );
  if (row.outcome === 'PASS' || row.code === 'DOM_ISSUES')
    return row.actualStatus === 200 && matched === checkpoints.length && !row.failedStep;
  const failed = row.failedStep;
  if (screenFailure || row.code === 'TEXT_MISMATCH') {
    if (
      row.outcome !== 'FAIL' ||
      row.actualStatus !== 200 ||
      !failed ||
      (row.code !== 'SCREEN_ERROR' && !checkpoints.includes(failed))
    )
      return false;
  }
  return !failed || matched === checkpoints.filter((n) => n < failed).length;
}

/** Check the relationship between result fields before displaying a verdict. */
const task = taskFields.refine(consistentRule).refine((row) => {
  if (!consistentWorkflow(row)) return false;
  if ((row.audit || row.capture || row.visual || row.issues) && row.kind !== 'browser')
    return false;
  if (
    row.issues &&
    (!row.audit ||
      row.outcome === 'PASS' ||
      new Set(row.issues.map((i) => i.code)).size !== row.issues.length)
  )
    return false;
  if (row.visual && (!row.capture || !['PASS', 'FAIL'].includes(row.outcome))) return false;
  if (row.capture && row.outcome === 'PASS' && !row.visual) return false;
  const mismatch = (row.visual?.changedPixels ?? 0) > (row.visual?.maxChangedPixels ?? 0);
  if (mismatch && row.outcome !== 'FAIL') return false;
  if (row.code === 'DOM_ISSUES' && (!row.issues || row.outcome !== 'FAIL')) return false;
  if (row.code === 'VISUAL_MISMATCH' && !mismatch) return false;
  if (row.kind === 'build') {
    if (
      !row.required ||
      row.browser ||
      row.steps ||
      row.failedStep ||
      row.expectedStatus ||
      row.actualStatus
    )
      return false;
    if (row.outcome === 'PASS') return row.exitCode === 0 && !row.code;
    if (row.outcome === 'FAIL') return !!row.exitCode && row.code === 'BUILD_FAILED';
    return !!row.code;
  }
  if (!row.expectedStatus || row.exitCode !== undefined) return false;
  if (row.kind && (row.kind === 'browser') !== !!row.browser) return false;
  if (row.kind === 'start' && (!row.required || row.expectedStatus !== 200)) return false;
  if (
    (row.kind === 'login' || row.kind === 'logout') &&
    (!row.required || row.expectedStatus >= 300)
  )
    return false;
  if (row.kind === 'api' && row.expectedStatus >= 300 && row.expectedStatus < 400) return false;
  if (
    row.browser
      ? (!row.steps && !row.audit && !row.capture) || row.expectedStatus !== 200
      : row.steps
  )
    return false;
  if (row.failedStep && (!row.steps || row.failedStep > row.steps)) return false;
  if (row.outcome === 'PASS')
    return row.expectedStatus === row.actualStatus && !row.code && !row.failedStep;
  if (
    row.code === 'STATUS_MISMATCH' &&
    (!row.actualStatus || row.actualStatus === row.expectedStatus)
  )
    return false;
  return !!row.code;
});

/** Give the viewer the shape of a task after those checks succeed. */
type Task = z.infer<typeof task>;
/**
 * Recompute the decision from individual results so a failed required task cannot be shown as
 * an overall pass.
 */
function outcome(rows: Task[]) {
  if (rows.some((row) => row.required && row.outcome === 'FAIL')) return 'NOT READY';
  if (
    rows.some(
      (row) =>
        (row.required && row.outcome !== 'PASS') ||
        row.code === 'CANCELLED' ||
        row.code === 'RUN_TIMEOUT',
    )
  )
    return 'INCOMPLETE';
  if (!rows.some((row) => row.required) || rows.some((row) => row.outcome !== 'PASS'))
    return 'REVIEW';
  return 'PASSED CHECKED SCOPE';
}
/**
 * Check that task names, counts, browser choices and retest details agree. A repeated task name
 * is a problem.
 */
const report = z
  .strictObject({
    runId,
    retestOf: runId.optional(),
    selected: z.array(id).min(1).max(16).optional(),
    totalTasks: count,
    planId: id,
    sha256: digest,
    verdict: z.enum(['NOT READY', 'INCOMPLETE', 'REVIEW', 'PASSED CHECKED SCOPE']),
    results: z.array(task).min(1).max(16),
  })
  .refine((data) => {
    const ids = new Set(data.results.map((row) => row.id));
    const browser = data.results[0]?.browser;
    if (
      data.results.some((row) => row.rule) &&
      (data.totalTasks > 4 || data.results.some((row) => !row.rule))
    )
      return false;
    if (data.totalTasks !== 1 && data.results.some((row) => row.code === 'REPLAY_TARGET_CHANGED'))
      return false;
    if (
      data.results.some((row) => row.workflow) &&
      (data.totalTasks > 4 || data.results.some((row) => !row.workflow))
    )
      return false;
    if (
      ids.size !== data.results.length ||
      ids.size > data.totalTasks ||
      data.verdict !== outcome(data.results)
    )
      return false;
    if (data.results[0]?.kind) {
      const browsers = data.results.filter((row) => row.browser);
      if (
        data.results.some((row) => !row.kind) ||
        browsers.length > 4 ||
        browsers.some((row) => row.browser !== browsers[0]?.browser)
      )
        return false;
    } else if (
      (browser && data.totalTasks > 4) ||
      data.results.some((row) => row.kind || row.browser !== browser)
    )
      return false;
    if (!data.retestOf) return !data.selected && ids.size === data.totalTasks;
    return (
      data.runId !== data.retestOf &&
      !!data.selected &&
      new Set(data.selected).size === data.selected.length &&
      data.selected.every((key) => ids.has(key))
    );
  });

/** Check the file version, timing and report together. A run cannot finish before it starts. */
const summary = z
  .strictObject({
    schemaVersion: z.literal(1),
    engineVersion: z.string().regex(/^[0-9][a-zA-Z0-9.+-]{0,63}$/),
    startedAt: z.iso.datetime(),
    finishedAt: z.iso.datetime(),
    report,
    checksum: digest,
  })
  .refine((data) => Date.parse(data.finishedAt) >= Date.parse(data.startedAt));

/** Describe the complete verified file used by the display components. */
export type Summary = z.infer<typeof summary>;

/**
 * Read and validate the original bytes locally. Reformatting the JSON can change the encoding,
 * so use the file saved by BrewQA.
 */
export async function readSummary(file: Blob): Promise<Summary> {
  if (!file.size || file.size > maxBytes) throw new Error('size');
  const text = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true }).decode(
    await file.arrayBuffer(),
  );
  const value: unknown = JSON.parse(text);
  const decoded = summary.parse(value);
  if (JSON.stringify(decoded) !== text) throw new Error('encoding');
  const { checksum, ...body } = decoded;
  const hash = await crypto.subtle.digest(
    'SHA-256',
    new TextEncoder().encode(JSON.stringify(body)),
  );
  const actual = Array.from(new Uint8Array(hash), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('');
  if (actual !== checksum) throw new Error('checksum');
  return decoded;
}

// Only user-selected PNG bytes matching both the report and capture geometry
// can become a local object URL. Never dereference a path from a report.
/**
 * Check the selected image's size, PNG header, 1280 by 900 dimensions and fingerprint before
 * passing it to the viewer.
 */
export async function readScreenshot(file: Blob, expected: string): Promise<Blob> {
  if (file.size < 33 || file.size > 5 * 1024 * 1024 || !digest.safeParse(expected).success)
    throw new Error('size');
  const data = await file.arrayBuffer();
  const header = new DataView(data);
  if (
    header.getUint32(0) !== 0x89504e47 ||
    header.getUint32(4) !== 0x0d0a1a0a ||
    header.getUint32(8) !== 13 ||
    header.getUint32(12) !== 0x49484452 ||
    header.getUint32(16) !== 1280 ||
    header.getUint32(20) !== 900
  )
    throw new Error('format');
  const hash = await crypto.subtle.digest('SHA-256', data);
  const actual = Array.from(new Uint8Array(hash), (b) => b.toString(16).padStart(2, '0')).join('');
  if (actual !== expected) throw new Error('checksum');
  return new Blob([data], { type: 'image/png' });
}
