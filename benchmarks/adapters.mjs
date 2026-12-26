/**
 * Compare checks on one invented café receipt. For example, changing its color
 * should fail a pixel comparison even when the order text still matches.
 * No project, server address, installed CLI or script can be passed in.
 *
 * @see https://nodejs.org/api/child_process.html#child_processexecfilefile-args-options-callback
 * @see ../docs/testing/qa-adapters.md
 */
import { fileURLToPath, pathToFileURL } from 'node:url';
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { createServer } from 'node:http';
import { execFile } from 'node:child_process';
import { join } from 'node:path';
import { once } from 'node:events';
import { parseBrowser } from './results.mjs';
import { promisify } from 'node:util';
import { tmpdir } from 'node:os';

/** Use deadlines and bounded output even for the CLI built from this checkout. */
const command = promisify(execFile);
const limits = { encoding: 'utf8', windowsHide: true, timeout: 30000, maxBuffer: 128 * 1024 };

/** Stop before loading a changed page or plan. For example, adding a second click needs review. */
function pinned(text, digest) {
  assert.equal(
    createHash('sha256').update(text).digest('hex'),
    digest,
    'Review the changed fixture',
  );
}

/** For example, --browser chrome on its own never grants screenshot permission. */
export function adapterBrowser(args) {
  const usage = 'Use --browser chrome, chromium or edge followed by --allow-screenshots';
  if (args.length !== 3 || args[2] !== '--allow-screenshots') throw new Error(usage);
  try {
    return parseBrowser(args.slice(0, 2));
  } catch (cause) {
    throw new Error(usage, { cause });
  }
}

/**
 * Start each case with the same receipt. For example, removing Tab access
 * leaves a working mouse button. The independent accessibility review uses
 * these exact pages before any interaction.
 */
export function receipts() {
  const clean = readFileSync(new URL('../fixtures/browser/receipt.html', import.meta.url), 'utf8');
  pinned(
    clean.replaceAll('\r\n', '\n'),
    'ae2113f0a5c382c94961c1c080327c5b24e719a77f21ad30ded9b9447a5cbd1a',
  );
  const pages = {
    clean,
    button: clean.replace('>Mark as ready</button>', '></button>'),
    field: clean.replace('</main>', '<input></main>'),
    language: clean.replace('<html lang="en">', '<html>'),
    contrast: clean.replace('#626e67', '#eeeeee'),
    keyboard: clean.replace('<button type=', '<button tabindex="-1" type='),
    color: clean.replaceAll('#21483b', '#912d31'),
    message: clean.replace("'Order ready'", "'Order delayed'"),
  };
  assert.equal(
    new Set(Object.values(pages)).size,
    Object.keys(pages).length,
    'Receipt fixture changed',
  );
  return pages;
}

/**
 * Derive a smaller check from the shared example. For example, an audit
 * neither clicks the button nor captures the screen. The approved server
 * supplies only the port. No action comes from a previous report.
 */
export function receiptPlan(port, mode, reference) {
  assert.ok(Number.isInteger(port) && port > 0 && port <= 65535);
  const plan = JSON.parse(
    readFileSync(
      new URL('../packages/contracts/examples/americano-visual.v1.4.json', import.meta.url),
    ),
  );
  pinned(JSON.stringify(plan), '1c63c5533126826f26ae52dd3fd9debcca25847e06469d7b64ab4703f6b32fbb');
  plan.target = 'http://127.0.0.1:' + port;
  const [task] = plan.tasks;
  if (mode === 'audit') delete task.steps;
  else delete task.audit;
  if (mode === 'pixels') {
    const runId = reference?.runId;
    const sha256 = reference?.results?.[0]?.visual?.sha256;
    assert.ok(
      typeof runId === 'string' &&
        /^[a-f0-9]{32}$/.test(runId) &&
        typeof sha256 === 'string' &&
        /^[a-f0-9]{64}$/.test(sha256),
      'A captured receipt is required',
    );
    task.visual = {
      mode: 'compare',
      baselineRun: runId,
      sha256,
      maxChangedPixels: 0,
    };
  } else if (mode !== 'capture') {
    assert.ok(mode === 'audit' || mode === 'text');
    delete task.visual;
  }
  return plan;
}

/**
 * Time a complete CLI process. A known mismatch exits 1. Unexpected failures,
 * including timeouts and missing browsers, must stop the comparison.
 */
async function measure(cli, dir, browser) {
  const results = [];
  /** Keep the result of each check, for example REVIEW, without private paths or child output. */
  async function run(args, exit = 0, label) {
    const start = performance.now();
    let output;
    try {
      output = await command(cli, [...args, '--json'], limits);
    } catch (error) {
      if (error.code !== exit || error.signal)
        throw new Error('Unexpected exit for ' + (label ?? args[0]), { cause: error });
      output = error;
    }
    const ms = Math.round((performance.now() - start) * 100) / 100;
    assert.equal(output.code ?? 0, exit, label);
    assert.equal(output.stderr, '');
    const data = JSON.parse(output.stdout);
    assert.equal(data.command, args[0]);
    if (label) {
      const row = data.report?.results[0];
      const result =
        data.security?.verdict ??
        data.result?.outcome ??
        row?.issues?.[0]?.code ??
        row?.code ??
        row?.outcome;
      results.push({
        check: label,
        result,
        ms,
        exit,
        auditMissing: data.security?.unchecked.includes('audit'),
        changedPixels: row?.visual?.changedPixels,
      });
    }
    return data;
  }

  // An inventory, advisory reports and a damaged summary have different meanings.
  const npm = JSON.parse(readFileSync(new URL('../fixtures/security/audit.json', import.meta.url)));
  const pnpm = JSON.parse(
    readFileSync(new URL('../fixtures/security/pnpm-summary.json', import.meta.url)),
  );
  for (const [label, input, exit, verdict] of [
    ['manifest', { dependencies: { 'synthetic-example': '1.0.0' } }, 0, 'CHECKED'],
    ['npm', npm, 3, 'REVIEW'],
    ['pnpm', pnpm, 3, 'REVIEW'],
    ['clear', { ...pnpm, affected: 0, ratings: [] }, 0, 'CHECKED'],
    ['inconsistent', { ...pnpm, affected: 0 }, 2, 'INCOMPLETE'],
  ]) {
    const file = label === 'manifest' ? 'package.json' : label + '.json';
    writeFileSync(join(dir, file), JSON.stringify(input), { flag: 'wx', mode: 0o600 });
    const flag = label === 'manifest' ? '--manifest' : '--audit';
    const { security } = await run(['security', '--root', dir, flag, file], exit, label);
    assert.equal(security.verdict, verdict);
    assert.equal(security.unchecked.includes('audit'), label === 'manifest');
    if (exit === 3) assert.equal(security.checks[0].severity, 'high');
  }

  const pages = receipts();
  let page = pages.clean;
  const server = createServer({ requestTimeout: 5000, headersTimeout: 5000 }, (req, res) => {
    if (
      req.method !== 'GET' ||
      req.url !== '/receipt' ||
      req.headers.host !== '127.0.0.1:' + server.address()?.port
    ) {
      res.writeHead(403).end();
      return;
    }
    res
      .writeHead(200, { 'Content-Type': 'text/html; charset=utf-8', 'Cache-Control': 'no-store' })
      .end(page);
  });
  server.maxConnections = 4;
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  try {
    const { port } = server.address();
    /** Approve only this fixed local task. For example, an audit has no clicks or screenshot grant. */
    async function visit(key, mode, expected, reference) {
      page = pages[key];
      const plan = receiptPlan(port, mode, reference);
      const file = mode + '-' + key + '.json';
      writeFileSync(join(dir, file), JSON.stringify(plan), { flag: 'wx', mode: 0o600 });
      const scope = ['--root', dir, '--plan', file];
      const { review } = await run(['plan', ...scope]);
      assert.deepEqual(review.plan, plan);
      const { report } = await run(
        [
          'test',
          ...scope,
          '--target',
          plan.target,
          '--approve',
          review.sha256,
          '--profile',
          'americano',
          '--browser',
          browser,
          ...(plan.tasks[0].visual ? ['--allow-screenshots', '--save'] : []),
        ],
        expected ? 1 : 0,
        mode + '/' + key,
      );
      assert.equal(report.results.length, 1);
      const [row] = report.results;
      assert.equal(row.code, expected);
      assert.equal(row.outcome, expected ? 'FAIL' : 'PASS');
      assert.equal(row.actualStatus, 200);
      return report;
    }
    for (const [key, issue] of [
      ['clean'],
      ['button', 'UNNAMED_BUTTON'],
      ['field', 'UNLABELED_FIELD'],
      ['language'],
      ['contrast'],
      ['keyboard'],
    ]) {
      const {
        results: [row],
      } = await visit(key, 'audit', issue ? 'DOM_ISSUES' : undefined);
      assert.deepEqual(row.issues ?? [], issue ? [{ code: issue, count: 1 }] : []);
    }
    // A 200 and correct text cannot detect a changed color. An earlier text
    // failure remains the primary result even if the image also changed.
    const baseline = await visit('clean', 'capture');
    for (const key of ['clean', 'color', 'message']) {
      page = pages[key];
      const { result } = await run(
        ['espresso', '--target', 'http://127.0.0.1:' + port, '--path', '/receipt'],
        0,
        'http/' + key,
      );
      assert.equal(result.outcome, 'PASS');
      assert.equal(result.actualStatus, 200);
      const failure = key === 'message' ? 'TEXT_MISMATCH' : undefined;
      await visit(key, 'text', failure);
      const compare = await visit(
        key,
        'pixels',
        failure ?? (key === 'color' ? 'VISUAL_MISMATCH' : undefined),
        baseline,
      );
      const pixels = compare.results[0].visual?.changedPixels;
      assert.ok(Number.isSafeInteger(pixels) && (key === 'clean' ? pixels === 0 : pixels > 0));
    }
    return results;
  } finally {
    const closed = once(server, 'close');
    server.close();
    server.closeAllConnections();
    await closed;
  }
}

/**
 * Build once without charging that time to a check. Remove the private folder
 * before printing results, even if a later check fails after saving a screenshot.
 */
async function main(args) {
  const browser = adapterBrowser(args);
  const dir = mkdtempSync(join(tmpdir(), 'brewqa-adapters-'));
  try {
    const cli = join(dir, process.platform === 'win32' ? 'brewqa.exe' : 'brewqa');
    await command('go', ['build', '-trimpath', '-o', cli, './cmd/brewqa'], {
      ...limits,
      cwd: fileURLToPath(new URL('../engine/', import.meta.url)),
      timeout: 180000,
    });
    const results = await measure(cli, dir, browser);
    // A passing HTTP check on a changed order still leaves the user-facing defect in place.
    const changesWithoutFindings = results
      .filter((row) => row.result === 'PASS' && !row.check.endsWith('/clean'))
      .map((row) => row.check);
    return {
      platform: process.platform,
      arch: process.arch,
      node: process.version,
      browser,
      changesWithoutFindings,
      results,
    };
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  try {
    const report = await main(process.argv.slice(2));
    console.info(JSON.stringify(report, null, 2));
  } catch (error) {
    // Build failures can include the local username, full paths and child output.
    const reason = /^(Unexpected exit for |Use --browser |Review the changed fixture)/.test(
      error.message,
    )
      ? error.message
      : 'Check the build tools, receipt fixture and browser.';
    console.error('Comparison incomplete.', reason);
    process.exitCode = 1;
  }
}
