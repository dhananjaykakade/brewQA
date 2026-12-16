#!/usr/bin/env node
import { dirname, isAbsolute, join } from 'node:path';
import { lstatSync, readFileSync, realpathSync } from 'node:fs';
import { constants } from 'node:os';
import { createHash } from 'node:crypto';
import { fileURLToPath } from 'node:url';
import { once } from 'node:events';
import { platformFor } from './platforms.mjs';
import { spawn } from 'node:child_process';

function readFile(path, limit) {
  const info = lstatSync(path);
  if (!info.isFile() || !info.size || info.size > limit) throw new Error('Invalid file');
  return readFileSync(path);
}

function manifest(file, message) {
  try {
    return JSON.parse(readFile(file, 64 * 1024).toString('utf8'));
  } catch {
    throw new Error(message);
  }
}

export function verifiedBinary() {
  const { platform, arch, name, binary } = platformFor(process.platform, process.arch);
  const invalid = 'Invalid launcher metadata. Reinstall the verified BrewQA package.';
  const launcher = manifest(join(import.meta.dirname, 'package.json'), invalid);
  const version = launcher?.version;
  const digest = launcher?.brewqaChecksums?.[name];
  if (
    launcher?.name !== 'brewqa' ||
    typeof version !== 'string' ||
    !/^\d+\.\d+\.\d+(?:-[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*)?$/.test(version) ||
    launcher.optionalDependencies?.[name] !== version ||
    typeof digest !== 'string' ||
    !/^[a-f0-9]{64}$/.test(digest)
  ) {
    throw new Error(invalid);
  }

  // Resolve relative to this installed launcher, never from the app or PATH.
  let file;
  try {
    file = fileURLToPath(import.meta.resolve(name + '/package.json'));
  } catch {
    throw new Error(`Missing optional dependency ${name}. Reinstall with optional dependencies.`);
  }
  const mismatch = `Incompatible platform package. Reinstall ${name} at the exact launcher version.`;
  const pkg = manifest(file, mismatch);
  if (
    pkg?.name !== name ||
    pkg.version !== version ||
    !Array.isArray(pkg.os) ||
    pkg.os.length !== 1 ||
    pkg.os[0] !== platform ||
    !Array.isArray(pkg.cpu) ||
    pkg.cpu.length !== 1 ||
    pkg.cpu[0] !== arch
  ) {
    throw new Error(mismatch);
  }

  const dir = join(dirname(file), 'bin');
  const executable = join(dir, binary);
  let actual;
  try {
    if (!lstatSync(dir).isDirectory()) throw new Error('Invalid directory');
    actual = createHash('sha256')
      .update(readFile(executable, 128 * 1024 * 1024))
      .digest('hex');
  } catch {
    throw new Error(`Missing or invalid executable. Reinstall ${name}.`);
  }
  if (actual !== digest) {
    throw new Error(`Checksum mismatch. Reinstall ${name} from a trusted source.`);
  }
  return executable;
}

export async function relay(child, parent = process) {
  const signals = ['SIGINT', 'SIGTERM', 'SIGHUP'];
  const forward = (signal) => child.kill(signal);
  for (const signal of signals) parent.on(signal, forward);
  const [code, signal] = await once(child, 'exit').finally(() => {
    for (const signal of signals) parent.off(signal, forward);
  });
  // Let the OS convey signal termination to the caller after detaching our handlers.
  parent.exitCode = signal ? 128 + constants.signals[signal] : code;
  if (signal && parent.platform !== 'win32') parent.kill(parent.pid, signal);
}

// npm may invoke a symlink in .bin. Module imports must never start the runner.
if (isAbsolute(process.argv[1] ?? '') && realpathSync(process.argv[1]) === import.meta.filename) {
  let executable;
  try {
    executable = verifiedBinary();
  } catch (error) {
    console.error('BrewQA: ' + error.message);
    process.exitCode = 2;
  }
  if (executable) {
    try {
      await relay(spawn(executable, process.argv.slice(2), { stdio: 'inherit', shell: false }));
    } catch {
      console.error('BrewQA: Could not start the executable. Check installation and permissions.');
      process.exitCode = 2;
    }
  }
}
