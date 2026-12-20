/**
 * This file tells a code editor how to use the local test package and what each answer
 * contains. For example, asking to save a passing run guarantees an ID you can use for a
 * retest.
 *
 * @see https://www.typescriptlang.org/docs/
 */

/**
 * Choose a local address and the expected answer for one page. With no other options, the home
 * page should return 200.
 */
export interface StatusOptions {
  /** An explicit loopback HTTP origin with a port. */
  target: string;
  /** A literal path. Defaults to /. */
  path?: string;
  /** Defaults to 200. */
  expectedStatus?: number;
  /** A way to stop a pending check, for example when the test runner cancels a test. */
  signal?: AbortSignal;
}

/**
 * Identify the reviewed checklist and its exact approval. Extra choices such as saving evidence
 * are opt-in.
 */
export interface PlanOptions {
  /** Project directory. The runner confines the plan and evidence to this root. */
  root: string;
  /** A JSON file relative to root. */
  plan: string;
  /** The same local address, including port, that you approved in the plan. */
  target: string;
  /** SHA-256 from an independently reviewed plan. */
  approve: string;
  /** Defaults to espresso. Choose americano for browser and API plans. */
  profile?: 'espresso' | 'americano';
  /** Explicitly allow a fresh system browser for a reviewed browser task. */
  browser?: 'chrome' | 'chromium' | 'edge';
  /** Store redacted results locally and return a runId. Defaults to false. */
  save?: boolean;
  /** Only for visual tasks. Requires browser and save. */
  allowScreenshots?: boolean;
  /** Rehearse a reviewed form event locally, for example to check a validation message. Requires a browser. */
  allowSubmit?: boolean;
  /** Stop a pending run using an AbortController. */
  signal?: AbortSignal;
}

/**
 * Repeat named checks from a saved run. Selecting an account page also repeats the checks it
 * depends on.
 */
export interface RetestOptions extends PlanOptions {
  /** ID of a saved run with the same plan. */
  run: string;
  /** One or more task IDs from the saved run. Dependencies are included automatically. */
  only: readonly string[];
}

/**
 * Read the expected status, the answer when available and the elapsed time. A blocked check may
 * have no actual status.
 */
export interface CheckResult {
  /** PASS means the check matched. BLOCKED means a prerequisite or permission was missing. */
  outcome: 'PASS' | 'FAIL' | 'BLOCKED' | 'ERROR';
  /** A short reason such as STATUS_MISMATCH, when available. */
  code?: string;
  /** The reply you asked for, such as 404 on a deliberately missing page. */
  expectedStatus: number;
  /** What the server sent. A request that timed out may have no status. */
  actualStatus?: number;
  /** Time spent on this check in milliseconds. One second is 1,000 milliseconds. */
  durationMs: number;
}

/**
 * Reasons a browser can flag a field. For example, three guests in a form
 * accepting only even group sizes trigger stepMismatch.
 * @see https://developer.mozilla.org/en-US/docs/Web/API/ValidityState
 */
export type FieldError =
  | 'valueMissing'
  | 'typeMismatch'
  | 'patternMismatch'
  | 'tooShort'
  | 'tooLong'
  | 'rangeUnderflow'
  | 'rangeOverflow'
  | 'stepMismatch'
  | 'badInput'
  | 'customError';

/**
 * A rule records the kind of example and the comparison, never the answer.
 * For example, an app's ariaInvalid satisfies an expected invalid result.
 */
export interface RuleResult {
  /** The owner chose this case. A boundary can be inclusive or exclusive. */
  case: 'valid' | 'invalid' | 'boundary';
  /** What the final step requires. The original plan holds any exact text. */
  expected: 'valid' | 'invalid' | FieldError | 'approvedText' | 'approvedValue';
  /** A missing control or blocked prerequisite leaves the comparison unchecked. */
  observed:
    | 'notChecked'
    | 'valid'
    | FieldError
    | 'ariaInvalid'
    | 'approvedText'
    | 'differentText'
    | 'approvedValue'
    | 'differentValue';
}

/**
 * Connect a result to a named task. For a browser check, failedStep can identify the first
 * interaction to investigate.
 */
export interface TaskResult extends CheckResult {
  /** The task name from the plan. Use this name in a retest selection. */
  id: string;
  /** A failure here makes the whole plan NOT READY when this flag is true. */
  required: boolean;
  /** Newer plans distinguish a data request from a browser visit. */
  kind?: 'api' | 'browser';
  /** The browser used for this visit, if applicable. */
  browser?: PlanOptions['browser'];
  /** How many actions or comparisons the plan specifies for this visit. */
  steps?: number;
  /** Count from one to find the interaction that failed. */
  failedStep?: number;
  /** The plan requested a page audit, such as checking for unlabeled controls. */
  audit?: true;
  /** For a 1.6 plan, compare the final field or displayed result against the approved rule. */
  rule?: RuleResult;
  /** For example, matched 2 with checkpoints [1, 3, 5] confirms the first two results. */
  workflow?: {
    /** Step numbers for the approved visible text checks, counted from one. */
    checkpoints: number[];
    /** How many matched in order before the visit ended. */
    matched: number;
  };
  /** The plan requested a screenshot. Look for visual to confirm it was saved. */
  capture?: true;
  /** How many times each kind of issue occurred, without copying the page's text. */
  issues?: { code: string; count: number }[];
  /** Fingerprints of local images and the change count when a reference was compared. */
  visual?: {
    /** Identifies the captured PNG. */
    sha256: string;
    /** Identifies the difference map when pixels changed. */
    diffSha256?: string;
    /** Number of pixels that differ from the reference image. */
    changedPixels?: number;
    /** Number of differences the reviewed plan permits. */
    maxChangedPixels?: number;
  };
}

/**
 * Read the overall decision and individual checks. For example, a retest can show two results
 * from a five-task plan.
 */
export interface Report {
  /** Decision for these checks only. A pass cannot establish full production readiness. */
  verdict: 'PASSED CHECKED SCOPE' | 'NOT READY' | 'INCOMPLETE' | 'REVIEW';
  /** The name given to the checklist by its author. */
  planId: string;
  /** Fingerprint of the reviewed plan, including its expectations. */
  sha256: string;
  /** One row per scheduled check, including tasks that could not run. */
  results: TaskResult[];
  /** Size of the full plan, even when this retest ran a subset. */
  totalTasks: number;
  /** The local receipt ID if this report was saved. */
  runId?: string;
  /** For a retest, the ID of the earlier saved report. */
  retestOf?: string;
  /** The requested retest names. Results can also include their prerequisites. */
  selected?: string[];
}

/**
 * Catch a failed check by code. A status error can include one result while a failed suite can
 * include a report.
 */
export class BrewQAError extends Error {
  /** Describe the failure and attach the available result or report for inspection. */
  constructor(code: string, message: string, details?: { result?: CheckResult; report?: Report });
  /** A short reason a test can match without parsing the human-readable message. */
  readonly code: string;
  /** Details from a single page check, if it returned a result. */
  readonly result?: CheckResult;
  /** Details from a plan or retest, if a report was produced. */
  readonly report?: Report;
}

/**
 * Ask a running local app for one page. A mismatch rejects with a redacted result.
 *
 * @example
 * import { expectStatus } from '@brewqa/test'
 * await expectStatus({ target: 'http://127.0.0.1:3000', path: '/help' })
 */
export function expectStatus(
  options: StatusOptions,
): Promise<CheckResult & { outcome: 'PASS'; actualStatus: number }>;
/**
 * Represent a plan that passed its checked scope. This alone says nothing about pages outside
 * that plan.
 */
type PassedReport = Report & { verdict: 'PASSED CHECKED SCOPE' };
/**
 * Check the reviewed plan and save a local report. A failure, incomplete run or review
 * verdict rejects the promise. Use the fingerprint you reviewed for this exact file.
 *
 * @example
 * import { expectPlan } from '@brewqa/test'
 * const scope = { root: '.', plan: 'checks.json', target: 'http://127.0.0.1:3000', approve: reviewedHash }
 * const saved = await expectPlan({ ...scope, save: true })
 */
export function expectPlan(
  options: PlanOptions & { save: true },
): Promise<PassedReport & { runId: string }>;
/**
 * Run a reviewed plan and return its results. An unsaved run does not guarantee an ID for a
 * later retest.
 */
export function expectPlan(options: PlanOptions): Promise<PassedReport>;
/**
 * Repeat a check and its prerequisites under the original approval. The new report gets
 * its own ID. This example continues the saved plan above and assumes a task named home.
 *
 * @example
 * import { expectRetest } from '@brewqa/test'
 * await expectRetest({ ...scope, run: saved.runId, only: ['home'], save: true })
 */
export function expectRetest(
  options: RetestOptions & { save: true },
): Promise<PassedReport & { runId: string }>;
/** Repeat the selected checks without requiring the new report to be saved. */
export function expectRetest(options: RetestOptions): Promise<PassedReport>;
