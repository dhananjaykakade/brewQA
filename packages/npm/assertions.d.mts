export interface StatusOptions {
  /** An explicit loopback HTTP origin with a port. */
  target: string;
  /** A literal path. Defaults to /. */
  path?: string;
  /** Defaults to 200. */
  expectedStatus?: number;
  signal?: AbortSignal;
}

export interface PlanOptions {
  /** Project directory. The runner confines the plan and evidence to this root. */
  root: string;
  /** A JSON file relative to root. */
  plan: string;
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
  signal?: AbortSignal;
}

export interface RetestOptions extends PlanOptions {
  /** ID of a saved run with the same plan. */
  run: string;
  /** One or more task IDs from the saved run. Dependencies are included automatically. */
  only: readonly string[];
}

export interface CheckResult {
  outcome: 'PASS' | 'FAIL' | 'BLOCKED' | 'ERROR';
  code?: string;
  expectedStatus: number;
  actualStatus?: number;
  durationMs: number;
}

export interface TaskResult extends CheckResult {
  id: string;
  required: boolean;
  kind?: 'api' | 'browser';
  browser?: PlanOptions['browser'];
  steps?: number;
  failedStep?: number;
  audit?: true;
  capture?: true;
  issues?: { code: string; count: number }[];
  visual?: {
    sha256: string;
    diffSha256?: string;
    changedPixels?: number;
    maxChangedPixels?: number;
  };
}

export interface Report {
  verdict: 'PASSED CHECKED SCOPE' | 'NOT READY' | 'INCOMPLETE' | 'REVIEW';
  planId: string;
  sha256: string;
  results: TaskResult[];
  /** Size of the full plan, even when this retest ran a subset. */
  totalTasks: number;
  runId?: string;
  retestOf?: string;
  selected?: string[];
}

export class BrewQAError extends Error {
  constructor(code: string, message: string, details?: { result?: CheckResult; report?: Report });
  readonly code: string;
  readonly result?: CheckResult;
  readonly report?: Report;
}

/** Send one direct GET. A mismatch rejects with a redacted result. */
export function expectStatus(
  options: StatusOptions,
): Promise<CheckResult & { outcome: 'PASS'; actualStatus: number }>;
type PassedReport = Report & { verdict: 'PASSED CHECKED SCOPE' };
/** Reject on failure, incomplete execution or a verdict requiring review. */
export function expectPlan(
  options: PlanOptions & { save: true },
): Promise<PassedReport & { runId: string }>;
export function expectPlan(options: PlanOptions): Promise<PassedReport>;
/** Rerun the selected checks and their dependencies under the original scope. */
export function expectRetest(
  options: RetestOptions & { save: true },
): Promise<PassedReport & { runId: string }>;
export function expectRetest(options: RetestOptions): Promise<PassedReport>;
