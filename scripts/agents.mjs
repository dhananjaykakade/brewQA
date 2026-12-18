/**
 * These integration tests use the generated assistant settings to start BrewQA directly. A
 * temporary local app can fail once and then recover, so a retest has a known answer.
 *
 * @see https://nodejs.org/api/
 * @see https://modelcontextprotocol.io/specification/2025-11-25
 */

import {
  copyFileSync,
  existsSync,
  mkdirSync,
  readFileSync,
  realpathSync,
  writeFileSync,
} from 'node:fs';
import { createHash, randomUUID } from 'node:crypto';
import { execFileSync, spawn } from 'node:child_process';
import { join, resolve } from 'node:path';
import assert from 'node:assert/strict';
import { configure } from '../plugins/configure.mjs';
import { createInterface } from 'node:readline';
import { createServer } from 'node:http';
import { once } from 'node:events';
import { setTimeout as pause } from 'node:timers/promises';

/** Read a JSON example or generated configuration so its fields can be compared. */
const read = (file) => JSON.parse(readFileSync(file, 'utf8'));

// Exercise the exact launch commands without requiring any assistant clients.
// The optional host-smoke and codex-smoke checks cover native discovery.
/**
 * Open the specified connection and test either inspection alone or the exact permissions
 * supplied for a run.
 */
async function check(config, expectedHash, grant) {
  const child = spawn(config.command, config.args, {
    stdio: ['pipe', 'pipe', 'inherit'],
    windowsHide: true,
    timeout: 20000,
    env: grant?.identity ? { ...process.env, ...grant.identity } : process.env,
  });
  const exit = once(child, 'exit');
  const lines = createInterface({ input: child.stdout })[Symbol.asyncIterator]();
  let id = 0;
  /**
   * Write one complete message followed by a newline so the server knows where to stop reading.
   */
  function send(message) {
    child.stdin.write(JSON.stringify({ jsonrpc: '2.0', ...message }) + '\n');
  }
  /**
   * Match a request with its reply by number. A reply to another question cannot satisfy this
   * one.
   */
  async function rpc(method, params = {}) {
    send({ method, params, id: ++id });
    const reply = JSON.parse((await lines.next()).value);
    assert.equal(reply.jsonrpc, '2.0');
    assert.equal(reply.id, id);
    assert.equal(reply.error, undefined);
    return reply.result;
  }
  /** Ask for one tool and verify whether access should be granted or refused. */
  async function call(name, args = {}, denied = false) {
    const result = await rpc('tools/call', { name: 'brewqa_' + name, arguments: args });
    assert.equal(result.isError, denied);
    return JSON.parse(result.content[0].text);
  }
  try {
    const hello = await rpc('initialize', {
      protocolVersion: '2025-11-25',
      clientInfo: { name: 'fixture', version: '1' },
      capabilities: {},
    });
    assert.equal(hello.serverInfo.name, 'brewqa');
    send({ method: 'notifications/initialized' });
    const list = await rpc('tools/list');
    assert.equal(list.tools.length, 10);
    const prompts = await rpc('prompts/list');
    assert.equal(prompts.prompts[0].name, 'brewqa_generate_plan');
    const proposal = await rpc('prompts/get', {
      name: 'brewqa_generate_plan',
      arguments: {
        target: 'http://127.0.0.1:4173',
        goal: 'Check the home page for layout issues.',
      },
    });
    assert.match(proposal.messages[0].content.text, /brewqa_draft/);
    const suggestion = await call('draft', {
      target: 'http://127.0.0.1:4173',
      checks: [{ path: '/', status: 200, audit: true, capture: true }],
    });
    assert.equal(suggestion.plan.tasks[0].visual.mode, 'capture');
    assert.equal(suggestion.plan.tasks[0].audit, true);
    assert.equal(
      (
        await call(
          'draft',
          { target: 'http://127.0.0.1:4173', checks: [{ path: '/unknown', status: 200 }] },
          true,
        )
      ).error,
      'PAGE_NOT_DISCOVERED',
    );
    assert.equal((await call('discover')).framework, 'Next.js');
    const doctor = await call('doctor');
    assert.equal(doctor.executionEnabled, Boolean(grant));
    assert.equal(doctor.saveEnabled, Boolean(grant));
    const file = grant?.identity ? 'app.json' : 'fixture.json';
    const review = await call('plan', { file });
    assert.equal(review.sha256, expectedHash);
    const input = {
      file,
      profile: review.plan.profile,
      approve: review.sha256,
      target: review.plan.target,
      save: true,
    };
    if (!grant) {
      for (const save of [false, true]) {
        const denial = await call('run', { ...input, save }, true);
        assert.equal(denial.error, 'OPERATOR_APPROVAL_REQUIRED');
      }
      return;
    }
    /**
     * Start a check and read its progress until both the report and the list of issues can be
     * inspected.
     */
    async function run(method, args) {
      const { jobId } = await call(method, args);
      for (let i = 0; i < 400; i++) {
        const state = await call('status', { jobId });
        if (state.state === 'finished') {
          assert.equal(state.completed, grant.identity ? 8 : 2);
          return {
            issues: (await call('failures', { jobId })).issues,
            report: await call('report', { jobId }),
          };
        }
        await pause(25);
      }
      throw new Error('Job did not finish');
    }
    if (grant.identity) {
      const { report, issues } = await run('run', {
        ...input,
        build: true,
        start: true,
        auth: true,
        write: true,
      });
      assert.deepEqual(issues, []);
      assert.equal(report.verdict, 'PASSED CHECKED SCOPE');
      assert.equal(report.results[0].exitCode, 0);
      assert.equal(report.results[7].actualStatus, 401);
      for (const value of Object.values(grant.identity))
        assert.ok(!JSON.stringify(report).includes(value));
      return;
    }
    assert.equal((await call('run', { ...input, auth: true }, true)).error, 'SESSION_SCOPE_DENIED');
    const failure = await run('run', input);
    assert.equal(failure.report.verdict, 'NOT READY');
    assert.deepEqual(
      failure.issues.map((r) => r.id),
      ['missing-page'],
    );
    grant.fix();
    const success = await run('retest', {
      ...input,
      runId: failure.report.runId,
      only: ['missing-page'],
    });
    assert.equal(success.report.retestOf, failure.report.runId);
    assert.equal(success.report.verdict, 'PASSED CHECKED SCOPE');
    assert.deepEqual(success.issues, []);
  } finally {
    child.stdin.end();
    assert.deepEqual(await exit, [0, null]);
  }
}

/** Take the freshly built command and a disposable workspace from the verification script. */
const [cli, workspace] = process.argv.slice(2);
/** Use a project name containing spaces to catch mistakes in how arguments are passed. */
const root = join(workspace, 'app with spaces');
mkdirSync(root);
writeFileSync(join(root, 'package.json'), JSON.stringify({ dependencies: { next: '16' } }));
mkdirSync(join(root, 'app'));
writeFileSync(join(root, 'app', 'page.tsx'), 'export default function Test() {return null}');
/** Switch the sample server between its failing answer and the expected one for a retest. */
let fixed = false;
/** Count visits. Inspecting a plan should leave this number at zero. */
let hits = 0;
/** Serve predictable answers on a local port without relying on an outside project. */
const fixture = createServer((req, res) => {
  hits++;
  res.writeHead(req.url === '/' ? 200 : fixed ? 404 : 500).end();
});
fixture.listen(0, '127.0.0.1');
await once(fixture, 'listening');
try {
  const doc = read('packages/contracts/examples/espresso-dependencies.v1.json');
  doc.target = 'http://127.0.0.1:' + fixture.address().port;
  const body = JSON.stringify(doc);
  writeFileSync(join(root, 'fixture.json'), body);
  // The reviewed synthetic fixture has the same field order as the Go contract.
  const hash = createHash('sha256').update(body).digest('hex');
  const settings = ['--root', root, '--bin', resolve(cli)];
  const view = join(workspace, 'view');
  const run = join(workspace, 'run');
  configure([...settings, '--out', view]);
  assert.throws(() => configure([...settings, '--out', view]), { code: 'EEXIST' });
  assert.throws(() => configure([...settings, '--out', run, '--allow-save']), /reviewed/);
  const grantArgs = ['--target', doc.target, '--approve', hash, '--allow-save'];
  const approved = [...settings, '--out', run, ...grantArgs];
  for (const duplicate of [
    ['--root=' + workspace],
    ['--target', 'http://localhost:4173'],
    ['--approve=' + 'a'.repeat(64)],
    ['--allow-save'],
  ]) {
    assert.throws(() => configure([...approved, ...duplicate]), /Duplicate option/);
    assert.equal(existsSync(run), false);
  }
  configure(approved);
  assert.throws(
    () =>
      configure([
        ...settings,
        '--out',
        join(workspace, 'denied'),
        '--target',
        doc.target,
        '--approve',
        hash,
        '--allow-screenshots',
      ]),
    /Screenshots require/,
  );
  const market = read(join(view, 'codex/.agents/plugins/marketplace.json'));
  // A host can only rehearse a form when the operator also chooses a browser.
  const rehearsal = join(workspace, 'rehearsal');
  const formArgs = [
    ...settings,
    '--out',
    rehearsal,
    '--target',
    doc.target,
    '--approve',
    hash,
    '--allow-submit',
  ];
  assert.throws(() => configure(formArgs), /requires --browser/);
  configure([...formArgs, '--browser', 'chrome']);
  assert.ok(
    read(join(rehearsal, 'codex/plugins/brewqa/.mcp.json')).mcpServers.brewqa.args.includes(
      '--allow-submit',
    ),
  );
  const plugin = join(view, 'codex', market.plugins[0].source.path);
  const metadata = read(join(plugin, '.codex-plugin/plugin.json'));
  assert.equal(metadata.name, 'brewqa');
  assert.match(
    readFileSync(join(plugin, metadata.skills, 'test-with-brewqa/SKILL.md'), 'utf8'),
    /brewqa_retest/,
  );
  const codexPath = 'codex/plugins/brewqa/.mcp.json';
  assert.equal(join(plugin, metadata.mcpServers), join(view, codexPath));
  const hosts = [
    [codexPath, {}],
    ['claude/.mcp.json', { type: 'stdio' }],
    ['cursor/.cursor/mcp.json', { type: 'stdio' }],
    ['gemini/.gemini/settings.json', { trust: false, timeout: 45000 }],
  ];
  const command = realpathSync(cli);
  const baseArgs = ['mcp', '--root', realpathSync(root)];
  /**
   * Check the exact program, arguments and settings written for one assistant before starting
   * it.
   */
  function checkedConfig(directory, [path, options], args) {
    const config = read(join(directory, path));
    assert.deepEqual(config, { mcpServers: { brewqa: { command, args, ...options } } });
    return config.mcpServers.brewqa;
  }
  // Exercise every inspection launch before any authorized run creates evidence.
  for (const host of hosts) {
    await check(checkedConfig(view, host, baseArgs), hash);
    assert.equal(hits, 0);
    assert.equal(existsSync(join(root, '.brewqa')), false);
  }
  for (const host of hosts) {
    fixed = false;
    await check(checkedConfig(run, host, [...baseArgs, ...grantArgs]), hash, {
      /**
       * Change only the test server's reply so the retest still uses the original expectations.
       */
      fix() {
        fixed = true;
      },
    });
  }
  console.info(
    'Verified inspection and granted stdio launches for four configurations, saved failures and targeted retests.',
  );
} finally {
  fixture.close();
}

// Use a disposable identity and a copy of the reviewed fixture. Do not persist
// environment values in the generated client files or reuse the HTTP server.
/**
 * Copy the menu example into the temporary project so builds and sign-ins stay separate from
 * the working tree.
 */
const app = join(root, 'fixtures', 'app');
mkdirSync(app, { recursive: true });
for (const name of ['identity.mjs', 'build.mjs', 'server.mjs', 'menu.json'])
  copyFileSync(join('fixtures/app', name), join(app, name));
/**
 * Generate one-time sign-in values. The resulting configuration must contain neither of them.
 */
const identity = { BREWQA_TEST_USER: randomUUID(), BREWQA_TEST_PASSWORD: randomUUID() };
execFileSync(process.execPath, [join(app, 'identity.mjs')], {
  env: { ...process.env, ...identity },
  timeout: 5000,
  windowsHide: true,
});
/** Find an available loopback port and release it for the sample server. */
const reserve = createServer();
reserve.listen(0, '127.0.0.1');
await once(reserve, 'listening');
/** Point a copy of the eight-step menu plan at that local port. */
const suite = read('packages/contracts/examples/americano-app.v1.3.json');
suite.target = 'http://127.0.0.1:' + reserve.address().port;
reserve.close();
await once(reserve, 'close');
writeFileSync(join(root, 'app.json'), JSON.stringify(suite));
/** Read the fingerprint of the temporary plan after its address has been set. */
const preview = JSON.parse(
  execFileSync(cli, ['plan', '--root', root, '--plan', 'app.json', '--json'], {
    encoding: 'utf8',
    timeout: 5000,
  }),
).review;
/** Keep the menu connection settings separate from the earlier inspection examples. */
const out = join(workspace, 'app-host');
/**
 * List only the grants this menu example needs and verify that they are refused without
 * approval.
 */
const args = [
  '--root',
  root,
  '--bin',
  resolve(cli),
  '--out',
  out,
  '--allow-build',
  '--allow-start',
  '--allow-auth',
  '--allow-write',
  '--allow-save',
];
assert.throws(() => configure(args), /reviewed/);
configure([...args, '--target', suite.target, '--approve', preview.sha256]);
/**
 * Read back the generated connection details and check for accidental inclusion of the
 * temporary identity.
 */
const config = read(join(out, 'codex/plugins/brewqa/.mcp.json')).mcpServers.brewqa;
for (const value of Object.values(identity)) assert.ok(!JSON.stringify(config).includes(value));
await check(config, preview.sha256, { identity });
console.info('Verified an eight-step local application run over MCP with scoped permissions.');
