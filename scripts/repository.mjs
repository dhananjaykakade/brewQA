/**
 * These checks keep the repository reproducible and its documentation navigable. For example, a
 * guide linking to a deleted file should fail before it reaches GitHub.
 *
 * @see https://eemeli.org/yaml/
 * @see https://pnpm.io/workspaces
 */

import { existsSync, readdirSync, readFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { parse } from 'yaml';
import { resolve } from 'node:path';

/** Read a tracked or proposed text file for inspection. */
const read = (file) => readFileSync(file, 'utf8');
/** Parse a JSON manifest so package details can be checked by field. */
const manifest = (file) => JSON.parse(read(file));
/** Confirm the root package is private and selects an exact package manager version. */
const root = manifest('package.json');
assert.ok(root.private && /^pnpm@\d+\.\d+\.\d+$/.test(root.packageManager));
/** Load the workspace settings that describe which projects are built together. */
const workspace = parse(read('pnpm-workspace.yaml'));
/** Read the locked dependency list and compare it with the packages in this checkout. */
const lock = parse(read('pnpm-lock.yaml'));
/**
 * Include the root and workspace package directories when checking for missing lockfile
 * entries.
 */
const packages = [
  '.',
  ...workspace.packages.flatMap((glob) => {
    const folder = glob.replace(/\/\*$/, '');
    return readdirSync(folder)
      .map((entry) => folder + '/' + entry)
      .filter((dir) => existsSync(dir + '/package.json'));
  }),
];
assert.deepEqual(Object.keys(lock.importers).sort(), packages.sort(), 'Regenerate pnpm-lock.yaml');
for (const dir of packages) {
  const pkg = manifest(dir + '/package.json');
  assert.ok(pkg.private, dir + ' must stay private during bootstrap');
  for (const group of ['dependencies', 'devDependencies']) {
    for (const [name, version] of Object.entries(pkg[group] ?? {})) {
      assert.match(version, /^(?:\d+\.\d+\.\d+|workspace:\*)$/, name + ' needs an exact version');
      assert.equal(
        lock.importers[dir][group][name].specifier,
        version,
        name + ' lockfile mismatch',
      );
    }
  }
}
for (const filename of readdirSync('.github/workflows')) {
  const workflow = parse(read('.github/workflows/' + filename));
  assert.deepEqual(workflow.permissions, { contents: 'read' });
  assert.ok(workflow.on.push.branches.includes('main'));
  for (const event of ['opened', 'synchronize', 'reopened', 'edited']) {
    assert.ok(workflow.on.pull_request?.types?.includes(event), 'Missing PR trigger ' + event);
  }
  for (const job of Object.values(workflow.jobs)) {
    for (const step of job.steps) {
      if (step.uses) assert.match(step.uses, /@[a-f0-9]{40}$/, 'Pin actions by full SHA');
    }
  }
}
parse(read('.github/dependabot.yml'));
/** Ask Git for the file list, including new files that have not been ignored. */
const index = execFileSync(
  'git',
  ['ls-files', '--cached', '--others', '--exclude-standard', '-z'],
  { encoding: 'utf8' },
);
/**
 * Keep a set of candidate repository files so required files and private source documents can
 * be checked.
 */
const files = new Set(index.split('\0').filter(Boolean));
for (const name of [
  'AGENTS.md',
  'README.md',
  'INSTRUCTIONS.md',
  'TODO.md',
  'CONTRIBUTING.md',
  'CHANGELOG.md',
  'SECURITY.md',
  '.husky/pre-commit',
  '.husky/pre-push',
  '.husky/commit-msg',
]) {
  assert.ok(files.has(name), 'Missing required file ' + name);
}
for (const file of files) {
  assert.ok(
    !/(^|\/)(BrewQA_Product_and_Technical_Blueprint\.docx|prompt\.md(?:\.txt)?)$/i.test(file),
    'Keep private source documents out of Git.',
  );
}
/**
 * Resolve the listed files to full paths so a link such as ../README.md can be checked from a
 * nested guide.
 */
const included = new Set(Array.from(files, (file) => resolve(file)));
for (const file of files) {
  if (file.endsWith('.md')) {
    for (const [, href] of read(file).matchAll(
      /\]\((?!https?:|mailto:|#)([^#)\s]+)(?:#[^)]*)?\)/g,
    )) {
      assert.ok(included.has(resolve(file, '..', href)), file + ' has a broken link to ' + href);
    }
  }
}
console.info('Checked lockfile, package pins, workflow permissions and relative links.');
