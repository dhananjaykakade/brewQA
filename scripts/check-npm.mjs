// Only run on artifacts built from trusted, reviewed sources. No registry access.
import {
  appendFileSync,
  copyFileSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  truncateSync,
  writeFileSync,
} from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { execFileSync, spawn, spawnSync } from 'node:child_process';
import { platformFor, targets } from '../packages/npm/platforms.mjs';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { createInterface } from 'node:readline';
import { createServer } from 'node:http';
import { fileURLToPath } from 'node:url';
import { once } from 'node:events';
import { tmpdir } from 'node:os';

const windows = process.platform === 'win32';
const host = platformFor(process.platform, process.arch);
const nodeBin = dirname(process.execPath);
const read = (path) => JSON.parse(readFileSync(path, 'utf8'));

// Invoke npm's JS entry point directly, including on Windows where npm.cmd
// would require a shell. Support npm bundled with Node and distro packages.
function npmCLI() {
  const locations = windows
    ? [join(nodeBin, 'node_modules'), join(process.env.ProgramFiles, 'nodejs/node_modules')]
    : [join(nodeBin, '../lib/node_modules'), '/usr/share/nodejs'];
  for (const dir of locations) {
    const file = join(dir, 'npm/bin/npm-cli.js');
    if (existsSync(file)) return file;
  }
  throw new Error('Install npm alongside Node.js to run the offline installation check.');
}

function verifyArtifacts(dir) {
  const names = readdirSync(dir);
  const launcher = names.find((name) => /^brewqa-\d+\.\d+\.\d+(-[\w.-]+)?\.tgz$/.test(name));
  assert.ok(launcher, 'Expected the versioned launcher tarball');
  const version = launcher.slice('brewqa-'.length, -4);
  const dev = 'brewqa-test-' + version + '.tgz';
  const expected = [launcher, dev];
  const checksums = {};
  const optional = {};
  for (const { name, platform, arch } of targets) {
    const base = 'brewqa-' + platform + '-' + arch + '-' + version;
    const file = base + (platform === 'win32' ? '.exe' : '');
    expected.push(file, base + '.tgz');
    optional[name] = version;
    checksums[name] = sha256(join(dir, file));
  }
  assert.deepEqual(names.sort(), [...expected, 'SHA256SUMS'].sort());
  const lines = expected.sort().map((file) => sha256(join(dir, file)) + '  ' + file + '\n');
  assert.equal(readFileSync(join(dir, 'SHA256SUMS'), 'utf8'), lines.join(''));
  const native = 'brewqa-' + host.platform + '-' + host.arch + '-' + version + '.tgz';
  return {
    version,
    launcher: join(dir, launcher),
    native: join(dir, native),
    dev: join(dir, dev),
    checksums,
    optional,
  };
}

function sha256(file) {
  return createHash('sha256').update(readFileSync(file)).digest('hex');
}

function project(cwd, scripts = {}) {
  mkdirSync(cwd);
  writeFileSync(
    join(cwd, 'package.json'),
    JSON.stringify({ name: 'fixture', private: true, scripts }),
  );
  const env = {
    HOME: cwd,
    USERPROFILE: cwd,
    APPDATA: cwd,
    LOCALAPPDATA: cwd,
    PATH: nodeBin,
    TMP: cwd,
    TEMP: cwd,
    TMPDIR: cwd,
    SystemRoot: process.env.SystemRoot,
    COMSPEC: process.env.COMSPEC,
  };
  function npm(command, ...args) {
    execFileSync(
      process.execPath,
      [
        npmCLI(),
        command,
        '--offline',
        '--no-audit',
        '--no-fund',
        '--ignore-scripts',
        '--no-update-notifier',
        '--cache',
        join(cwd, 'cache-' + command),
        '--userconfig',
        join(cwd, 'user.npmrc'),
        '--globalconfig',
        join(cwd, 'global.npmrc'),
        ...args,
      ],
      {
        cwd,
        env,
        windowsHide: true,
        timeout: 45000,
        stdio: ['ignore', command === 'test' ? 'inherit' : 'ignore', 'inherit'],
      },
    );
  }
  return { env, npm };
}

function checkDevPackage(root, files) {
  const cwd = join(root, 'consumer with spaces');
  const { env, npm } = project(cwd, { test: 'node --test consumer.mjs' });
  copyFileSync(files.dev, join(cwd, 'brewqa-test.tgz'));
  npm('install', '--save-dev', './brewqa-test.tgz');
  const manifest = read(join(cwd, 'package.json'));
  assert.deepEqual(manifest.devDependencies, { '@brewqa/test': 'file:brewqa-test.tgz' });
  assert.equal(manifest.dependencies, undefined);
  const lock = readFileSync(join(cwd, 'package-lock.json'), 'utf8');
  npm('ci');
  assert.equal(readFileSync(join(cwd, 'package-lock.json'), 'utf8'), lock);
  const dir = join(cwd, 'node_modules', '@brewqa', 'test');
  const pkg = read(join(dir, 'package.json'));
  assert.equal(pkg.name, '@brewqa/test');
  assert.equal(pkg.private, true);
  assert.equal(pkg.version, files.version);
  assert.ok(existsSync(join(cwd, 'node_modules', '.bin', windows ? 'brewqa.cmd' : 'brewqa')));
  for (const key of ['dependencies', 'optionalDependencies', 'scripts'])
    assert.equal(pkg[key], undefined);
  assert.deepEqual(pkg.brewqaChecksums, files.checksums);
  assert.deepEqual(
    readdirSync(dir).sort(),
    [...pkg.files.map((name) => name.replace(/\/$/, '')), 'package.json'].sort(),
  );
  assert.equal(readdirSync(join(dir, 'bin')).length, targets.length);
  for (const item of targets) {
    const file = item.platform + '-' + item.arch + (item.platform === 'win32' ? '.exe' : '');
    assert.equal(sha256(join(dir, 'bin', file)), files.checksums[item.name]);
  }
  for (const file of ['consumer.mjs', 'types.mts']) {
    copyFileSync(join(import.meta.dirname, '../packages/npm/fixtures', file), join(cwd, file));
  }
  const tsc = fileURLToPath(import.meta.resolve('typescript/bin/tsc'));
  execFileSync(
    process.execPath,
    [tsc, '--strict', '--noEmit', '--module', 'NodeNext', 'types.mts'],
    {
      cwd,
      env,
      timeout: 30000,
      windowsHide: true,
      stdio: 'inherit',
    },
  );
  // The consumer's PATH contains only Node. npm normally looks up sh via PATH.
  npm('test', ...(windows ? [] : ['--script-shell=/bin/sh']));
  npm('ci', '--omit=dev');
  assert.equal(existsSync(dir), false);
}

function install(root, files, omit) {
  const cwd = join(root, omit ? 'omitted' : 'clean install');
  const { env, npm } = project(cwd);
  npm(
    'install',
    '--no-save',
    '--no-package-lock',
    files.launcher,
    omit ? '--omit=optional' : files.native,
  );
  const modules = join(cwd, 'node_modules');
  const manifest = read(join(modules, 'brewqa', 'package.json'));
  assert.equal(manifest.private, true);
  assert.equal(manifest.scripts, undefined);
  assert.equal(manifest.version, files.version);
  assert.deepEqual(manifest.optionalDependencies, files.optional);
  assert.deepEqual(manifest.brewqaChecksums, files.checksums);
  assert.equal(existsSync(join(modules, host.name)), !omit);
  const shim = join(modules, '.bin', windows ? 'brewqa.cmd' : 'brewqa');
  assert.ok(existsSync(shim));
  const entry = windows ? join(modules, 'brewqa', 'launcher.mjs') : shim;
  const options = {
    cwd,
    env,
    windowsHide: true,
    timeout: 10000,
    killSignal: 'SIGKILL',
    encoding: 'utf8',
    maxBuffer: 256 * 1024,
  };
  function invoke(args, status, input) {
    const result = spawnSync(process.execPath, [entry, ...args], { ...options, input });
    assert.ifError(result.error);
    assert.equal(result.status, status, result.stderr);
    if (status === 0) assert.equal(result.stderr, '');
    return result;
  }
  if (omit) {
    const missing = invoke(['--version'], 2);
    assert.equal(missing.stdout, '');
    assert.match(missing.stderr, /Missing optional dependency/);
    return;
  }
  const binary = join(modules, host.name, 'bin', host.binary);
  assert.equal(sha256(binary), files.checksums[host.name]);
  const native = read(join(modules, host.name, 'package.json'));
  assert.equal(native.private, true);
  assert.equal(native.scripts, undefined);
  // Windows can keep a launched image locked after process exit. Check the
  // disposable installation before its first launch, then restore its bytes.
  const size = statSync(binary).size;
  appendFileSync(binary, 'changed');
  const corrupt = invoke(['--version'], 2);
  assert.equal(corrupt.stdout, '');
  assert.match(corrupt.stderr, /Checksum mismatch/);
  truncateSync(binary, size);
  // Exercise the actual installed command. Only fixed literals enter cmd.exe.
  const version = windows
    ? execFileSync(
        join(process.env.SystemRoot, 'System32/cmd.exe'),
        ['/d', '/c', 'node_modules\\.bin\\brewqa.cmd', '--version'],
        options,
      )
    : execFileSync(shim, ['--version'], options);
  assert.equal(version.trim(), 'brewqa ' + files.version);
  assert.equal(JSON.parse(invoke(['unknown', '--json'], 2).stdout).error, 'UNKNOWN_COMMAND');
  const app = join(cwd, 'test & sample');
  mkdirSync(app);
  writeFileSync(join(app, 'package.json'), '{"dependencies":{"vite":"7"}}');
  const discovery = invoke(['discover', '--root', app, '--json'], 0);
  assert.equal(JSON.parse(discovery.stdout).project.framework, 'Vite');
  const init = {
    jsonrpc: '2.0',
    id: 1,
    method: 'initialize',
    params: {
      protocolVersion: '2025-11-25',
      capabilities: {},
      clientInfo: { name: 'fixture', version: '1' },
    },
  };
  const request = JSON.stringify(init) + '\n';
  const reply = invoke(['mcp', '--root', app], 0, request);
  assert.equal(JSON.parse(reply.stdout).result.serverInfo.version, files.version);
  return { entry, options, app, request };
}

async function checkIdleMCP({ entry, options, app, request }) {
  const child = spawn(process.execPath, [entry, 'mcp', '--root', app], options);
  const lines = createInterface({ input: child.stdout });
  const exit = once(child, 'exit');
  child.stderr.resume();
  try {
    const reply = once(lines, 'line', { signal: AbortSignal.timeout(5000) });
    child.stdin.write(request);
    const [line] = await reply;
    assert.equal(JSON.parse(line).result.serverInfo.name, 'brewqa');
    // The client still owns an open pipe. EOF must not be needed to exit.
    assert.ok(child.kill('SIGTERM'));
    assert.deepEqual(await exit, [0, null]);
  } finally {
    child.stdin.end();
    lines.close();
    await exit;
  }
}

// Signal the launcher only after a real, in-flight loopback request. Distinguish
// cancellation by the Go process from a timeout or killing the wrapper alone.
async function checkHTTP({ entry, options }, signal) {
  const server = createServer();
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  try {
    const origin = 'http://127.0.0.1:' + server.address().port;
    const child = spawn(
      process.execPath,
      [entry, 'espresso', '--target', origin, '--json'],
      options,
    );
    let stdout = '';
    child.stdout.on('data', (chunk) => {
      if (stdout.length + chunk.length > options.maxBuffer) child.kill('SIGKILL');
      else stdout += chunk;
    });
    child.stderr.resume();
    server.once('request', (_request, response) => {
      if (signal) child.kill(signal);
      else response.writeHead(404).end();
    });
    assert.deepEqual(await once(child, 'close'), [signal ? 2 : 1, null]);
    const { result } = JSON.parse(stdout);
    if (signal) assert.equal(result.code, 'CANCELLED');
    else assert.equal(result.actualStatus, 404);
  } finally {
    server.close();
    server.closeAllConnections();
  }
}

const args = process.argv.slice(2);
if (args.length && (args.length !== 2 || args[0] !== '--from'))
  throw new Error('Expected --from TRUSTED_BUILD_DIRECTORY');
const temp = mkdtempSync(join(tmpdir(), 'brewqa-npm-'));
try {
  const dir = args.length ? resolve(args[1]) : join(temp, 'artifacts');
  if (!args.length) {
    execFileSync('go', ['-C', 'engine', 'run', './cmd/pack', '--out', dir], {
      timeout: 660000,
      windowsHide: true,
      stdio: ['ignore', 'ignore', 'inherit'],
    });
  }
  const files = verifyArtifacts(dir);
  checkDevPackage(temp, files);
  install(temp, files, true);
  const installed = install(temp, files, false);
  await checkHTTP(installed);
  if (!windows) {
    for (const signal of ['SIGINT', 'SIGTERM', 'SIGHUP']) await checkHTTP(installed, signal);
    await checkIdleMCP(installed);
    console.info(
      'Verified POSIX interrupt, termination and hangup during live checks and idle MCP shutdown.',
    );
  } else console.info('Windows uses signal relay tests. Live POSIX checks require Linux or macOS.');
  console.info(
    'Verified 14 SHA-256 digests, offline dev install and npm ci, TypeScript, missing optional package, CLI, MCP, exit codes and tamper rejection on',
    host.name,
    files.version,
  );
} finally {
  rmSync(temp, { recursive: true, force: true, maxRetries: 3 });
}
