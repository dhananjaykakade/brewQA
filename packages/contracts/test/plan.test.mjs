import Ajv from 'ajv';
import assert from 'node:assert/strict';
import { planSchema } from '../dist/plan.js';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';
import { z } from 'zod';

const input = JSON.parse(readFileSync('examples/espresso-http.v1.json', 'utf8'));
const check = new Ajv({ strict: true }).compile(z.toJSONSchema(planSchema, { target: 'draft-7' }));

function verify(value, expected) {
  assert.equal(planSchema.safeParse(value).success, expected);
  assert.equal(check(value), expected);
}

test('the blueprint fixture is accepted in both formats', () => verify(input, true));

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
