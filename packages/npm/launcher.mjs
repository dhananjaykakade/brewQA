#!/usr/bin/env node
/**
 * This command passes arguments to the checked native BrewQA program. Importing the module
 * alone leaves the program stopped.
 *
 * @see https://nodejs.org/api/
 */

import { constants } from 'node:os';
import { isAbsolute } from 'node:path';
import { once } from 'node:events';
import { realpathSync } from 'node:fs';
import { spawn } from 'node:child_process';
import { verifiedBinary } from './binary.mjs';

/**
 * Forward stop requests while the child runs, then pass its exit result back to the calling
 * terminal.
 */
export async function relay(child, parent = process) {
  const signals = ['SIGINT', 'SIGTERM', 'SIGHUP'];
  /**
   * Send a signal such as Ctrl+C to the running child and remove the listener when the child
   * exits.
   */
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
