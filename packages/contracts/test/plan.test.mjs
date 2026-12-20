/**
 * Every plan example is checked in two forms. Zod reads the rules in the source and Ajv reads
 * the exported JSON Schema. A mismatch means different tools could disagree about a file.
 *
 * @see https://zod.dev/json-schema
 * @see https://ajv.js.org/json-schema.html
 * @see https://nodejs.org/api/
 */

import {
  browserPlanSchema,
  formPlanSchema,
  journeyPlanSchema,
  planSchema,
  recordingPlanSchema,
  rulePlanSchema,
  suitePlanSchema,
  visualPlanSchema,
  workflowPlanSchema,
} from '../dist/plan.js';
import Ajv from 'ajv';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { z } from 'zod';

/**
 * Check the options journey in 1.2, including the extra rules for following a link and choosing
 * a value.
 */
test('version 1.2 introduces typed navigation and form checks', () => {
  const plan = JSON.parse(readFileSync('examples/americano-journey.v1.2.json', 'utf8'));
  const validate = new Ajv({ strict: true }).compile(
    z.toJSONSchema(journeyPlanSchema, { target: 'draft-7' }),
  );
  assert.ok(validate(plan) && journeyPlanSchema.safeParse(plan).success);
  assert.equal(browserPlanSchema.safeParse({ ...plan, schemaVersion: '1.1' }).success, false);
  for (const [index, value] of [
    [1, '//other'],
    [1, '/options?x=1'],
    [2, ''],
    [5, 'yes'],
    [0, 'ignored'],
  ]) {
    const bad = structuredClone(plan);
    bad.tasks[0].steps[index].value = value;
    assert.equal(validate(bad), false);
    assert.equal(journeyPlanSchema.safeParse(bad).success, false);
  }
});

/**
 * Keep the form example aligned across validators. Even a plausible destination attached
 * to submit is invalid, since that step only rehearses an event on the current page.
 */
test('1.5 requires audited form tasks and typed expectations without a request payload', () => {
  const plan = JSON.parse(readFileSync('examples/americano-forms.v1.5.json', 'utf8'));
  const validate = new Ajv({ strict: true }).compile(
    z.toJSONSchema(formPlanSchema, { target: 'draft-7' }),
  );
  /** Verify both readers, for example when an email expectation names the wrong rule. */
  function verifyForm(doc, ok) {
    assert.equal(validate(doc), ok);
    assert.equal(formPlanSchema.safeParse(doc).success, ok);
  }
  verifyForm(plan, true);
  assert.equal(visualPlanSchema.safeParse({ ...plan, schemaVersion: '1.4' }).success, false);
  for (const change of [
    { audit: false },
    { audit: undefined },
    { kind: 'api' },
    { assets: [] },
    { visual: { mode: 'capture' } },
    { steps: [] },
    { steps: Array(13).fill({ action: 'submit', testId: 'finish' }) },
    { steps: [{ action: 'submit', testId: 'finish', value: '/confirm' }] },
    { steps: [{ action: 'expectRequired', testId: 'email', value: 'yes' }] },
    { steps: [{ action: 'expectValidity', testId: 'email', value: 'unknown' }] },
    { steps: [{ action: 'expectHidden', testId: 'email', value: 'true' }] },
    { steps: [{ action: 'toggle', testId: 'section', value: 'text' }] },
  ])
    verifyForm({ ...plan, tasks: [{ ...plan.tasks[0], ...change }] }, false);
});

/** Load the smallest shared example as the starting point for individual changes. */
const input = JSON.parse(readFileSync('examples/espresso-http.v1.json', 'utf8'));
/** Prepare an independent validator from the exported 1.0 rules. */
const check = new Ajv({ strict: true }).compile(z.toJSONSchema(planSchema, { target: 'draft-7' }));

/** Ask both validators to accept or reject the same proposed HTTP plan. */
function verify(value, expected) {
  assert.equal(planSchema.safeParse(value).success, expected);
  assert.equal(check(value), expected);
}

/** Show that the original home page example passes both checks. */
test('the blueprint fixture is accepted in both formats', () => verify(input, true));

/**
 * Try a browser plan with valid and invalid steps and make sure it stays separate from the
 * basic HTTP format.
 */
test('browser steps are typed, bounded and separate from HTTP v1', () => {
  const example = JSON.parse(readFileSync('examples/americano-browser.v1.1.json', 'utf8'));
  const schema = new Ajv({ strict: true }).compile(
    z.toJSONSchema(browserPlanSchema, { target: 'draft-7' }),
  );
  /**
   * Check the same browser plan with each validator. Both must agree with the expected answer.
   */
  function verifyBrowser(plan, ok) {
    assert.equal(browserPlanSchema.safeParse(plan).success, ok);
    assert.equal(schema(plan), ok);
  }
  verifyBrowser(example, true);
  verify(example, false);
  verifyBrowser(input, false);
  verifyBrowser({ ...example, target: 'http://example.test:4173' }, false);
  const first = example.tasks[0];
  for (const change of [
    { steps: [] },
    { steps: Array(13).fill(first.steps[0]) },
    { steps: [{ action: 'evaluate', testId: 'name', value: 'arbitrary' }] },
    { steps: [{ action: 'click', testId: 'a > b' }] },
    { steps: [{ action: 'click', testId: 'name', value: 'ignored' }] },
    { steps: [{ action: 'fill', testId: 'name' }] },
    { assets: ['//outside.test/a.js'] },
    { method: 'POST' },
    { timeoutMs: 15001 },
  ])
    verifyBrowser({ ...example, tasks: [{ ...first, ...change }] }, false);
});

/** Keep the second check linked to the first and preserve the deliberate 404 expectation. */
test('shared dependency example preserves the prerequisite and expected status', () => {
  const graph = JSON.parse(readFileSync('examples/espresso-dependencies.v1.json', 'utf8'));
  verify(graph, true);
  assert.deepEqual(graph.tasks[1].dependsOn, [graph.tasks[0].id]);
  assert.equal(graph.tasks[1].expect.status, 404);
  for (const dependsOn of [null, 'home', [''], [5]]) {
    verify({ ...graph, tasks: [graph.tasks[0], { ...graph.tasks[1], dependsOn }] }, false);
  }
});

/** Reject missing tasks, unknown versions and an extra credentials field. */
test('invalid versions, missing tasks and inline credentials fail closed', () => {
  verify({ ...input, schemaVersion: '2.0' }, false);
  verify({ ...input, tasks: [] }, false);
  verify({ ...input, credentials: {} }, false);
});

/**
 * Check that a target names a server and leaves the route to each task. A query string belongs
 * outside that address.
 */
test('target contains an HTTP origin without inline user information, paths or queries', () => {
  for (const target of ['https://example.test', 'http://[::1]:3000/', 'http://127.0.0.1:3000']) {
    verify({ ...input, target }, true);
  }
  for (const target of [
    'file:///local',
    'https://user@example.test',
    'https://example.test/login',
    'https://example.test?key=value',
    '',
  ]) {
    verify({ ...input, target }, false);
  }
});

/**
 * Reject invalid changes to the sample task, such as a timeout of zero or an unsupported
 * request method.
 */
test('rejects unsupported actions, bad response codes and invalid deadlines', () => {
  for (const patch of [
    { method: 'POST' },
    { path: '//outside.invalid' },
    { path: 'https://outside.invalid/' },
    { timeoutMs: 0 },
    { timeoutMs: 1.5 },
    { expect: {} },
    { expect: { status: 600 } },
    { required: 'yes' },
  ]) {
    verify({ ...input, tasks: [{ ...input.tasks[0], ...patch }] }, false);
  }
});

/**
 * Check the two menu script fingerprints without running either file. Even a comment changes
 * the approved bytes. Read only the known examples, never a path supplied by a plan.
 */
test('the 1.3 menu example matches the reviewed build and server files', () => {
  const { tasks } = JSON.parse(readFileSync('examples/americano-app.v1.3.json', 'utf8'));
  for (const [index, entry] of ['fixtures/app/build.mjs', 'fixtures/app/server.mjs'].entries()) {
    const bytes = readFileSync(new URL('../../../' + entry, import.meta.url));
    assert.equal(tasks[index].command.entry, entry);
    assert.equal(
      tasks[index].command.sha256,
      createHash('sha256').update(bytes).digest('hex'),
      entry,
    );
  }
});

/**
 * Change one app task at a time. A build entry cannot point above the project and a login
 * cannot contain a password field.
 */
test('version 1.3 keeps entry points, HTTP assertions and session actions distinct', () => {
  const plan = JSON.parse(readFileSync('examples/americano-app.v1.3.json', 'utf8'));
  const check = new Ajv({ strict: true }).compile(
    z.toJSONSchema(suitePlanSchema, { target: 'draft-7' }),
  );
  assert.ok(check(plan) && suitePlanSchema.safeParse(plan).success);
  const command = plan.tasks[0].command;
  for (const [index, change] of [
    [0, { command: { ...command, entry: '../build.mjs' } }],
    [0, { command: { ...command, args: [';echo'] } }],
    [0, { command: { ...command, sha256: 'wrong' } }],
    [0, { expect: { exitCode: 1 } }],
    [1, { method: 'POST' }],
    [1, { timeoutMs: 30001 }],
    [2, { body: [{ name: 'blend', value: 'tea' }] }],
    [3, { password: 'denied' }],
    [3, { body: [] }],
    [4, { method: 'TRACE' }],
    [4, { expect: { status: 302 } }],
    [4, { expect: { status: 200, json: [{ pointer: 'menu', equals: 1 }] } }],
    [4, { body: [{ name: 'blend', value: {} }] }],
    [6, { session: '' }],
  ]) {
    const invalid = structuredClone(plan);
    Object.assign(invalid.tasks[index], change);
    assert.equal(check(invalid), false);
    assert.equal(suitePlanSchema.safeParse(invalid).success, false);
  }
});

/**
 * Check the 1.4 screenshot rules, including an explicit reference for a comparison and a limit
 * on acceptable changes.
 */
test('1.4 visual checks pin an existing baseline and an explicit bounded tolerance', () => {
  const plan = JSON.parse(readFileSync('examples/americano-visual.v1.4.json', 'utf8'));
  const validate = new Ajv({ strict: true }).compile(
    z.toJSONSchema(visualPlanSchema, { target: 'draft-7' }),
  );
  /**
   * Compare both answers for each visual example so the exported rules cannot accept a shape
   * the source rejects.
   */
  function verifyVisual(doc, ok) {
    assert.equal(validate(doc), ok);
    assert.equal(visualPlanSchema.safeParse(doc).success, ok);
  }
  verifyVisual(plan, true);
  assert.equal(suitePlanSchema.safeParse({ ...plan, schemaVersion: '1.3' }).success, false);
  const t = plan.tasks[0];
  const compare = {
    mode: 'compare',
    baselineRun: 'a'.repeat(32),
    sha256: 'b'.repeat(64),
    maxChangedPixels: 0,
  };
  t.visual = compare;
  verifyVisual(plan, true);
  for (const visual of [
    { ...compare, maxChangedPixels: -1 },
    { ...compare, maxChangedPixels: 115201 },
    { ...compare, maxChangedPixels: undefined },
    { ...compare, sha256: '../x' },
    { ...compare, mode: 'capture' },
    { mode: 'capture', path: '/tmp/shot' },
  ]) {
    t.visual = visual;
    verifyVisual(plan, false);
  }
  delete t.visual;
  delete t.steps;
  verifyVisual(plan, true);
  delete t.audit;
  verifyVisual(plan, false);
});

/** Only the owner can label an example. Even a boundary case still needs an audited visit. */
test('1.6 requires a known case on every form task and preserves 1.5', () => {
  const plan = JSON.parse(readFileSync('examples/americano-rules.v1.6.json', 'utf8'));
  const validate = new Ajv({ strict: true }).compile(
    z.toJSONSchema(rulePlanSchema, { target: 'draft-7' }),
  );
  assert.ok(validate(plan) && rulePlanSchema.safeParse(plan).success);
  assert.equal(formPlanSchema.safeParse({ ...plan, schemaVersion: '1.5' }).success, false);
  for (const change of [
    { ruleCase: undefined },
    { ruleCase: '' },
    { ruleCase: 'guess' },
    { ruleCase: ['valid'] },
    { audit: undefined },
    { visual: { mode: 'capture' } },
    { steps: [] },
    { steps: [{ action: 'expectValidity', testId: 'guests', value: 'unknown' }] },
  ]) {
    const invalid = structuredClone(plan);
    Object.assign(invalid.tasks[1], change);
    assert.equal(validate(invalid), false);
    assert.equal(rulePlanSchema.safeParse(invalid).success, false);
  }
});

/** Both readers must reject an executable step in place of a menu option. */
test('1.8 accepts one recording menu with two fixed checks and bounded local choices', () => {
  const plan = JSON.parse(readFileSync('examples/americano-recording.v1.8.json', 'utf8'));
  const validate = new Ajv({ strict: true }).compile(
    z.toJSONSchema(recordingPlanSchema, { target: 'draft-7' }),
  );
  const [menu] = plan.tasks;
  /** Compare both schema readers when, for example, a click is changed to submit. */
  function accepts(tasks, expected) {
    const value = { ...plan, tasks };
    assert.equal(validate(value), expected);
    assert.equal(recordingPlanSchema.safeParse(value).success, expected);
  }
  accepts([menu], true);
  accepts(
    [
      {
        ...menu,
        choices: [
          { action: 'toggle', testId: 'details', label: 'Open details' },
          { action: 'fill', testId: 'example', value: 'Coffee', label: 'Name the sample' },
        ],
      },
    ],
    true,
  );
  assert.equal(workflowPlanSchema.safeParse({ ...plan, schemaVersion: '1.7' }).success, false);
  accepts([], false);
  accepts([menu, menu], false);
  for (const change of [
    { choices: undefined },
    { choices: [] },
    { choices: Array(11).fill(menu.choices[0]) },
    { required: false },
    { dependsOn: ['earlier'] },
    { audit: false },
    { steps: [menu.steps[0]] },
    { steps: [menu.steps[0], menu.choices[1]] },
    { errorTestId: undefined },
    { choices: [{ ...menu.choices[0], action: 'submit' }] },
    { choices: [{ ...menu.choices[1], action: 'follow', value: '/new' }] },
    { choices: [{ ...menu.choices[1], label: '<script>' }] },
    { choices: [{ ...menu.choices[1], value: 'private' }] },
    { choices: [{ ...menu.choices[1], selector: '.danger' }] },
  ])
    accepts([{ ...menu, ...change }], false);
});

/** A reviewed error marker belongs to a 1.7 audited task, never a 1.5 or 1.6 visit. */
test('1.7 accepts a workflow and rejects missing or unsafe error markers in both schemas', () => {
  const plan = JSON.parse(readFileSync('examples/americano-workflow.v1.7.json', 'utf8'));
  const validate = new Ajv({ strict: true }).compile(
    z.toJSONSchema(workflowPlanSchema, { target: 'draft-7' }),
  );
  assert.ok(validate(plan) && workflowPlanSchema.safeParse(plan).success);
  assert.equal(formPlanSchema.safeParse({ ...plan, schemaVersion: '1.5' }).success, false);
  assert.equal(
    rulePlanSchema.safeParse({
      ...plan,
      schemaVersion: '1.6',
      tasks: [{ ...plan.tasks[0], ruleCase: 'valid' }],
    }).success,
    false,
  );
  for (const change of [
    { errorTestId: undefined },
    { errorTestId: '' },
    { errorTestId: '[role=alert]' },
    { errorTestId: 'x'.repeat(65) },
    { errorTestId: ['problem'] },
    { audit: undefined },
    { ruleCase: 'valid' },
    { visual: { mode: 'capture' } },
    { steps: [] },
    { steps: [{ action: 'expectText', testId: 'heading' }] },
  ]) {
    const invalid = structuredClone(plan);
    Object.assign(invalid.tasks[0], change);
    assert.equal(validate(invalid), false);
    assert.equal(workflowPlanSchema.safeParse(invalid).success, false);
  }
});
