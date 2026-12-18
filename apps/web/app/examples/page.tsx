/**
 * These examples show how to move from a saved response on the page to a local test in a
 * project. The website displays commands for the reader to run separately.
 *
 * @see https://nextjs.org/docs/app
 * @see https://nodejs.org/api/test.html
 * @see https://nodejs.org/api/http.html
 */

import { Code } from '../components/copy';
import { Guide } from '../components/guide';
import Link from 'next/link';
import type { Metadata } from 'next';
import { PageCheck } from '../components/page-check';
import plan from '../../../../packages/contracts/examples/espresso-dependencies.v1.json';

/** Describe the examples page for browsers and search results. */
export const metadata: Metadata = {
  title: 'Examples',
  description: 'Change a sample page check, copy a Node.js test and retest a saved BrewQA plan.',
};

/**
 * Keep the same project, plan, local address and approval placeholder for the initial check and
 * the retest.
 */
const scope = `root: process.cwd(),
    plan: 'smoke.json',
    target: '${plan.target}',
    approve: 'REVIEWED_SHA256',`;

/** Show how a Node test runs both pages and saves a run ID for later use. */
const planTest = `import { test } from 'node:test';
import { expectPlan } from '@brewqa/test';

test('check both pages', async () => {
  const report = await expectPlan({
    ${scope}
    save: true,
  });
  console.log(report.verdict, report.runId);
});`;

/**
 * Show how to repeat the missing-page check using the earlier ID and its original
 * prerequisites.
 */
const retest = `import { test } from 'node:test';
import { expectRetest } from '@brewqa/test';

test('check the missing page again', async () => {
  const report = await expectRetest({
    ${scope}
    run: 'SAVED_RUN_ID',
    only: ['missing-page'],
  });
  console.log(report.results.map(row => row.id));
});`;

/**
 * Provide a small local server example. The home page returns 200 and every other path returns
 * 404.
 */
const practiceSite = `import { createServer } from 'node:http';

createServer((request, response) => {
  response.statusCode = request.url === '/' ? 200 : 404;
  response.end();
}).listen(3000, '127.0.0.1');`;

/** Show the arguments for inspecting smoke.json before approval. */
const preview = ' plan --root . --plan smoke.json';

/**
 * Combine the interactive status example with the local setup, plan review and retest
 * walkthrough.
 */
export default function Examples() {
  return (
    <Guide
      title="Examples"
      sections={[
        ['status', 'Try a page check'],
        ['run', 'Run it locally'],
        ['plan', 'Review a plan'],
        ['save', 'Save a report'],
        ['retest', 'Retest a fix'],
        ['browser', 'Browser checks'],
      ]}
    >
      <section id="status">
        <h1>Can a missing page pass?</h1>
        <p className="lead interactive-hint">
          Choose <strong>Missing page</strong>. Then change the expected response to{' '}
          <strong>404 Not found</strong>.
        </p>
        <p>
          The home page returned 200. The missing page returned 404. Both can pass if those are the
          intended responses. This sample uses saved results and sends no requests.
        </p>
        <PageCheck expanded />
        <p>
          Copy the test above to <a href="#run">try the same check locally</a> or{' '}
          <Link href="/reports">explore the sample report</Link>.
        </p>
      </section>
      <section id="run">
        <h2>Run it on your computer</h2>
        <p>
          Save the test you copied as <code>site.test.mjs</code> in your test project. Then{' '}
          <Link href="/packages#install">
            install <code>@brewqa/test</code>
          </Link>{' '}
          in the same folder as your <code>package.json</code>.
        </p>
        <p>
          Start a site you control at <code>{plan.target}</code>. If you’re already running the
          BrewQA preview there, use it as your test site. For a different port, change the target in
          your test.
        </p>
        <details>
          <summary>Need a practice site?</summary>
          <p>
            Use this tiny local server in an empty test folder. It returns 200 for the home page and
            404 for every other path. Check that port 3000 is free first.
          </p>
          <Code label="server.mjs" text={practiceSite} />
          <Code label="Terminal 1" text="node server.mjs" />
          <p>
            Leave it running while you try the examples. Press <kbd>Ctrl</kbd> + <kbd>C</kbd> in
            this terminal when you finish.
          </p>
        </details>
        <Code label="Terminal 2, in your test project" text="node --test site.test.mjs" />
        <p>
          Look for one passing test. To see a failure, expect 200 for the missing page. A{' '}
          <code>STATUS_MISMATCH</code> means the actual response differed. Check the route and the
          expected result before changing either.
        </p>
      </section>
      <section id="plan">
        <h2>Review a two-page plan</h2>
        <p>
          A plan lists the checks BrewQA may run. This one checks the home page before trying the
          missing page. Save the file as <code>smoke.json</code> in your test project.
        </p>
        <details>
          <summary>View and copy the two checks</summary>
          <Code label="smoke.json" text={JSON.stringify(plan, null, 2)} />
        </details>
        <p>
          Choose the preview command for your computer. It reads the plan without visiting the site.
        </p>
        <Code
          label="Windows PowerShell"
          text={String.raw`.\node_modules\.bin\brewqa.cmd` + preview}
        />
        <Code label="Linux or macOS" text={'./node_modules/.bin/brewqa' + preview} />
        <p>
          Check the address, both paths and the expected responses. Only if you approve those exact
          checks, copy the 64-character SHA-256 from the preview. This fingerprint identifies the
          plan you reviewed.
        </p>
      </section>
      <section id="save">
        <h2>Save a local report</h2>
        <p>
          Replace <code>REVIEWED_SHA256</code> with the fingerprint you just checked. Preview and
          review again after any change to the plan. Keep the address in the test and the plan
          identical.
        </p>
        <Code label="plan.test.mjs" text={planTest} />
        <Code label="Run the plan" text="node --test plan.test.mjs" />
        <p>
          On success you’ll see <strong>PASSED CHECKED SCOPE</strong> and a run ID. With{' '}
          <code>save: true</code>, BrewQA writes <code>.brewqa/runs/RUN_ID/summary.json</code>.{' '}
          <Link href="/reports">Open the summary</Link> to see both results.
        </p>
        <details>
          <summary>What if a check fails?</summary>
          <p>
            A failed assertion throws a <code>BrewQAError</code>. For a saved failure, the run ID is
            available on <code>error.report?.runId</code>. You can also find it in the saved
            summary. Keep the expected responses intact while you fix the site.
          </p>
          <p>
            <Link href="/packages#errors">Look up an error code</Link>
          </p>
        </details>
      </section>
      <section id="retest">
        <h2>Retest the missing page</h2>
        <p>
          Use the same approved fingerprint and replace <code>SAVED_RUN_ID</code> with the run ID
          from the previous step. Keep the original plan and saved folder in place.
        </p>
        <Code label="retest.test.mjs" text={retest} />
        <Code label="Run the retest" text="node --test retest.test.mjs" />
        <p>
          You’ll see <code>home</code> and <code>missing-page</code>. Even though you selected one
          check, BrewQA repeats its prerequisite first. In a larger plan a retest may cover only
          part of the site.
        </p>
      </section>
      <section id="browser">
        <h2>Try a button or a visual change</h2>
        <p>
          A page can respond with 200 and still show the wrong name. Try the greeting demo to see
          the difference, or compare two receipts to spot a button that changed color.
        </p>
        <div className="actions">
          <Link className="button" href="/#demo">
            Test the greeting
          </Link>
          <Link className="text-link" href="/#compare">
            Compare receipts
          </Link>
        </div>
        <p>
          To repeat these checks on your computer, follow the{' '}
          <Link href="/docs#browser">browser guide</Link> or the{' '}
          <Link href="/docs#visual">visual guide</Link>.
        </p>
      </section>
    </Guide>
  );
}
