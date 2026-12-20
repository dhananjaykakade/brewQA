/**
 * This optional test uses an installed Codex client with a temporary home. It checks the local
 * plugin connection by repeating a failed page check after the fixture is fixed.
 *
 * @see https://developers.openai.com/codex/mcp/
 * @see https://developers.openai.com/codex/app-server/
 * @see https://nodejs.org/api/
 */

// Optional: node scripts/codex-smoke.mjs PATH_TO_CODEX_BINARY PATH_TO_BREWQA.
// Uses a disposable Codex home. No model turns, accounts or external apps.
import { execFileSync, spawn } from 'node:child_process';
import { join, resolve } from 'node:path';
import { mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { configure } from '../plugins/configure.mjs';
import { createHash } from 'node:crypto';
import { createInterface } from 'node:readline';
import { createServer } from 'node:http';
import { once } from 'node:events';
import { setTimeout as pause } from 'node:timers/promises';
import { tmpdir } from 'node:os';

/** Choose the supplied Codex executable explicitly. */
const codex = resolve(process.argv[2]);
/** Choose the BrewQA binary being tested, independent of the shell search path. */
const cli = resolve(process.argv[3]);
/** Keep the client settings and test project under a disposable directory. */
const temp = mkdtempSync(join(tmpdir(), 'brewqa-codex-'));
/** Create the folder that the generated connection will be allowed to inspect. */
const root = join(temp, 'app');
/** Store the generated assistant configurations together for this test. */
const bundle = join(temp, 'bundle');
/** Use the local Codex plugin catalog from the generated files. */
const market = join(bundle, 'codex');
/** Give the client separate settings so the test leaves the user's Codex home alone. */
const home = join(temp, 'home');
/** Launch from the temporary directory and point the client at those temporary settings. */
const options = { cwd: temp, env: { ...process.env, CODEX_HOME: home }, windowsHide: true };
/** Decide whether the missing-page route will still give the deliberately wrong reply. */
let fixed = false;
/**
 * Serve the home page and a second page that changes from 500 to the expected 404 after the
 * fix.
 */
const http = createServer((req, res) =>
  res.writeHead(req.url === '/' ? 200 : fixed ? 404 : 500).end(),
);
/**
 * Open a local client session for the check and shut it down afterward, including on failure.
 */
async function withServer(check) {
  const child = spawn(codex, ['--enable', 'plugins', 'app-server'], { ...options, timeout: 50000 });
  const finish = once(child, 'exit');
  const lines = createInterface({ input: child.stdout });
  child.stderr.resume();
  let id = 0;
  /** Write one complete message for the client to read. */
  function send(value) {
    child.stdin.write(JSON.stringify(value) + '\n');
  }
  /** Wait for the reply with the matching ID and stop waiting after a fixed deadline. */
  function call(method, params = {}) {
    const request = ++id;
    return new Promise((ok, fail) => {
      /** Remove this request's listener and timer so they cannot affect a later reply. */
      function cleanup() {
        lines.off('line', read);
        clearTimeout(deadline);
      }
      /** Ignore unrelated messages and return the requested result or an error. */
      function read(line) {
        const reply = JSON.parse(line);
        if (reply.id !== request) return;
        cleanup();
        if (reply.error) fail(new Error(method + ' failed with ' + reply.error.code));
        else ok(reply.result);
      }
      const deadline = setTimeout(() => {
        cleanup();
        fail(new Error('Timed out in ' + method));
      }, 15000);
      lines.on('line', read);
      send({ id: request, method, params });
    });
  }
  try {
    await call('initialize', {
      clientInfo: { name: 'brewqa_check', title: 'BrewQA fixture', version: '1.0.0' },
      capabilities: { experimentalApi: true },
    });
    send({ method: 'initialized' });
    await check(call);
  } finally {
    child.stdin.end();
    lines.close();
    child.kill();
    await finish;
  }
}
try {
  mkdirSync(home);
  mkdirSync(root);
  writeFileSync(join(root, 'package.json'), '{"dependencies":{"vite":"7"}}');
  writeFileSync(join(root, 'index.html'), '<title>Test</title>');
  http.listen(0, '127.0.0.1');
  await once(http, 'listening');
  const doc = JSON.parse(
    readFileSync('packages/contracts/examples/espresso-dependencies.v1.json', 'utf8'),
  );
  doc.target = 'http://127.0.0.1:' + http.address().port;
  const json = JSON.stringify(doc);
  const approve = createHash('sha256').update(json).digest('hex');
  writeFileSync(join(root, 'fixture.json'), json);
  configure([
    '--root',
    root,
    '--bin',
    cli,
    '--out',
    bundle,
    '--approve',
    approve,
    '--target',
    doc.target,
    '--allow-save',
  ]);
  execFileSync(codex, ['plugin', 'marketplace', 'add', market], { ...options, timeout: 15000 });
  const where = {
    marketplacePath: join(market, '.agents/plugins/marketplace.json'),
    pluginName: 'brewqa',
  };
  await withServer(async (call) => {
    await call('plugin/install', where);
  });
  await withServer(async (call) => {
    const info = await call('plugin/read', where);
    assert.equal(info.plugin.summary.enabled, true);
    const servers = await call('mcpServerStatus/list');
    assert.equal(Object.keys(servers.data.find((item) => item.name === 'brewqa').tools).length, 10);
    const { thread } = await call('thread/start', {
      cwd: root,
      ephemeral: true,
      approvalPolicy: 'never',
      sandbox: 'read-only',
      persistExtendedHistory: false,
    });
    /** Ask Codex to invoke one BrewQA tool and check the returned outcome. */
    async function tool(name, args = {}) {
      const result = await call('mcpServer/tool/call', {
        threadId: thread.id,
        server: 'brewqa',
        tool: 'brewqa_' + name,
        arguments: args,
      });
      assert.ok(!result.isError, name + ' failed');
      return JSON.parse(result.content[0].text);
    }
    assert.equal((await tool('discover')).framework, 'Vite');
    const draft = await tool('draft', {
      target: doc.target,
      checks: [{ path: '/', status: 200, audit: true, capture: true }],
    });
    assert.equal(draft.plan.tasks[0].visual.mode, 'capture');
    assert.equal(draft.plan.tasks[0].audit, true);
    assert.equal((await tool('doctor')).executionEnabled, true);
    const file = 'fixture.json';
    assert.equal((await tool('plan', { file })).sha256, approve);
    /** Start a run or retest and wait until its report can be read. */
    async function run(name, extra = {}) {
      const { jobId } = await tool(name, {
        file,
        profile: doc.profile,
        target: doc.target,
        approve,
        save: true,
        ...extra,
      });
      for (let i = 0; i < 100; i++) {
        const status = await tool('status', { jobId });
        if (status.state === 'finished') return await tool('report', { jobId });
        await pause(50);
      }
      throw new Error('Run did not finish');
    }
    const before = await run('run');
    assert.equal(before.verdict, 'NOT READY');
    assert.equal(before.results[1].code, 'STATUS_MISMATCH');
    fixed = true;
    const after = await run('retest', { runId: before.runId, only: ['missing-page'] });
    assert.equal(after.retestOf, before.runId);
    assert.equal(after.verdict, 'PASSED CHECKED SCOPE');
    console.info(
      'Codex loaded ten BrewQA tools, drafted a Vite page check, caught the seeded HTTP failure and passed the linked retest.',
    );
  });
} finally {
  http.close();
  rmSync(temp, { recursive: true, force: true, maxRetries: 5 });
}
