/**
 * Git and the pull request workflow use these rules to catch a wrong branch or title early. For
 * example, a branch named docs/menu-guide still needs a properly worded title.
 *
 * @see https://www.conventionalcommits.org/en/v1.0.0/
 * @see https://git-scm.com/docs/githooks
 */

import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';

/** Read a specific piece of Git information, such as the current branch name. */
const runGit = (...args) => execFileSync('git', args, { encoding: 'utf8' }).trim();
/** Allow a known work prefix and a lowercase name, for example fix/missing-label. */
const branchPattern = /^(feat|fix|docs|refactor|test|chore)\/[a-z0-9]+(?:-[a-z0-9]+)*$/;
/** Recognize a Conventional Commit subject such as “docs(web): explain the menu example”. */
const subjectPattern = /^(feat|fix|docs|refactor|test|chore|ci|build)(\([a-z0-9./_-]+\))?!?: \S/;

/** Stop if the branch is outside the accepted pattern so changes can go through review. */
function verifyBranch(name) {
  if (!branchPattern.test(name)) {
    throw new Error('Use a work branch such as chore/bootstrap or feat/route-discovery.');
  }
}

/**
 * Check each outgoing branch and the working tree. Pushing directly to main or sending a
 * different unchecked commit is refused.
 */
function verifyPush() {
  verifyBranch(runGit('branch', '--show-current'));
  const head = runGit('rev-parse', 'HEAD');
  for (const line of readFileSync(0, 'utf8').trim().split(/\r?\n/).filter(Boolean)) {
    const [, oid, target] = line.split(' ');
    if (target === 'refs/heads/main') throw new Error('Use a pull request to update main.');
    if (/^0+$/.test(oid)) continue;
    if (!target.startsWith('refs/heads/'))
      throw new Error('Release refs require a separate release process.');
    verifyBranch(target.slice('refs/heads/'.length));
    if (oid !== head) throw new Error('Check out the branch being pushed to verify its contents.');
  }
  if (runGit('status', '--porcelain'))
    throw new Error('Commit or set aside local changes before pushing.');
}

switch (process.argv[2]) {
  case 'branch':
    verifyBranch(process.argv[3] ?? runGit('branch', '--show-current'));
    break;
  case 'message': {
    const [subject] = readFileSync(process.argv[3], 'utf8').split(/\r?\n/);
    if (!subjectPattern.test(subject))
      throw new Error('Use a Conventional Commit such as docs(engine): explain the plan format');
    break;
  }
  case 'push':
    verifyPush();
    break;
  default:
    throw new Error('Expected branch, message or push.');
}
