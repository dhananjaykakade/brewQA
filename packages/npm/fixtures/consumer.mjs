/**
 * A temporary project installs the actual test bundle. These tests exercise it the way a
 * project owner would, using a small local server with predictable replies.
 *
 * @see https://nodejs.org/api/
 */

// Copied to a disposable npm consumer, with no access to the workspace's modules.
import { after, before, test } from 'node:test';
import {
  appendFileSync,
  existsSync,
  readFileSync,
  statSync,
  truncateSync,
  writeFileSync,
} from 'node:fs';
import { BrewQAError, expectPlan, expectRetest, expectStatus } from '@brewqa/test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { createRequire } from 'node:module';
import { createServer } from 'node:http';
import { execFileSync } from 'node:child_process';
import { join } from 'node:path';
import { once } from 'node:events';

/**
 * Count the paths the local server actually receives, making an unintended extra visit visible.
 */
const requests = [];
/**
 * Provide successful, missing, redirected and interrupted replies. The items page also contains
 * test text that must stay out of an error.
 */
const server = createServer((req, res) => {
  requests.push(req.url);
  if (req.url === '/wait') return;
  if (req.url === '/broken') return req.socket.destroy();
  if (req.url === '/items') {
    return res
      .writeHead(200, { 'Content-Type': 'application/json' })
      .end('{"count":2,"note":"private body"}');
  }
  if (req.url === '/redirect') res.setHeader('Location', '/unexpected');
  res
    .writeHead(req.url === '/redirect' ? 302 : req.url === '/' ? 200 : 404)
    .end('private response');
});
/** Keep the address assigned when the server starts so each test uses that exact local port. */
let target;
before(async () => {
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  target = 'http://127.0.0.1:' + server.address().port;
});
after(() => {
  server.close();
  server.closeAllConnections();
});

/**
 * Change a disposable copy of the bundled program and check that verification catches the
 * change before startup.
 */
test('refuses changed bytes before starting the bundled runner', async () => {
  const suffix = process.platform === 'win32' ? '.exe' : '';
  const file = process.platform + '-' + process.arch + suffix;
  const binary = join('node_modules', '@brewqa', 'test', 'bin', file);
  const size = statSync(binary).size;
  appendFileSync(binary, 'changed');
  try {
    await assert.rejects(expectStatus({ target }), {
      code: 'INSTALLATION_ERROR',
      message: /Checksum mismatch/,
    });
    assert.deepEqual(requests, []);
  } finally {
    truncateSync(binary, size);
  }
});

/**
 * Try both JavaScript import styles, then verify that a redirect does not cause a second visit.
 */
test('imports from CommonJS and ESM, checks statuses and never follows redirects', async () => {
  assert.equal(createRequire(import.meta.url)('@brewqa/test').expectStatus, expectStatus);
  assert.equal((await expectStatus({ target })).actualStatus, 200);
  await expectStatus({ target, path: '/missing', expectedStatus: 404 });
  await expectStatus({ target, path: '/redirect', expectedStatus: 302 });
  await assert.rejects(expectStatus({ target, path: '/private-path' }), (error) => {
    assert.ok(error instanceof BrewQAError);
    assert.equal(error.code, 'STATUS_MISMATCH');
    assert.equal(error.result.actualStatus, 404);
    assert.match(error.message, /Expected HTTP 200, received 404/);
    assert.doesNotMatch(error.stack + JSON.stringify(error), /private|127\.0\.0\.1/);
    return true;
  });
  assert.deepEqual(requests.splice(0), ['/', '/missing', '/redirect', '/private-path']);
});

/** Pass invalid scope choices and check that the server receives no requests from them. */
test('rejects unapproved scope before sending a request', async () => {
  for (const change of [
    { target: 'https://example.invalid' },
    { path: '/../private' },
    { path: '/x?token=private' },
  ]) {
    await assert.rejects(expectStatus({ target, ...change }), { code: 'TARGET_DENIED' });
  }
  await assert.rejects(expectStatus({ target, signal: AbortSignal.abort() }), {
    code: 'CANCELLED',
  });
  assert.deepEqual(requests, []);
});

/**
 * Stop a waiting request and check that the cancellation message contains no private reason or
 * command.
 */
test('cancels a live check without reflecting the command or abort reason', async () => {
  const controller = new AbortController();
  server.once('request', () => controller.abort('private'));
  await assert.rejects(expectStatus({ target, path: '/wait', signal: controller.signal }), {
    code: 'CANCELLED',
  });
  assert.deepEqual(requests.splice(0), ['/wait']);
});

/**
 * Write a sample file with spaces and an ampersand in its name. They must remain ordinary file
 * name characters.
 */
function saveFixture(doc) {
  const plan = 'test & sample.json';
  // Only this synthetic fixture's port varies. Pin the expected bytes independently of disk.
  const bytes = JSON.stringify(doc);
  const approve = createHash('sha256').update(bytes).digest('hex');
  writeFileSync(plan, bytes);
  return { target, root: process.cwd(), plan, approve, profile: doc.profile };
}

/**
 * Build a sample plan whose required flag can change so tests can compare a failure with a
 * review verdict.
 */
function fixture(required = true) {
  const task = {
    id: 'home',
    kind: 'http',
    method: 'GET',
    path: '/',
    expect: { status: 200 },
    timeoutMs: 5000,
    dependsOn: [],
    required: true,
  };
  return saveFixture({
    schemaVersion: '1.0',
    planId: 'fixture',
    target,
    profile: 'espresso',
    tasks: [task, { ...task, id: 'missing', path: '/missing', dependsOn: ['home'], required }],
  });
}

/**
 * Reviewing a browser plan is separate from granting a local submit event. For example,
 * an inherited option must not send a single request to the practice page.
 */
test('an approved browser plan cannot grant its own submit permission', async () => {
  const scope = saveFixture({
    schemaVersion: '1.5',
    planId: 'confirm',
    target,
    profile: 'americano',
    tasks: [
      {
        id: 'visit',
        kind: 'browser',
        method: 'GET',
        path: '/',
        expect: { status: 200 },
        timeoutMs: 15000,
        dependsOn: [],
        required: true,
        steps: [
          { action: 'submit', testId: 'finish' },
          { action: 'expectVisible', testId: 'result' },
        ],
        audit: true,
      },
    ],
  });
  const browser = { ...scope, browser: 'chrome' };
  for (const opts of [
    browser,
    { ...browser, allowSubmit: false },
    Object.assign(Object.create({ allowSubmit: true }), browser),
  ]) {
    await assert.rejects(expectPlan(opts), { code: 'ACTION_APPROVAL_REQUIRED' });
  }
  assert.deepEqual(requests, []);
});

/**
 * Compare a numeric count in an API reply while keeping the response text private and refusing
 * write requests.
 */
test('checks typed JSON without exposing response bodies or allowing mutations', async () => {
  /**
   * Make a one-task plan for a chosen path, method and expected reply so only that combination
   * changes.
   */
  function api(path, method, expect) {
    const task = {
      id: 'items',
      kind: 'api',
      method,
      path,
      expect,
      timeoutMs: 3000,
      dependsOn: [],
      required: true,
    };
    return saveFixture({
      schemaVersion: '1.3',
      planId: 'inventory',
      target,
      profile: 'americano',
      tasks: [task],
    });
  }
  const expected = {
    status: 200,
    mediaType: 'application/json',
    json: [{ pointer: '/count', equals: 2 }],
  };
  const report = await expectPlan(api('/items', 'GET', expected));
  assert.equal(report.results[0].kind, 'api');
  assert.doesNotMatch(JSON.stringify(report), /private body|127\.0\.0\.1/);
  expected.json[0].equals = '2';
  await assert.rejects(expectPlan(api('/items', 'GET', expected)), (error) => {
    assert.equal(error.code, 'JSON_MISMATCH_1');
    assert.doesNotMatch(error.stack + JSON.stringify(error), /private body|127\.0\.0\.1/);
    return true;
  });
  await assert.rejects(expectPlan(api('/items', 'DELETE', { status: 200 })), {
    code: 'ACTION_APPROVAL_REQUIRED',
  });
  assert.deepEqual(requests.splice(0), ['/items', '/items']);
  await assert.rejects(expectPlan(api('/broken', 'GET', { status: 200 })), (error) => {
    assert.equal(error.report?.verdict, 'INCOMPLETE');
    assert.equal(error.report.results[0].outcome, 'ERROR');
    return true;
  });
  assert.deepEqual(requests.splice(0), ['/broken']);
});

/**
 * Try missing approval, extra permissions and an edited plan. The runner should stop before
 * checking the page.
 */
test('requires the reviewed hash and rejects extra permissions or a changed plan', async () => {
  const scope = fixture();
  const cli = join('node_modules', '@brewqa', 'test', 'launcher.mjs');
  const preview = execFileSync(
    process.execPath,
    [cli, 'plan', '--root', scope.root, '--plan', scope.plan, '--json'],
    { timeout: 5000, encoding: 'utf8' },
  );
  assert.equal(JSON.parse(preview).review.sha256, scope.approve);
  await assert.rejects(expectPlan({ ...scope, allowWrite: true }), TypeError);
  await assert.rejects(expectPlan({ ...scope, allowSubmit: true }), TypeError);
  await assert.rejects(expectPlan({ ...scope, allowSubmit: 'yes' }), TypeError);
  await assert.rejects(expectPlan({ ...scope, approve: '0'.repeat(64) }), {
    code: 'APPROVAL_MISMATCH',
  });
  await assert.rejects(expectPlan({ ...scope, target: target.replace('127.0.0.1', 'localhost') }), {
    code: 'APPROVAL_MISMATCH',
  });
  const file = readFileSync(scope.plan, 'utf8');
  writeFileSync(scope.plan, file.replace('/missing', '/changed'));
  await assert.rejects(expectPlan(scope), { code: 'APPROVAL_MISMATCH' });
  assert.deepEqual(requests, []);
  assert.equal(existsSync('.brewqa'), false);
});

/**
 * Check that a review verdict fails the test and that inherited settings cannot silently save a
 * report.
 */
test('review verdicts fail the test, with saving disabled unless explicitly requested', async () => {
  const options = Object.assign(Object.create({ save: true }), fixture(false));
  await assert.rejects(expectPlan(options), (error) => error.report?.verdict === 'REVIEW');
  assert.equal(existsSync('.brewqa'), false);
  assert.deepEqual(requests.splice(0), ['/', '/missing']);
});

/**
 * Start with a failing check, correct the test server's answer and verify that a retest also
 * runs the prerequisite.
 */
test('reports the failing task and retests its prerequisites after a fix', async () => {
  const scope = fixture();
  let run;
  await assert.rejects(expectPlan({ ...scope, save: true }), (error) => {
    assert.equal(error.report?.verdict, 'NOT READY');
    assert.equal(error.code, 'STATUS_MISMATCH');
    assert.match(error.message, /missing/);
    run = error.report.runId;
    return true;
  });
  assert.match(run, /^[a-f0-9]{32}$/);
  assert.ok(existsSync(join('.brewqa', 'runs', run, 'summary.json')));
  await assert.rejects(expectRetest({ ...scope, run, only: ['unknown'] }), {
    code: 'INVALID_RETEST_SELECTION',
  });
  assert.deepEqual(requests.splice(0), ['/', '/missing']);
  const subset = await expectRetest({ ...scope, run, only: ['home'] });
  assert.equal(subset.totalTasks, 2);
  assert.equal(subset.results.length, 1);
  assert.equal(subset.runId, undefined);
  assert.deepEqual(requests.splice(0), ['/']);
  server.removeAllListeners('request');
  server.on('request', (req, res) => {
    requests.push(req.url);
    res.writeHead(200).end();
  });
  const result = await expectRetest({ ...scope, run, only: ['missing'], save: true });
  assert.equal(result.retestOf, run);
  assert.notEqual(result.runId, run);
  assert.ok(existsSync(join('.brewqa', 'runs', result.runId, 'summary.json')));
  assert.deepEqual(result.selected, ['missing']);
  assert.deepEqual(
    result.results.map((row) => row.id),
    ['home', 'missing'],
  );
  assert.deepEqual(requests.splice(0), ['/', '/missing']);
  assert.equal((await expectPlan(scope)).verdict, 'PASSED CHECKED SCOPE');
});
