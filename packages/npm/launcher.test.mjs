/**
 * These tests imitate a local installation so a wrong package, changed file or missing
 * permission can be caught before the runner launches.
 *
 * @see https://nodejs.org/api/
 */

import {
  copyFileSync,
  mkdirSync,
  mkdtempSync,
  realpathSync,
  renameSync,
  rmSync,
  symlinkSync,
  writeFileSync,
} from 'node:fs';
import { expectPlan, expectRetest, expectStatus } from './assertions.mjs';
import { platformFor, targets } from './platforms.mjs';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { EventEmitter } from 'node:events';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';
import { relay } from './launcher.mjs';
import { spawnSync } from 'node:child_process';
import { test } from 'node:test';
import { tmpdir } from 'node:os';

/**
 * Try incomplete or unsafe arguments before a program is installed. The caller should see the
 * option problem first.
 */
test('assertion inputs require explicit scope before trying to start any executable', async () => {
  const target = 'http://127.0.0.1:3000';
  for (const input of [
    undefined,
    null,
    [],
    {},
    { target, method: 'POST' },
    { target, path: '/x\0' },
    { target, expectedStatus: 199 },
    { target, expectedStatus: 600 },
    { target, expectedStatus: '200' },
    { target, signal: {} },
  ])
    await assert.rejects(expectStatus(input), TypeError);

  const scope = { target, root: '.', plan: 'checks.json', approve: 'a'.repeat(64) };
  for (const change of [
    { root: '' },
    { plan: undefined },
    { approve: 'a'.repeat(63) },
    { profile: 'unknown' },
    { browser: 'chrome' },
    { profile: 'americano', browser: 'custom' },
    { save: 1 },
    { allowScreenshots: true },
    { save: true, allowScreenshots: true },
    { allowBuild: true },
    { allowAuth: true },
    { allowStart: true },
    { only: ['home'] },
  ])
    await assert.rejects(expectPlan({ ...scope, ...change }), TypeError);
  await assert.rejects(expectPlan(Object.create(scope)), TypeError);

  const retest = { ...scope, run: 'b'.repeat(32), only: ['home'] };
  for (const change of [
    { run: '' },
    { run: 'other' },
    { only: [] },
    { only: 'home' },
    { only: ['--save'] },
    { only: Array(17).fill('home') },
  ])
    await assert.rejects(expectRetest({ ...retest, ...change }), TypeError);
});

/**
 * Check the six supported combinations. For example, a Windows x64 computer needs the Windows
 * x64 program.
 */
test('only six exact platform and architecture pairs select a binary', () => {
  assert.equal(targets.length, 6);
  for (const platform of ['linux', 'darwin', 'win32']) {
    for (const arch of ['x64', 'arm64']) {
      assert.deepEqual(platformFor(platform, arch), {
        platform,
        arch,
        name: '@brewqa/' + platform + '-' + arch,
        binary: platform === 'win32' ? 'brewqa.exe' : 'brewqa',
      });
    }
  }
  for (const pair of [
    ['windows', 'x64'],
    ['linux', 'amd64'],
    ['../other', 'arm64'],
  ]) {
    assert.throws(() => platformFor(...pair), /Unsupported platform/);
  }
});

/**
 * Vary the installed package details and file contents to make sure only a matching, unchanged
 * binary is selected.
 */
test('only the declared, matching platform package and reviewed bytes are eligible', async (t) => {
  const temp = realpathSync(mkdtempSync(join(tmpdir(), 'brewqa-private-fixture-')));
  t.after(() => rmSync(temp, { recursive: true, force: true }));
  const { platform, arch, name, binary } = platformFor(process.platform, process.arch);
  const modules = join(temp, 'node_modules');
  const owner = join(modules, 'brewqa');
  const dependency = join(modules, name);
  const executable = join(dependency, 'bin', binary);
  const version = '0.1.0-dev';
  const content = 'native fixture';
  const digest = createHash('sha256').update(content).digest('hex');
  const launcher = {
    name: 'brewqa',
    version,
    optionalDependencies: { [name]: version },
    brewqaChecksums: { [name]: digest },
  };
  const pkg = { name, version, os: [platform], cpu: [arch] };
  /**
   * Write a small test manifest in the temporary installation so each case can change a single
   * detail.
   */
  const write = (dir, data) => writeFileSync(join(dir, 'package.json'), JSON.stringify(data));
  mkdirSync(owner, { recursive: true });
  for (const file of ['launcher.mjs', 'binary.mjs', 'platforms.mjs']) {
    copyFileSync(join(import.meta.dirname, file), join(owner, file));
  }
  write(owner, launcher);
  const entry = join(owner, 'launcher.mjs');
  const { verifiedBinary } = await import(pathToFileURL(join(owner, 'binary.mjs')));
  assert.throws(verifiedBinary, /Missing optional dependency/);
  mkdirSync(join(dependency, 'bin'), { recursive: true });
  write(dependency, pkg);
  assert.throws(verifiedBinary, /Missing or invalid executable/);
  writeFileSync(executable, content);
  assert.equal(verifiedBinary(), executable);

  for (const change of [
    { name: 'other' },
    { version: 'latest' },
    { optionalDependencies: { [name]: '^' + version } },
    { brewqaChecksums: {} },
    { brewqaChecksums: { [name]: digest.toUpperCase() } },
  ]) {
    write(owner, { ...launcher, ...change });
    assert.throws(verifiedBinary, /Invalid launcher metadata/);
  }
  write(owner, launcher);
  for (const change of [
    { name: 'other' },
    { version: '0.1.0' },
    { os: [platform, 'other'] },
    { cpu: [arch === 'x64' ? 'arm64' : 'x64'] },
    { os: platform },
    { cpu: arch },
  ]) {
    write(dependency, { ...pkg, ...change });
    assert.throws(verifiedBinary, /Incompatible platform package/);
  }
  write(dependency, pkg);
  writeFileSync(executable, 'private modified content');
  assert.throws(verifiedBinary, /Checksum mismatch/);
  const shim = join(temp, 'brewqa');
  if (platform !== 'win32') symlinkSync(entry, shim);
  const run = spawnSync(process.execPath, [platform === 'win32' ? entry : shim, 'private-input'], {
    encoding: 'utf8',
    timeout: 5000,
    windowsHide: true,
  });
  assert.equal(run.status, 2);
  assert.equal(run.stdout, '');
  assert.match(run.stderr, /^BrewQA: Checksum mismatch/);
  assert.doesNotMatch(run.stderr, /private/);

  // Even a matching file outside the package must not be reached through bin.
  const other = join(temp, 'other');
  renameSync(join(dependency, 'bin'), other);
  writeFileSync(join(other, binary), content);
  symlinkSync(other, join(dependency, 'bin'), platform === 'win32' ? 'junction' : 'dir');
  assert.throws(verifiedBinary, /Missing or invalid executable/);
});

/** Check that a stop request reaches the child and its exit status reaches the caller. */
test('forward signals while the child runs and preserve native exits', async () => {
  const parent = new EventEmitter();
  const child = new EventEmitter();
  parent.platform = 'linux';
  parent.pid = 123;
  const received = [];
  child.kill = (signal) => received.push(signal);
  const result = relay(child, parent);
  for (const signal of ['SIGINT', 'SIGTERM', 'SIGHUP']) parent.emit(signal, signal);
  child.emit('exit', 3, null);
  await result;
  assert.deepEqual(received, ['SIGINT', 'SIGTERM', 'SIGHUP']);
  assert.equal(parent.exitCode, 3);
  assert.deepEqual(parent.eventNames(), []);

  parent.kill = (pid, signal) => {
    assert.deepEqual(parent.eventNames(), []);
    assert.equal(pid, parent.pid);
    received.push(signal);
  };
  const terminated = relay(child, parent);
  child.emit('exit', null, 'SIGTERM');
  await terminated;
  assert.equal(received.at(-1), 'SIGTERM');
  assert.equal(parent.exitCode, 143);

  parent.platform = 'win32';
  const interrupted = relay(child, parent);
  child.emit('exit', null, 'SIGINT');
  await interrupted;
  assert.equal(parent.exitCode, 130);
  assert.equal(received.at(-1), 'SIGTERM');

  const failed = relay(child, parent);
  child.emit('error', new Error('spawn failed'));
  await assert.rejects(failed, /spawn failed/);
  assert.deepEqual(parent.eventNames(), []);
});
