import { join, resolve } from 'node:path';
import { mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { configure } from '../plugins/configure.mjs';
import { createHash } from 'node:crypto';
import { createInterface } from 'node:readline';
import { createServer } from 'node:http';
import { once } from 'node:events';
import { setTimeout as pause } from 'node:timers/promises';
import { spawn } from 'node:child_process';

const read = (file) => JSON.parse(readFileSync(file, 'utf8'));

// Exercise each generated launch command independently. Only the Codex app
// server smoke test in the integration guide requires an installed host.
async function check(config, grant) {
  const child = spawn(config.command, config.args, {
    stdio: ['pipe', 'pipe', 'inherit'],
    windowsHide: true,
    timeout: 16000,
  });
  const exit = once(child, 'exit');
  const lines = createInterface({ input: child.stdout })[Symbol.asyncIterator]();
  let id = 0;
  function send(message) {
    child.stdin.write(JSON.stringify({ jsonrpc: '2.0', ...message }) + '\n');
  }
  async function rpc(method, params = {}) {
    send({ method, params, id: ++id });
    const reply = JSON.parse((await lines.next()).value);
    assert.equal(reply.jsonrpc, '2.0');
    assert.equal(reply.id, id);
    assert.equal(reply.error, undefined);
    return reply.result;
  }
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
    assert.equal(list.tools.length, 9);
    assert.equal((await call('discover')).framework, 'Next.js');
    assert.equal((await call('doctor')).executionEnabled, Boolean(grant));
    const file = 'fixture.json';
    const review = await call('plan', { file });
    const input = {
      file,
      profile: 'espresso',
      approve: review.sha256,
      target: review.plan.target,
      save: true,
    };
    if (!grant) {
      assert.equal((await call('run', input, true)).error, 'OPERATOR_APPROVAL_REQUIRED');
      return;
    }
    assert.equal(review.sha256, grant.hash);
    async function run(method, args) {
      const { jobId } = await call(method, args);
      for (let i = 0; i < 100; i++) {
        const state = await call('status', { jobId });
        if (state.state === 'finished') {
          assert.equal(state.completed, 2);
          return {
            issues: (await call('failures', { jobId })).issues,
            report: await call('report', { jobId }),
          };
        }
        await pause(25);
      }
      throw new Error('Job did not finish');
    }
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

const [cli, workspace] = process.argv.slice(2);
const root = join(workspace, 'app with spaces');
mkdirSync(root);
writeFileSync(join(root, 'package.json'), JSON.stringify({ dependencies: { next: '16' } }));
let fixed = false;
const fixture = createServer((req, res) =>
  res.writeHead(req.url === '/' ? 200 : fixed ? 404 : 500).end(),
);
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
  configure([...settings, '--out', run, '--target', doc.target, '--approve', hash, '--allow-save']);
  const market = read(join(view, 'codex/.agents/plugins/marketplace.json'));
  const plugin = join(view, 'codex', market.plugins[0].source.path);
  const metadata = read(join(plugin, '.codex-plugin/plugin.json'));
  assert.equal(metadata.name, 'brewqa');
  assert.match(
    readFileSync(join(plugin, metadata.skills, 'test-with-brewqa/SKILL.md'), 'utf8'),
    /brewqa_retest/,
  );
  await check(read(join(plugin, metadata.mcpServers)).mcpServers.brewqa);
  for (const path of [
    'codex/plugins/brewqa/.mcp.json',
    'claude/.mcp.json',
    'cursor/.cursor/mcp.json',
    'gemini/.gemini/settings.json',
  ]) {
    const config = read(join(run, path)).mcpServers.brewqa;
    if (path.startsWith('gemini')) assert.equal(config.trust, false);
    fixed = false;
    await check(config, {
      hash,
      fix() {
        fixed = true;
      },
    });
  }
  console.info(
    'Verified four MCP launch configurations, denied execution, saved failures and targeted retests.',
  );
} finally {
  fixture.close();
}
