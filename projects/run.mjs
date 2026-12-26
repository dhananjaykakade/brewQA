/**
 * Run a small rehearsal against a local project. First inspect the proposed actions and their
 * fingerprint. Only a matching approval can start the browser. For example, the invoice check
 * compares the line count before and after adding an item.
 *
 * @see https://nodejs.org/api/http.html
 * @see https://nodejs.org/api/child_process.html
 */

import { check, planFor, prepare } from './snapshots.mjs';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { isDeepStrictEqual, parseArgs, promisify } from 'node:util';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:http';
import { execFile } from 'node:child_process';
import { join } from 'node:path';
import { once } from 'node:events';
import { tmpdir } from 'node:os';

/**
 * Wait for a tool to finish without building a shell command. A folder with spaces remains one
 * argument.
 */
const command = promisify(execFile);
/**
 * Keep a stalled tool or an oversized response from tying up the machine. A normal CLI call
 * gets 45 seconds and at most one megabyte of output.
 */
const limits = { encoding: 'utf8', windowsHide: true, timeout: 45000, maxBuffer: 1 << 20 };

/**
 * Open a temporary server on this computer for just the reviewed pages and optional script. A
 * request for a different file is denied. Always close the server, even after a failed check.
 */
export async function previewServer(suite, run) {
  const pages = new Map([
    [suite.route, suite.page],
    ...(suite.choices ? [] : [[suite.negative.path, suite.negative.page ?? suite.page]]),
  ]);
  const server = createServer({ requestTimeout: 5000, headersTimeout: 5000 }, (req, res) => {
    const script = req.url === '/bundle.js' && suite.js;
    if (
      req.method !== 'GET' ||
      req.headers.host !== '127.0.0.1:' + server.address().port ||
      req.headers.origin ||
      req.headers.cookie ||
      req.headers.authorization ||
      req.headers['user-agent'] !== 'BrewQA/0.1 (local check)' ||
      (!script && !pages.has(req.url))
    ) {
      res.writeHead(403).end();
      return;
    }
    res.writeHead(200, {
      'Content-Type': script ? 'text/javascript' : 'text/html; charset=utf-8',
      'Cache-Control': 'no-store',
      'X-Content-Type-Options': 'nosniff',
    });
    res.end(
      script || '<!doctype html><html lang="en"><body>' + pages.get(req.url) + '</body></html>',
    );
  });
  server.maxConnections = 4;
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  try {
    // Keep the address identical. Only the approved control label changes.
    return await run('http://127.0.0.1:' + server.address().port, () =>
      pages.set(suite.route, suite.negative.page),
    );
  } finally {
    const closed = once(server, 'close');
    server.close();
    server.closeAllConnections();
    await closed;
  }
}

/**
 * Check every screen, including controls that disappear before the end. For example, a logo
 * upload needs a question, never a proposed file, even if its section is later closed.
 */
function verifyScreens(expected, inventory, examples) {
  const { changes, fields } = inventory;
  check(
    changes?.length === expected.steps.length + 1 &&
      changes.every(
        (change, index) =>
          change.step === index &&
          change.action === expected.steps[index - 1]?.action &&
          !change.partial &&
          change.omitted === 0,
      ),
    'INCOMPLETE_HISTORY',
  );
  for (const [step, visible, hidden] of expected.checkpoints) {
    check(changes[step]?.visible === visible && changes[step].hidden === hidden, 'SCREEN_CHANGED');
  }
  if (expected.invalid !== undefined)
    check(fields.filter((f) => f.invalid).length === expected.invalid, 'VALIDATION_CHANGED');
  const observed = [
    ...fields,
    ...changes.flatMap((c) => [...(c.added ?? []), ...(c.changed ?? [])]),
  ];
  check(
    observed.every(
      (f) =>
        f.suggestion?.reason &&
        (!f.sensitive ||
          (!f.suggestion.value && (f.disabled || f.readOnly || f.suggestion.question))),
    ),
    'UNSAFE_GUIDANCE',
  );
  if (expected.sensitiveKind)
    check(
      observed.some(
        (f) => f.kind === expected.sensitiveKind && f.sensitive && f.suggestion.question,
      ),
      'MISSING_QUESTION',
    );
  check(
    examples.every((value) => fields.some((f) => f.suggestion.value === value)),
    'MISSING_EXAMPLE',
  );
  return changes.length;
}

/**
 * Compare the observed results to both sides of the test. If adding an invoice line gives 32
 * fields, the correct check should pass and a deliberately wrong line count must fail at the
 * expected step.
 */
export function verifyResults(suite, { report, forms }) {
  check(report.results.length === suite.cases.length + 1, 'MISSING_CASE');
  const counts = {};
  let screens = 0;
  for (const [index, expected] of suite.cases.entries()) {
    const row = report.results[index];
    check(
      row.id === expected.id && row.actualStatus === 200 && row.outcome === 'PASS',
      'BASELINE_FAILED_' + (row.code ?? 'STATUS'),
    );
    const inventory = forms?.[row.id];
    check(
      inventory &&
        inventory.omitted === 0 &&
        inventory.fields.length === expected.fields &&
        (expected.hidden === undefined || inventory.hidden === expected.hidden) &&
        inventory.fields.filter((f) => f.required).length === expected.required,
      'FIELD_COUNT_CHANGED',
    );
    if (expected.fields > 1)
      check(
        inventory.fields.every((f) => f.form === 1 && f.labeled),
        'FORM_STRUCTURE_CHANGED',
      );
    counts[row.id] = inventory.fields.length;
    check(isDeepStrictEqual(row.rule, expected.rule), 'RULE_RESULT_CHANGED');
    check(isDeepStrictEqual(row.workflow, expected.workflow), 'WORKFLOW_RESULT_CHANGED');
    if (suite.guided) screens += verifyScreens(expected, inventory, suite.examples);
  }
  const control = report.results.at(-1);
  check(
    control.id === 'control' &&
      control.actualStatus === 200 &&
      control.outcome === 'FAIL' &&
      control.code === suite.negative.code &&
      report.verdict === 'NOT READY',
    'WRONG_CONTROL_' + (control.code ?? control.outcome),
  );
  if (suite.negative.steps)
    check(
      control.failedStep === (suite.negative.failedStep ?? suite.negative.steps.length),
      'WRONG_FAILURE_STEP',
    );
  check(isDeepStrictEqual(control.rule, suite.negative.rule), 'WRONG_CONTROL_RULE');
  check(isDeepStrictEqual(control.workflow, suite.negative.workflow), 'WRONG_CONTROL_WORKFLOW');
  if (control.code === 'DOM_ISSUES') {
    check(
      control.issues?.length === 1 &&
        control.issues[0].code === 'UNLABELED_FIELD' &&
        control.issues[0].count === 1,
      'WRONG_AUDIT_FAILURE',
    );
  }
  const rules = control.rule ? report.results.map((row) => row.rule) : undefined;
  return {
    counts,
    control: control.code,
    ...(suite.guided ? { screens } : {}),
    ...(rules ? { rules } : {}),
    ...(control.workflow
      ? { workflows: report.results.map((row) => row.workflow), failedStep: control.failedStep }
      : {}),
  };
}

/**
 * Match the redacted review to exactly the operator-approved order. For example,
 * the student email must come before the name, with neither sample value in the list.
 */
export function checkOrder(suite, review, replay, browser) {
  const expected = suite.order.map((choice) => {
    const { label, action } = suite.choices[choice - 1];
    return { choice, label, action };
  });
  check(
    typeof replay?.sha256 === 'string' &&
      /^[a-f0-9]{64}$/.test(replay.sha256) &&
      replay.sha256 !== review.sha256 &&
      isDeepStrictEqual(replay, {
        id: replay.sha256.slice(0, 32),
        browser,
        target: review.plan.target,
        path: suite.route,
        planSHA256: review.sha256,
        actions: expected,
        sha256: replay.sha256,
      }),
    'RECORDING_CHANGED',
  );
}

/**
 * Make a recording, verify the separate review and try the same replay twice.
 * The second visit changes a control in place. A generic browser error cannot pass.
 */
async function runRecording(invoke, suite, args, browser, review, changeControl) {
  const grant = [...args, '--target', review.plan.target, '--browser', browser];
  const { recordingId } = await invoke(
    ['record', ...grant, '--approve', review.sha256, '--save'],
    0,
    [...suite.order, 0, ''].join('\n'),
  );
  const ref = ['--recording', recordingId];
  const { replay } = await invoke(['plan', ...args, ...ref]);
  check(replay?.id === recordingId, 'WRONG_RECORDING');
  checkOrder(suite, review, replay, browser);
  const play = ['replay', ...grant, ...ref, '--approve', replay.sha256];
  const { report } = await invoke(play);
  const [pass] = report.results;
  check(
    report.verdict === 'PASSED CHECKED SCOPE' &&
      report.sha256 === replay.sha256 &&
      pass.outcome === 'PASS' &&
      pass.actualStatus === 200 &&
      isDeepStrictEqual(pass.workflow, suite.cases[0].workflow),
    'REPLAY_FAILED',
  );
  changeControl();
  const { report: stopped } = await invoke(play, 2);
  const [row] = stopped.results;
  check(
    stopped.verdict === 'INCOMPLETE' &&
      stopped.sha256 === replay.sha256 &&
      row.actualStatus === 200 &&
      row.outcome === 'BLOCKED' &&
      row.code === suite.negative.code &&
      row.failedStep === suite.negative.failedStep &&
      isDeepStrictEqual(row.workflow, suite.negative.workflow),
    'CHANGED_CONTROL_NOT_BLOCKED',
  );
  return {
    choices: suite.order,
    confirmed: pass.workflow.matched,
    control: row.code,
    failedStep: row.failedStep,
  };
}

/**
 * Build BrewQA in a temporary folder and verify that the selected app matches the expected
 * project. For example, the exam check needs a discoverable error page before a browser can
 * open it.
 */
async function runProfile({ dir, suite }, browser, allowSubmit) {
  const work = mkdtempSync(join(tmpdir(), 'brewqa-project-'));
  try {
    const cli = join(work, process.platform === 'win32' ? 'brewqa.exe' : 'brewqa');
    await command('go', ['build', '-trimpath', '-o', cli, './cmd/brewqa'], {
      ...limits,
      cwd: fileURLToPath(new URL('../engine/', import.meta.url)),
      timeout: 180000,
    });
    /**
     * Run the local checker and read its structured answer. A deliberately wrong
     * assertion returns 1. A changed control must block with exit 2 and a known reason.
     */
    const invoke = async (args, expected = 0, input) => {
      let result;
      try {
        const pending = command(cli, [...args, '--json'], limits);
        if (input !== undefined) {
          // Feed only the fixed approved choice numbers. A failed pipe stops the profile.
          const sent = new Promise((resolve, reject) => {
            pending.child.stdin.on('error', reject);
            pending.child.stdin.end(input, resolve);
          });
          [result] = await Promise.all([pending, sent]);
        } else result = await pending;
      } catch (error) {
        result = error;
      }
      check(!result.signal && !result.stderr && result.stdout, 'CLI_UNAVAILABLE');
      const payload = JSON.parse(result.stdout);
      if ((result.code ?? 0) !== expected) {
        const reason =
          payload.error ?? payload.report?.results.map((row) => row.code ?? row.outcome).join('_');
        throw new Error('CLI_' + args[0].toUpperCase() + '_' + (reason ?? 'UNEXPECTED_EXIT'));
      }
      return payload;
    };
    const { project } = await invoke(['discover', '--root', dir]);
    check(
      project.framework === suite.framework &&
        project.candidateRoutes.some(
          (r) => !r.dynamic && r.kind === 'page' && r.path === suite.route,
        ),
      'PROJECT_MISMATCH',
    );
    return await previewServer(suite, async (target, changeControl) => {
      const args = ['--root', work, '--plan', 'checks.json'];
      const plan = planFor(suite, target);
      writeFileSync(join(work, 'checks.json'), JSON.stringify(plan), { flag: 'wx', mode: 0o600 });
      const { review } = await invoke(['plan', ...args]);
      check(isDeepStrictEqual(review.plan, JSON.parse(JSON.stringify(plan))), 'PLAN_CHANGED');
      if (suite.choices) return runRecording(invoke, suite, args, browser, review, changeControl);
      // The operator has approved these fixed cases and the immutable inputs.
      // Only the ephemeral loopback port is chosen after that approval.
      const result = await invoke(
        [
          'test',
          ...args,
          '--target',
          target,
          '--profile',
          'americano',
          '--browser',
          browser,
          '--approve',
          review.sha256,
          suite.guided ? '--suggest' : '--forms',
          ...(allowSubmit ? ['--allow-submit'] : []),
        ],
        1,
      );
      return verifyResults(suite, result);
    });
  } finally {
    rmSync(work, { recursive: true, force: true, maxRetries: 3 });
  }
}

/**
 * Read one set of options and show a preview unless permission matches it. Changing the
 * selected browser after preview requires another review.
 */
export async function main(args) {
  const options = Object.fromEntries(
    ['profile', 'root', 'browser', 'source', 'fields', 'required', 'bundle', 'approve'].map(
      (name) => [name, { type: 'string' }],
    ),
  );
  options['allow-submit'] = { type: 'boolean' };
  options['allow-replay'] = { type: 'boolean' };
  const { values, tokens } = parseArgs({ args, options, tokens: true, allowPositionals: false });
  check(Object.keys(values).length === tokens.length, 'DUPLICATE_ARGUMENT');
  const snapshot = prepare(values);
  const { suite, digest } = snapshot;
  const plan = planFor(suite, 'loopback');
  const needsSubmit = plan.tasks.some((t) => t.steps?.some((s) => s.action === 'submit'));
  if (values.approve === undefined) {
    console.info('Preview only. Review the local files and checks before using --approve.');
    console.info(values.profile, values.browser, 'on an ephemeral loopback origin');
    console.info(JSON.stringify(plan, null, 2));
    if (needsSubmit)
      console.info('Also requires --allow-submit to rehearse the local form handler.');
    if (suite.guided) console.info('Review suggestions for', suite.examples.join(', '));
    if (suite.choices)
      console.info(
        'Also requires --allow-replay for this exact order and a second visit with a changed label.',
        JSON.stringify(suite.order),
      );
    for (const { id, fields, required, checkpoints, sensitiveKind, invalid } of suite.cases) {
      if (suite.choices) continue;
      console.info(id, 'expected fields', fields, 'required', required);
      if (invalid !== undefined) console.info('Expected fields with errors', invalid);
      if (checkpoints) console.info('Step, visible, hidden', JSON.stringify(checkpoints));
      if (sensitiveKind) console.info('Ask before using', sensitiveKind);
    }
    console.info('Expected control failure', suite.negative.code);
    if (suite.errorTestId) {
      for (const check of [...suite.cases, suite.negative])
        console.info(
          check.id ?? 'control',
          'expected visible results',
          JSON.stringify(check.workflow),
        );
      console.info(
        'Expected failure step',
        suite.negative.failedStep ?? suite.negative.steps.length,
      );
    }
    console.info('SHA-256', digest);
    return;
  }
  check(values.approve === digest, 'APPROVAL_MISMATCH');
  check(
    Boolean(values['allow-replay']) === Boolean(suite.choices),
    suite.choices ? 'REPLAY_APPROVAL_REQUIRED' : 'UNUSED_OPTIONS',
  );
  check(
    Boolean(values['allow-submit']) === needsSubmit,
    needsSubmit ? 'SUBMIT_APPROVAL_REQUIRED' : 'UNUSED_OPTIONS',
  );
  const result = await runProfile(snapshot, values.browser, values['allow-submit']);
  console.info(
    'PASS',
    values.profile,
    'baseline and expected failure verified',
    JSON.stringify(result),
  );
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  main(process.argv.slice(2)).catch((error) => {
    // Filesystem and subprocess errors can include private paths or source.
    const message = /^[A-Z_]+$/.test(error.message)
      ? error.message
      : 'CHECK_INPUTS_AND_LOCAL_TOOLS';
    console.error('Local regression incomplete.', message);
    process.exitCode = 1;
  });
}
