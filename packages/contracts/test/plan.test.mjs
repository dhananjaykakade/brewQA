import { browserPlanSchema, journeyPlanSchema, planSchema } from '../dist/plan.js';
import Ajv from 'ajv';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { z } from 'zod';

test('only version 1.2 allows typed navigation and form checks', () => {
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

const input = JSON.parse(readFileSync('examples/espresso-http.v1.json', 'utf8'));
const check = new Ajv({ strict: true }).compile(z.toJSONSchema(planSchema, { target: 'draft-7' }));

function verify(value, expected) {
  assert.equal(planSchema.safeParse(value).success, expected);
  assert.equal(check(value), expected);
}

test('the blueprint fixture is accepted in both formats', () => verify(input, true));

test('browser steps are typed, bounded and separate from HTTP v1', () => {
  const example = JSON.parse(readFileSync('examples/americano-browser.v1.1.json', 'utf8'));
  const schema = new Ajv({ strict: true }).compile(
    z.toJSONSchema(browserPlanSchema, { target: 'draft-7' }),
  );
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

test('shared dependency example preserves the prerequisite and expected status', () => {
  const graph = JSON.parse(readFileSync('examples/espresso-dependencies.v1.json', 'utf8'));
  verify(graph, true);
  assert.deepEqual(graph.tasks[1].dependsOn, [graph.tasks[0].id]);
  assert.equal(graph.tasks[1].expect.status, 404);
  for (const dependsOn of [null, 'home', [''], [5]]) {
    verify({ ...graph, tasks: [graph.tasks[0], { ...graph.tasks[1], dependsOn }] }, false);
  }
});

test('invalid versions, missing tasks and inline credentials fail closed', () => {
  verify({ ...input, schemaVersion: '2.0' }, false);
  verify({ ...input, tasks: [] }, false);
  verify({ ...input, credentials: {} }, false);
});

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
