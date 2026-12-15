import { z } from 'zod';

export const maxBytes = 64 * 1024;
const id = z.string().regex(/^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$/);
const digest = z.string().regex(/^[a-f0-9]{64}$/);
const runId = z.string().regex(/^[a-f0-9]{32}$/);
const count = z.int().min(1).max(16);
const step = z.int().min(1).max(12);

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

// Field order matches engine/internal/evidence. Re-encoding below rejects
// duplicate keys and alternate encodings, just like the CLI's summary reader.
const task = z
  .strictObject({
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
    outcome: z.enum(['PASS', 'FAIL', 'BLOCKED', 'ERROR']),
    code: z
      .string()
      .regex(/^[A-Z][A-Z0-9_]{0,63}$/)
      .optional(),
    expectedStatus: z.int().min(200).max(599).optional(),
    actualStatus: z.int().min(100).max(999).optional(),
    exitCode: z.int().nonnegative().optional(),
    durationMs: z.int().nonnegative(),
  })
  .refine((row) => {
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

type Task = z.infer<typeof task>;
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
const report = z
  .strictObject({
    runId,
    totalTasks: count,
    retestOf: runId.optional(),
    selected: z.array(id).min(1).max(16).optional(),
    planId: id,
    sha256: digest,
    verdict: z.enum(['NOT READY', 'INCOMPLETE', 'REVIEW', 'PASSED CHECKED SCOPE']),
    results: z.array(task).min(1).max(16),
  })
  .refine((data) => {
    const ids = new Set(data.results.map((row) => row.id));
    const browser = data.results[0]?.browser;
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

export type Summary = z.infer<typeof summary>;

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
