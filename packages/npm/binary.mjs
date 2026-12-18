/**
 * The launcher locates the installed program for this computer and checks its fingerprint
 * before use. If the bytes changed after installation, the check stops here.
 *
 * @see https://nodejs.org/api/
 */

import { dirname, join } from 'node:path';
import { lstatSync, readFileSync } from 'node:fs';
import { createHash } from 'node:crypto';
import { fileURLToPath } from 'node:url';
import { platformFor } from './platforms.mjs';

/** Read a regular file within a size limit. A symbolic link must not substitute another file. */
function readFile(path, limit) {
  const info = lstatSync(path);
  if (!info.isFile() || !info.size || info.size > limit) throw new Error('Invalid file');
  return readFileSync(path);
}

/**
 * Load package information from a bounded JSON file and give an installation error if it cannot
 * be read.
 */
function manifest(file, message) {
  try {
    return JSON.parse(readFile(file, 64 * 1024).toString('utf8'));
  } catch {
    throw new Error(message);
  }
}

/**
 * Find the correct platform program in the bundled test package or a matching optional
 * dependency. A different package version is rejected.
 */
export function verifiedBinary() {
  const { platform, arch, name, binary } = platformFor(process.platform, process.arch);
  const invalid = 'Invalid launcher metadata. Reinstall the verified BrewQA package.';
  const launcher = manifest(join(import.meta.dirname, 'package.json'), invalid);
  const version = launcher?.version;
  const digest = launcher?.brewqaChecksums?.[name];
  if (
    !['brewqa', '@brewqa/test'].includes(launcher?.name) ||
    typeof version !== 'string' ||
    !/^\d+\.\d+\.\d+(?:-[a-zA-Z0-9-]+(?:\.[a-zA-Z0-9-]+)*)?$/.test(version) ||
    typeof digest !== 'string' ||
    !/^[a-f0-9]{64}$/.test(digest)
  ) {
    throw new Error(invalid);
  }
  if (launcher.name === '@brewqa/test') {
    const file = platform + '-' + arch + (platform === 'win32' ? '.exe' : '');
    return verify(join(import.meta.dirname, 'bin'), file, digest, launcher.name);
  }
  if (launcher.optionalDependencies?.[name] !== version) throw new Error(invalid);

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

  return verify(join(dirname(file), 'bin'), binary, digest, name);
}

/**
 * Compare the file's SHA-256 fingerprint with the one in the launcher package before returning
 * a path.
 */
function verify(dir, binary, digest, name) {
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
