/**
 * These tests use throwaway files to check the same boundaries as the real project runs. A
 * changed form or a request for an unrelated file must stop the check.
 *
 * @see https://nodejs.org/api/test.html
 */

import { checkOrder, main, previewServer, verifyResults } from './run.mjs';
import { formMarkup, planFor, prepare } from './snapshots.mjs';
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { join } from 'node:path';
import { pnpmAudit } from './pnpm-audit.mjs';
import { request } from 'node:http';
import { spawnSync } from 'node:child_process';
import { summarizeQueries } from './query-evidence.mjs';
import test from 'node:test';
import { tmpdir } from 'node:os';

/** Two different IDs can share one database statement. Only the counts should survive. */
test('counts observed bindings without retaining test values or SQL', () => {
  const samples = ['cedar', 'maple'].map((input) => ({
    input,
    text: 'select $2::text',
    params: ['fixture', input],
  }));
  assert.deepEqual(summarizeQueries(samples), {
    samples: 2,
    distinctInputs: 2,
    boundSamples: 2,
    distinctTemplates: 1,
    literalOccurrences: 0,
  });
  samples[0].text = 'select $20, cedar';
  const partial = summarizeQueries(samples);
  assert.equal(partial.boundSamples, 1);
  assert.equal(partial.literalOccurrences, 1);
  assert.equal(partial.distinctTemplates, 2);
  assert.equal(summarizeQueries([samples[1], samples[1]]).distinctInputs, 1);
  for (const bad of [
    [],
    [samples[1]],
    [null, null],
    [samples[1], { ...samples[0], params: null }],
  ]) {
    assert.throws(() => summarizeQueries(bad), /observation/);
  }
});

/**
 * Make a separate folder for one test and arrange its removal even if an assertion fails. Two
 * tests can each have their own app/page.tsx.
 */
function workspace(t) {
  const root = mkdtempSync(join(tmpdir(), 'brewqa-snapshot-'));
  t.after(() => rmSync(root, { recursive: true, force: true, maxRetries: 3 }));
  return root;
}

/** Invent one matching package and one or more advisory groups, without running any software. */
function dependency(version, scores = []) {
  const row = { package: { name: '@example/private-input', version, ecosystem: 'npm' } };
  if (scores.length) {
    row.vulnerabilities = scores.map((_, i) => ({ id: 'sample-' + i }));
    row.groups = scores.map((score, i) => ({ ids: ['sample-' + i], max_severity: score }));
  }
  return row;
}

/** Make a version 9 lockfile and one OSV result. For example, two versions of the same name are distinct. */
function auditFiles(root, rows) {
  const packages = Object.fromEntries(
    rows.map((row) => [row.package.name + '@' + row.package.version, {}]),
  );
  writeFileSync(join(root, 'pnpm-lock.yaml'), JSON.stringify({ lockfileVersion: '9.0', packages }));
  const report = {
    results: [
      { source: { type: 'lockfile', path: 'private-input/pnpm-lock.yaml' }, packages: rows },
    ],
  };
  writeFileSync(join(root, 'osv.json'), JSON.stringify(report));
  return report;
}

/** The highest rating wins for each version, even with multiple advisory identifiers. */
test('matches the full pnpm inventory and emits ratings without names', (t) => {
  const root = workspace(t);
  auditFiles(root, [dependency('1.0.0')]);
  assert.deepEqual(pnpmAudit(root), { pnpmAuditVersion: 1, packages: 1, affected: 0, ratings: [] });
  auditFiles(root, [
    dependency('1.0.0', ['2.5', '9.0']),
    dependency('1.1.0', ['7.0']),
    dependency('1.2.0', ['4.0']),
    dependency('1.3.0', ['3.9']),
    dependency('1.4.0', ['']),
    dependency('1.5.0', ['0.0']),
    dependency('2.0.0'),
  ]);
  assert.deepEqual(pnpmAudit(root), {
    pnpmAuditVersion: 1,
    packages: 7,
    affected: 6,
    ratings: ['critical', 'high', 'info', 'low', 'moderate', 'unrated'],
  });
});

/** A filtered report, a changed version or an unaccounted warning must never look clean. */
test('rejects partial, conflicting and malformed advisory evidence', (t) => {
  const root = workspace(t);
  for (const mutate of [
    (r) => r.results.push(r.results[0]),
    (r) => {
      r.error = 'private-input';
    },
    (r) => {
      r.results[0].source.type = 'other';
    },
    (r) => {
      r.results[0].packages[0].package.ecosystem = 'other';
    },
    (r) => {
      r.results[0].packages[1].package.version = '1.0.0';
    },
    (r) => {
      r.results[0].packages[0].package.version = '5.0.0';
    },
    (r) => r.results[0].packages.pop(),
    (r) => {
      delete r.results[0].packages[0].groups;
    },
    (r) => {
      r.results[0].packages[0].groups[0].ids = ['other'];
    },
    (r) => {
      r.results[0].packages[0].groups[0].max_severity = '10.1';
    },
    (r) => {
      r.results[0].packages[0].groups[0].max_severity = null;
    },
    (r) => {
      r.results[0].packages[0].vulnerabilities.push({ id: 'missing' });
    },
  ]) {
    const report = auditFiles(root, [dependency('1.0.0', ['5.1']), dependency('1.1.0')]);
    mutate(report);
    writeFileSync(join(root, 'osv.json'), JSON.stringify(report));
    assert.throws(() => pnpmAudit(root));
  }
  const report = auditFiles(root, [dependency('1.0.0')]);
  writeFileSync(
    join(root, 'osv.json'),
    JSON.stringify(report).replace('"results":', '"results":[],"results":'),
  );
  assert.throws(() => pnpmAudit(root));
  writeFileSync(join(root, 'pnpm-lock.yaml'), 'lockfileVersion: "8.0"');
  assert.throws(() => pnpmAudit(root), /INVALID_LOCKFILE/);
});

/** A malformed file can contain private text, so the command must print only safe messages. */
test('pnpm summary command keeps errors private and never follows extra file arguments', (t) => {
  const root = workspace(t);
  const tool = new URL('pnpm-audit.mjs', import.meta.url);
  const run = (...args) =>
    spawnSync(process.execPath, [fileURLToPath(tool), ...args], {
      encoding: 'utf8',
      timeout: 15000,
    });
  auditFiles(root, [dependency('1.0.0', ['8.3'])]);
  const pass = run('--root', root);
  assert.equal(pass.status, 0);
  assert.deepEqual(JSON.parse(pass.stdout), {
    pnpmAuditVersion: 1,
    packages: 1,
    affected: 1,
    ratings: ['high'],
  });
  writeFileSync(join(root, 'osv.json'), '{"private-input":');
  for (const args of [
    ['--root', root],
    ['--root', root, 'private-input'],
    ['--root', 'relative'],
  ]) {
    const invalid = run(...args);
    assert.equal(invalid.status, 2);
    assert.equal(invalid.stdout, '');
    assert.doesNotMatch(invalid.stderr, /private-input|brewqa-snapshot/);
  }
});

/**
 * Describe a one-field Next.js example expected to contain one required control. Individual
 * tests change one option at a time.
 */
const options = {
  profile: 'form',
  browser: 'chrome',
  source: 'app/page.tsx',
  fields: '1',
  required: '1',
};
/**
 * Provide a pretend email field with a label and a default value. Its private-looking strings
 * must disappear from the reconstructed page.
 */
const form =
  '<form><label htmlFor="private-id">Private name</label><input id="private-id" type="email" name="private-key" required defaultValue="private-input" /></form>';

/**
 * Check that a label still points to the correct input after removing its text. A field
 * that appears only after an answer needs a separate check in a running browser.
 */
test('static form projection preserves relationships without text, handlers or values', () => {
  const html = formMarkup('throw new Error("do not execute"); const UI=()=>' + form);
  assert.equal(
    formMarkup('<form><input required={true} disabled={false}/></form>'),
    '<form><input required></form>',
  );
  assert.equal(
    html,
    '<form><label for="field-1">x</label><input id="field-1" type="email" required></form>',
  );
  assert.doesNotMatch(
    formMarkup(
      '<form onSubmit={send}><textarea>private-input</textarea><select><option value="private-input">private-input</option></select></form>',
    ),
    /private|send/,
  );
  for (const input of [
    '<input/>',
    '<><form></form><form></form></>',
    '<form>{show && <input/>}</form>',
    '<form><input {...props}/></form>',
    '<form><input required={flag}/></form>',
    '<form><div hidden><input/></div></form>',
    '<form><CustomInput/></form>',
    '<form><input type="private-input"/></form>',
    '<form><input></form>',
  ])
    assert.throws(() => formMarkup(input));
});

/**
 * Keep the expected result independent of the supplied page. A different heading must still be
 * checked against the original wording.
 */
test('landing and editor profiles pin independent assertions and fail on changed markup', (t) => {
  const root = workspace(t);
  const settings = { root, profile: 'invoice', browser: 'chrome' };
  const app = join(root, '.next', 'server', 'app');
  mkdirSync(app, { recursive: true });
  const home = join(app, 'index.html');
  writeFileSync(
    home,
    '<h1 id="landing-title">Different <em>heading</em></h1><label class="invoice-motion-control"><input type="checkbox"/> Pause</label><script>private()</script>',
  );
  const { suite } = prepare(settings);
  assert.doesNotMatch(suite.page, /script|private/);
  assert.equal(suite.cases[0].steps[0].value, 'Turn your work into an invoice.');
  writeFileSync(home, '<h1>Missing checkbox</h1>');
  assert.throws(() => prepare(settings), /INVOICE_MARKUP_CHANGED/);
  const options = { ...settings, profile: 'editor', bundle: root };
  const source = join(root, 'invoice-editor.js');
  writeFileSync(source, 'throw new Error("kept offline")');
  const editor = prepare(options);
  const { tasks } = planFor(editor.suite, 'http://127.0.0.1:4173');
  assert.deepEqual(
    tasks.map((t) => t.id),
    ['initial', 'added', 'removed', 'control'],
  );
  assert.equal(tasks[2].steps.at(-1).action, 'expectValue');
  assert.equal(planFor(editor.suite, 'loopback').schemaVersion, '1.5');
  assert.deepEqual(
    editor.suite.cases[0].checkpoints.map(([, visible]) => visible),
    [26, 33, 37, 30, 26],
  );
  assert.equal(
    tasks.some((t) => t.steps.some((s) => s.action === 'submit')),
    false,
  );
  writeFileSync(source, 'changed()');
  assert.notEqual(prepare(options).digest, editor.digest);
});

/**
 * Verify the real editor workflow's approved sequence without loading the app.
 * A wrong discount should stop the visit before the final confirmation.
 */
test('the invoice workflow checks the starting total, the new amount and an immediate error', (t) => {
  const root = workspace(t);
  writeFileSync(join(root, 'invoice-editor.js'), 'throw new Error("preview must not run this")');
  const settings = { root, bundle: root, profile: 'invoice-workflow', browser: 'chrome' };
  const { suite, digest } = prepare(settings);
  const plan = planFor(suite, 'http://127.0.0.1:4173');
  assert.equal(plan.schemaVersion, '1.7');
  assert.ok(
    plan.tasks.every(
      (task) =>
        task.audit &&
        task.errorTestId === 'discount-error' &&
        !task.ruleCase &&
        !task.steps.some((step) => step.action === 'submit'),
    ),
  );
  assert.deepEqual(
    plan.tasks[0].steps.filter((s) => s.action === 'expectText').map((s) => s.value),
    ['Add line item', 'USD 40.00', 'USD 36.00'],
  );
  assert.equal(plan.tasks[1].steps[8].value, '100.01');
  assert.equal(suite.negative.failedStep, 9);
  assert.deepEqual(suite.negative.workflow, { checkpoints: [1, 8, 10], matched: 2 });
  assert.notEqual(digest, prepare({ ...settings, profile: 'discount' }).digest);
});

/**
 * Preview the student exercise without running the script. Reviewing its exact fingerprint
 * still leaves the local Submit action locked until the reviewer grants it separately.
 */
test('student validation needs its own consent and never fills the password', async (t) => {
  const root = workspace(t);
  const settings = { root, bundle: root, profile: 'student', browser: 'chrome' };
  assert.throws(() => prepare({ ...settings, bundle: undefined }), /EXPLICIT_ROOT_REQUIRED/);
  const asset = join(root, 'evolve-student.js');
  writeFileSync(asset, 'throw new Error("do not execute")');
  const { suite, digest } = prepare(settings);
  const plan = planFor(suite, 'loopback');
  assert.equal(plan.schemaVersion, '1.5');
  assert.deepEqual(
    plan.tasks.map((t) => t.id),
    ['empty', 'malformed', 'corrected', 'control'],
  );
  assert.deepEqual(
    suite.cases.map((c) => c.invalid),
    [3, 2, 1],
  );
  for (const { steps } of plan.tasks) {
    assert.equal(steps.filter((s) => s.action === 'submit').length, 1);
    assert.ok(steps.length <= 12);
    assert.ok(
      steps
        .filter((s) => s.testId === 'password')
        .every((s) => s.action === 'expectValidity' && s.value === 'invalid'),
    );
  }
  const args = Object.entries({ ...settings, approve: digest }).flatMap(([key, value]) => [
    '--' + key,
    value,
  ]);
  await assert.rejects(main(args), /SUBMIT_APPROVAL_REQUIRED/);
  await assert.rejects(main([...args, '--allow-submit', '--allow-submit']), /DUPLICATE_ARGUMENT/);
  writeFileSync(asset, 'changed()');
  await assert.rejects(main([...args, '--allow-submit']), /APPROVAL_MISMATCH/);
});

/**
 * Review exact examples offline. Neither the uploaded component nor its form
 * handler may run while the owner is still deciding what to approve.
 */
test('rule profiles bind amount, rejection reason, limits and separate submission permission', async (t) => {
  const root = workspace(t);
  const config = { root, bundle: root, browser: 'chrome' };
  for (const file of ['invoice-editor.js', 'evolve-student.js'])
    writeFileSync(join(root, file), 'throw new Error("preview must stay offline")');
  const invoice = prepare({ ...config, profile: 'discount' });
  const name = prepare({ ...config, profile: 'name' });
  for (const { suite } of [invoice, name]) {
    const plan = planFor(suite, 'loopback');
    assert.equal(plan.schemaVersion, '1.6');
    assert.deepEqual(
      plan.tasks.map((row) => row.ruleCase),
      ['valid', 'invalid', 'boundary', 'valid'],
    );
    assert.ok(plan.tasks.every((row) => row.audit && row.steps.length <= 12));
  }
  const amounts = planFor(invoice.suite, 'loopback').tasks.map((row) => row.steps);
  assert.deepEqual(
    amounts.map((steps) => steps.at(-2).value),
    ['10', '100.01', '100', '10'],
  );
  assert.deepEqual(
    amounts.map((steps) => steps.at(-1).value),
    ['USD 36.00', 'Enter a percentage from 0 to 100.', 'USD 0.00', 'USD 35.99'],
  );
  assert.ok(amounts.every((steps) => steps.every((s) => s.action !== 'submit')));
  const names = planFor(name.suite, 'loopback').tasks.map((row) => row.steps);
  assert.deepEqual(
    names.map((steps) => steps[0].value),
    ['Sam', 'J', 'Jo', 'J'],
  );
  for (const steps of names) {
    assert.equal(steps.filter((s) => s.action === 'submit').length, 1);
    assert.deepEqual(
      steps.filter((s) => s.testId === 'password'),
      [{ action: 'expectValidity', testId: 'password', value: 'invalid' }],
    );
    assert.equal(steps.at(-1).testId, 'name');
  }
  const args = [
    '--profile',
    'name',
    '--root',
    root,
    '--bundle',
    root,
    '--browser',
    'chrome',
    '--approve',
  ];
  await assert.rejects(main([...args, name.digest]), /SUBMIT_APPROVAL_REQUIRED/);
  await assert.rejects(main([...args, invoice.digest, '--allow-submit']), /APPROVAL_MISMATCH/);
  writeFileSync(join(root, 'invoice-editor.js'), 'changed()');
  assert.notEqual(prepare({ ...config, profile: 'discount' }).digest, invoice.digest);
});

/**
 * A correct last screen cannot cover a missed change. A file picker that appeared briefly
 * must get a question even if the final screen contains only a description.
 */
test('component checks reject missing screens, wrong counts and private suggestions', () => {
  const sample = {
    form: 1,
    labeled: true,
    kind: 'text',
    suggestion: { reason: 'Sample', value: 'Demo service' },
  };
  const upload = {
    form: 1,
    labeled: true,
    kind: 'file',
    sensitive: true,
    suggestion: { reason: 'Private', question: 'Skip?' },
  };
  const suite = {
    guided: true,
    examples: ['Demo service'],
    cases: [
      {
        id: 'initial',
        steps: [{ action: 'toggle' }],
        checkpoints: [
          [0, 2, 0],
          [1, 1, 1],
        ],
        invalid: 0,
        fields: 1,
        required: 0,
        hidden: 1,
        sensitiveKind: 'file',
      },
    ],
    negative: { code: 'TEXT_MISMATCH', steps: [{ action: 'expectText' }] },
  };
  const result = {
    report: {
      verdict: 'NOT READY',
      results: [
        { id: 'initial', actualStatus: 200, outcome: 'PASS' },
        { id: 'control', actualStatus: 200, outcome: 'FAIL', code: 'TEXT_MISMATCH', failedStep: 1 },
      ],
    },
    forms: {
      initial: {
        fields: [sample],
        omitted: 0,
        hidden: 1,
        changes: [
          { step: 0, visible: 2, hidden: 0, omitted: 0, added: [sample, upload] },
          { step: 1, action: 'toggle', visible: 1, hidden: 1, omitted: 0, removed: [2] },
        ],
      },
    },
  };
  assert.equal(verifyResults(suite, result).screens, 2);
  for (const change of [
    (f) => f.changes.pop(),
    (f) => (f.changes[0].visible = 1),
    (f) => (f.fields[0].invalid = true),
    (f) => (f.changes[1].action = 'submit'),
    (f) => (f.changes[1].partial = true),
    (f) => (f.changes[0].added[1].suggestion.value = 'file'),
    (f) => f.changes[0].added.pop(),
    (f) => (f.fields[0].suggestion.value = 'other'),
  ]) {
    const copy = structuredClone(result);
    change(copy.forms.initial);
    assert.throws(() => verifyResults(suite, copy));
  }
});

/**
 * Prove that permission is tied to the reviewed version. Editing even an identifier invalidates
 * a previously approved run.
 */
test('approval covers file contents, browser and expected counts before execution', async (t) => {
  const root = workspace(t);
  mkdirSync(join(root, 'app'));
  const file = join(root, options.source);
  writeFileSync(file, form);
  const snapshot = prepare({ root, ...options });
  assert.match(snapshot.digest, /^[a-f0-9]{64}$/);
  for (const change of [{ browser: 'edge' }, { required: '0' }]) {
    assert.notEqual(prepare({ root, ...options, ...change }).digest, snapshot.digest);
  }
  const args = Object.entries({ root, ...options, approve: snapshot.digest }).flatMap(
    ([key, value]) => ['--' + key, value],
  );
  await assert.rejects(main([...args, '--root', root]), /DUPLICATE_ARGUMENT/);
  await assert.rejects(main([...args, '--allow-submit']), /UNUSED_OPTIONS/);
  writeFileSync(file, form.replace('private-id', 'another-id'));
  assert.notEqual(prepare({ root, ...options }).digest, snapshot.digest);
  await assert.rejects(main(args), /APPROVAL_MISMATCH/);
});

/**
 * Check that a request for one app cannot silently include other files. A link out of the
 * selected directory must stop the preview.
 */
test('explicit scope rejects links, excessive input, traversal and invalid settings', (t) => {
  const root = workspace(t);
  for (const change of [
    { root: '.' },
    { root: 'https://example.invalid' },
    { browser: './chrome' },
    { profile: 'custom' },
    { fields: '0' },
    { fields: '257' },
    { required: '2' },
    { source: 'app/../page.tsx' },
    { source: 'app/.env' },
    { source: 'app//page.tsx' },
    { bundle: root },
  ])
    assert.throws(() => prepare({ root, ...options, ...change }));
  const source = join(root, 'source');
  mkdirSync(source);
  writeFileSync(join(source, 'page.tsx'), form);
  symlinkSync(source, join(root, 'app'), process.platform === 'win32' ? 'junction' : 'dir');
  assert.throws(() => prepare({ root, ...options }), /LINK_DENIED/);
  mkdirSync(join(root, 'src'));
  writeFileSync(join(root, 'src', 'page.tsx'), 'x'.repeat(256 * 1024 + 1));
  assert.throws(() => prepare({ root, ...options, source: 'src/page.tsx' }), /INPUT_LIMIT/);
});

/**
 * Confirm that the exam preview reads just the chosen local script. An outside script tag is
 * left out and a changed bundle needs new approval.
 */
test('exam snapshot uses one local module and binds changes to its approval', (t) => {
  const root = workspace(t);
  const settings = { root, profile: 'exam', browser: 'chrome' };
  mkdirSync(join(root, 'dist', 'assets'), { recursive: true });
  const index = join(root, 'dist', 'index.html');
  const js = join(root, 'dist', 'assets', 'app.js');
  const html = '<div id="root"></div><script type="module" src="/assets/app.js"></script>';
  writeFileSync(index, html + '<script src="https://example.invalid/external.js"></script>');
  writeFileSync(js, 'throw new Error("must not run in Node")');
  const { suite, digest } = prepare(settings);
  const workflow = prepare({ ...settings, profile: 'exam-workflow' });
  assert.notEqual(workflow.digest, digest);
  assert.doesNotMatch(workflow.suite.page, /external|example\.invalid/);
  const visit = planFor(workflow.suite, 'http://127.0.0.1:4173');
  assert.deepEqual(
    visit.tasks.map((task) => task.path),
    ['/submitted', '/error'],
  );
  assert.ok(visit.tasks.every((task) => task.errorTestId === 'alert' && task.steps.length === 1));
  assert.deepEqual(visit.tasks[0].steps, visit.tasks[1].steps);
  assert.doesNotMatch(suite.page, /external|example\.invalid/);
  const plan = planFor(suite, 'http://127.0.0.1:4173');
  assert.deepEqual(
    plan.tasks.map((t) => t.assets),
    [['/bundle.js'], ['/bundle.js']],
  );
  assert.ok(plan.tasks.every((t) => t.method === 'GET' && t.required && t.audit));
  writeFileSync(js, 'other()');
  assert.notEqual(prepare(settings).digest, digest);
  writeFileSync(index, html.replace('/assets/', '/assets/../'));
  assert.throws(() => prepare(settings), /EXAM_MARKUP_CHANGED/);
});

/**
 * Send a single bounded request to the disposable server. The caller can try a different method
 * or header and check only the returned status.
 */
function hit(target, path = '/', headers = {}, method = 'GET') {
  return new Promise((resolve, reject) => {
    const req = request(
      target + path,
      {
        method,
        headers: { 'user-agent': 'BrewQA/0.1 (local check)', ...headers },
        agent: false,
        timeout: 2000,
      },
      (res) => {
        res.resume();
        res.on('end', () => resolve(res.statusCode));
      },
    );
    req.on('error', reject);
    req.on('timeout', () => req.destroy(new Error('timeout')));
    req.end();
  });
}

/**
 * Verify that a normal read succeeds, a write is denied and the port stops responding even
 * after an intentional error.
 */
test('preview serves only scoped GETs and closes on failure', async () => {
  let target;
  const suite = { page: form, route: '/', negative: { path: '/bad' } };
  await assert.rejects(
    previewServer(suite, async (origin) => {
      target = origin;
      assert.match(origin, /^http:\/\/127\.0\.0\.1:\d+$/);
      assert.equal(await hit(origin), 200);
      assert.equal(await hit(origin, '/bad'), 200);
      for (const path of ['/bundle.js', '/other', '/?query', '/.env'])
        assert.equal(await hit(origin, path), 403);
      for (const headers of [
        { cookie: 'x' },
        { authorization: 'x' },
        { origin: 'https://example.invalid' },
        { host: 'example.invalid' },
        { 'user-agent': 'other' },
      ])
        assert.equal(await hit(origin, '/', headers), 403);
      assert.equal(await hit(origin, '/', {}, 'POST'), 403);
      throw new Error('intentional');
    }),
    /intentional/,
  );
  await assert.rejects(hit(target), { code: 'ECONNREFUSED' });
});

/**
 * Guard against false success. A browser timeout cannot stand in for the missing label that
 * this test intentionally introduced.
 */
test('a failed case counts only for the expected failure reason', () => {
  const suite = {
    cases: [{ id: 'baseline', fields: 1, required: 1 }],
    negative: { code: 'DOM_ISSUES' },
  };
  const result = {
    report: {
      verdict: 'NOT READY',
      results: [
        { id: 'baseline', actualStatus: 200, outcome: 'PASS' },
        {
          id: 'control',
          actualStatus: 200,
          outcome: 'FAIL',
          code: 'DOM_ISSUES',
          issues: [{ code: 'UNLABELED_FIELD', count: 1 }],
        },
      ],
    },
    forms: {
      baseline: { fields: [{ form: 1, labeled: true, required: true }], hidden: 0, omitted: 0 },
    },
  };
  assert.equal(verifyResults(suite, result).control, 'DOM_ISSUES');
  for (const change of [
    (r) => r.report.results.pop(),
    (r) => (r.report.results[0].outcome = 'BLOCKED'),
    (r) => (r.report.results[1].code = 'TEST_TIMEOUT'),
    (r) => (r.report.results[1].issues[0].code = 'DUPLICATE_ID'),
    (r) => (r.report.results[1].outcome = 'PASS'),
    (r) => (r.forms.baseline.omitted = 1),
    (r) => (r.forms.baseline.fields[0].required = false),
  ]) {
    const next = structuredClone(result);
    change(next);
    assert.throws(() => verifyResults(suite, next));
  }
});

/** A 200 response with a missing heading is distinct from the app's actual error panel. */
test('the exam workflow requires the right screen result on both routes', (t) => {
  const root = workspace(t);
  mkdirSync(join(root, 'dist', 'assets'), { recursive: true });
  writeFileSync(
    join(root, 'dist', 'index.html'),
    '<div id="root"></div><script type="module" src="/assets/test.js"></script>',
  );
  writeFileSync(join(root, 'dist', 'assets', 'test.js'), '/* stub */');
  const { suite } = prepare({ root, browser: 'chrome', profile: 'exam-workflow' });
  const result = {
    report: {
      verdict: 'NOT READY',
      results: [
        {
          id: 'confirmation',
          actualStatus: 200,
          outcome: 'PASS',
          workflow: { checkpoints: [1], matched: 1 },
        },
        {
          id: 'control',
          actualStatus: 200,
          outcome: 'FAIL',
          code: 'SCREEN_ERROR',
          failedStep: 1,
          workflow: { checkpoints: [1], matched: 0 },
        },
      ],
    },
    forms: { confirmation: { fields: [], omitted: 0 } },
  };
  assert.equal(verifyResults(suite, result).control, 'SCREEN_ERROR');
  for (const change of [
    (rows) => (rows[0].workflow.matched = 0),
    (rows) => (rows[1].workflow.matched = 1),
    (rows) => (rows[1].code = 'ELEMENT_MISSING'),
    (rows) => (rows[1].failedStep = 2),
    (rows) => (rows[1].actualStatus = 404),
  ]) {
    const copy = structuredClone(result);
    change(copy.report.results);
    assert.throws(() => verifyResults(suite, copy));
  }
});

/**
 * A profile must receive a second grant for the exact replay. The changed
 * label belongs to the negative visit only, on the same local page.
 */
test('recording profiles pin the real component, action order and replay permission', async (t) => {
  const root = workspace(t);
  for (const [profile, file, count, step] of [
    ['invoice-replay', 'invoice-editor.js', 7, 7],
    ['student-replay', 'evolve-student.js', 2, 3],
  ]) {
    writeFileSync(join(root, file), '/* local component */');
    const settings = { profile, root, bundle: root, browser: 'chrome' };
    const { suite, digest } = prepare(settings);
    const plan = planFor(suite, 'http://127.0.0.1:4173');
    assert.equal(plan.schemaVersion, '1.8');
    assert.equal(plan.tasks.length, 1);
    assert.equal(plan.tasks[0].steps.length, 2);
    assert.equal(plan.tasks[0].choices.length, count);
    assert.equal(suite.negative.failedStep, step);
    assert.deepEqual(
      suite.order.toSorted((a, b) => a - b),
      Array.from({ length: count }, (_, i) => i + 1),
    );
    assert.ok(suite.choices.every((c) => c.action === 'fill' && c.testId !== 'password'));
    assert.doesNotMatch(suite.page, /Different destination/);
    assert.match(suite.negative.page, /Different destination/);
    const args = [
      '--profile',
      profile,
      '--root',
      root,
      '--bundle',
      root,
      '--browser',
      'chrome',
      '--approve',
      digest,
    ];
    await assert.rejects(main(args), /REPLAY_APPROVAL_REQUIRED/);
    await assert.rejects(main([...args, '--allow-replay', '--allow-submit']), /UNUSED_OPTIONS/);
    writeFileSync(join(root, file), '/* changed */');
    await assert.rejects(main([...args, '--allow-replay']), /APPROVAL_MISMATCH/);
  }
});

/** Reject a student review that swaps the fields or accidentally includes an answer. */
test('the profile refuses a different or unredacted replay before it can run', () => {
  const suite = {
    route: '/',
    choices: [
      { action: 'fill', label: 'Name' },
      { action: 'fill', label: 'Email' },
    ],
    order: [2, 1],
  };
  const review = { sha256: 'a'.repeat(64), plan: { target: 'http://127.0.0.1:4173' } };
  const replay = {
    id: 'b'.repeat(32),
    sha256: 'b'.repeat(64),
    planSHA256: review.sha256,
    browser: 'chrome',
    path: '/',
    target: review.plan.target,
    actions: [
      { choice: 2, action: 'fill', label: 'Email' },
      { choice: 1, action: 'fill', label: 'Name' },
    ],
  };
  checkOrder(suite, review, replay, 'chrome');
  for (const change of [
    { actions: replay.actions.toReversed() },
    { pageText: 'private-input' },
    { actions: replay.actions.map((a) => ({ ...a, value: 'private-input' })) },
    { browser: 'edge' },
    { path: '/other' },
    { target: 'http://127.0.0.1:4174' },
    { id: 'c'.repeat(32) },
    { planSHA256: 'b'.repeat(64) },
    { sha256: review.sha256, id: 'a'.repeat(32) },
  ])
    assert.throws(
      () => checkOrder(suite, review, { ...replay, ...change }, 'chrome'),
      /RECORDING_CHANGED/,
    );
});

/** A passing result for the wrong reason must never satisfy a project regression check. */
test('requires the selected rule signal for both normal checks and the deliberate mistake', () => {
  const rule = { case: 'invalid', expected: 'invalid', observed: 'ariaInvalid' };
  const wrong = { case: 'valid', expected: 'valid', observed: 'ariaInvalid' };
  const suite = {
    cases: [{ id: 'short', fields: 1, required: 0, rule }],
    negative: { code: 'VALIDITY_MISMATCH', rule: wrong },
  };
  const result = {
    report: {
      verdict: 'NOT READY',
      results: [
        { id: 'short', actualStatus: 200, outcome: 'PASS', rule },
        {
          id: 'control',
          actualStatus: 200,
          outcome: 'FAIL',
          code: 'VALIDITY_MISMATCH',
          rule: wrong,
        },
      ],
    },
    forms: { short: { fields: [{ required: false }], omitted: 0 } },
  };
  assert.deepEqual(verifyResults(suite, result).rules, [rule, wrong]);
  result.report.results[1].rule = { ...wrong, observed: 'valueMissing' };
  assert.throws(() => verifyResults(suite, result), /WRONG_CONTROL_RULE/);
  delete result.report.results[0].rule;
  assert.throws(() => verifyResults(suite, result), /RULE_RESULT_CHANGED/);
});
