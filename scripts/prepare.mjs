/**
 * After a local installation, enable the Git checks through Husky and confirm the hook exists.
 * If another hook manager is already configured, stop before changing it. CI skips local setup.
 *
 * @see https://typicode.github.io/husky/
 * @see https://git-scm.com/docs/githooks
 */

import { execFileSync } from 'node:child_process';
import { existsSync } from 'node:fs';
import husky from 'husky';

if (!process.env.CI && existsSync('.git')) {
  const current = execFileSync('git', ['config', '--default', '', '--get', 'core.hooksPath'], {
    encoding: 'utf8',
  }).trim();
  if (current && current !== '.husky/_') {
    throw new Error('An existing hook manager is configured. Reconcile it before enabling Husky.');
  }
  const message = husky();
  if (message) throw new Error(message);
  const configured = execFileSync('git', ['config', '--local', '--get', 'core.hooksPath'], {
    encoding: 'utf8',
  }).trim();
  if (configured !== '.husky/_' || !existsSync('.husky/_/pre-commit')) {
    throw new Error(
      'Husky setup was not verified. Check write access to the local Git configuration.',
    );
  }
}
