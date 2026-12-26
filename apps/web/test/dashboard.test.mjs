/**
 * Verify the public dashboard without a browser, a project folder or a network.
 * For example, an unexpected address must never become a local instruction.
 *
 * @see https://nodejs.org/api/test.html
 * @see ../../../projects/README.md
 */
import { checklist, checks, selection } from '../app/dashboard/checks.ts';
import { strict as assert } from 'node:assert';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

/** The public handoff can explain a private review, never approve it.
 * For example, the practice command uses the shared two-page plan and
 * leaves the choice to save a report on the test computer.
 */
test('the dashboard opens a local connection guide without sending project data', () => {
  const dashboard = readFileSync(new URL('../app/dashboard/page.tsx', import.meta.url), 'utf8');
  const guide = readFileSync(new URL('../app/docs/page.tsx', import.meta.url), 'utf8');
  assert.match(dashboard, /href="\/docs#connect"/);
  const section = guide.split('<section id="connect">')[1]?.split('</section>')[0];
  assert.ok(section);
  assert.ok(section.includes("cli + ' connect ' + planArgs('http') + ' --target ' + http.target"));
  assert.match(section, /Cancel/);
  assert.doesNotMatch(section + dashboard, /--approve|--allow-|--save|<input|<form|fetch\(/);
});

/** Every choice, e.g. the second invoice example, opens its own case and a real guide. */
test('every dashboard choice has a working fragment, comparison and guide', () => {
  const guide = readFileSync(new URL('../app/docs/page.tsx', import.meta.url), 'utf8');
  const ids = new Set();
  for (const check of checks) {
    assert.ok(!ids.has(check.id), check.id);
    ids.add(check.id);
    assert.ok(guide.includes('<section id="' + check.id + '">'), check.id);
    assert.equal(selection('#' + check.id).check, check);
    assert.ok(check.prepare && check.permission);
    for (const example of check.examples) {
      const fragment = '#' + check.id + '/' + example.id;
      assert.notEqual(example.cases[0].label, example.cases[1].label);
      for (const [index, scenario] of example.cases.entries()) {
        const active = selection(fragment + (index ? '/2' : ''));
        assert.equal(active.check, check);
        assert.equal(active.example, example);
        assert.equal(active.scenario, scenario);
        assert.ok(scenario.rows.length > 0 && scenario.note);
        const text = checklist(active);
        assert.ok(text.includes(check.permission) && text.includes(check.prepare));
        assert.ok(text.includes(example.name + ' (' + scenario.label + ')'));
        assert.match(text, /grants no access/);
        assert.doesNotMatch(text, /--approve|--allow-|https?:\/\//i);
        for (const [action, expected, observed] of [...(example.start ?? []), ...scenario.rows]) {
          assert.ok(text.includes(action) && text.includes(expected) && observed);
          if (scenario.outcome === 'Matched') assert.equal(observed, expected);
        }
      }
    }
  }
});

/** A link can ask for an example, never a custom step, path, address or approval. */
test('malformed or unknown choices fall back to public examples', () => {
  for (const hash of [
    '#unknown/exam/2',
    '#workflows/invoice/3',
    '#forms/../../private',
    '#forms/student/2?--approve',
    '#forms/%3Cscript%3E',
    '#https://example.test/',
    '#forms/' + 'a'.repeat(4096),
  ]) {
    assert.deepEqual(selection(hash), selection(''));
  }
  assert.deepEqual(selection('#forms/unlisted/2'), selection('#forms'));
  assert.deepEqual(selection('#workflows/student/2'), selection(''));
});

/** A rejected discount can stop a journey while satisfying a deliberately tested rule. */
test('Get Invoice distinguishes a blocked task from an expected rejection', () => {
  const normal = checklist(selection(''));
  assert.match(normal, /\$40\.00/);
  assert.match(normal, /\$36\.00/);
  assert.doesNotMatch(normal, /100\.01%/);
  const stopped = selection('#workflows/invoice/2').scenario;
  const rejected = selection('#rules/discount/2').scenario;
  assert.equal(stopped.outcome, 'Stopped');
  assert.match(stopped.note, /step 9/);
  assert.equal(rejected.outcome, 'Matched');
  assert.equal(stopped.rows[0][2], rejected.rows[0][2]);
  assert.notEqual(stopped.rows[0][1], rejected.rows[0][1]);
});

/** Evolve AI shows how errors change, and why a renamed field stops a replay. */
test('the Evolve AI examples keep forms, replay and confirmation separate', () => {
  const corrected = selection('#forms/student/2');
  assert.match(checklist(corrected), /3 errors[\s\S]+2 errors[\s\S]+1 error/);
  assert.match(corrected.check.permission, /separate permission/);
  const replay = selection('#recording/student/2');
  assert.equal(replay.scenario.outcome, 'Stopped');
  assert.match(replay.scenario.note, /step 3/);
  assert.match(selection('#workflows/exam/2').scenario.note, /step 1/);
});

/** A missing limit stays open. Even a full sample review still needs a person. */
test('evidence examples never infer release approval', () => {
  assert.equal(selection('#security/access/2').scenario.outcome, 'Incomplete');
  assert.equal(selection('#readiness').scenario.outcome, 'Incomplete');
  const full = selection('#readiness/release/2');
  assert.equal(full.scenario.outcome, 'Review');
  assert.match(full.scenario.note, /human checks/);
  assert.match(full.check.permission, /person makes the decision/);
});
