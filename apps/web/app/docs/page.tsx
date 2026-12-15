import appPlan from '../../../../packages/contracts/examples/americano-app.v1.3.json';
import browser from '../../../../packages/contracts/examples/americano-browser.v1.1.json';
import { Chevron } from '../components/icons';
import { Code } from '../components/copy';
import http from '@brewqa/contracts/example';
import Link from 'next/link';
import type { Metadata } from 'next';
import visualPlan from '../../../../packages/contracts/examples/americano-visual.v1.4.json';

export const metadata: Metadata = { title: 'Documentation' };
const planFile = 'packages/contracts/examples/americano-browser.v1.1.json';
const preview = 'go run ./cmd/brewqa plan --root .. --plan ' + planFile;
const options =
  ' --root .. --plan ' +
  planFile +
  ' --target ' +
  browser.target +
  ' --approve REVIEWED_SHA256 --profile americano --browser chrome';

export default function Docs() {
  return (
    <div className="shell docs">
      <nav aria-label="On this page">
        <strong>Documentation</strong>
        <a href="#start">Quickstart</a>
        <a href="#http">HTTP checks</a>
        <a href="#browser">Browser checks</a>
        <a href="#app">Login and APIs</a>
        <a href="#visual">Visual checks</a>
        <a href="#reports">Reports and retests</a>
      </nav>
      <article>
        <section id="start">
          <h1>Quickstart</h1>
          <p className="lead">Run your first check against a local copy of this website.</p>
          <p>
            You’ll need Git, Go 1.26.12 or a newer patched release, Node.js 24 and pnpm 10.15.1. The
            CLI runs from source. Review the{' '}
            <a href="https://github.com/dhananjaykakade/brewQA/blob/main/docs/development/development-workflow.md">
              repository hooks
            </a>{' '}
            before installing.
          </p>
          <Code
            label="Terminal 1 · Start the site"
            text={
              'git clone --branch main https://github.com/dhananjaykakade/brewQA.git\ncd brewQA\npnpm install --frozen-lockfile\npnpm dev'
            }
          />
          <p>
            Keep this terminal open. Check that the site you started is listening on 127.0.0.1 at
            port 3000. Only check local apps you control.
          </p>
        </section>
        <section id="http">
          <h2>HTTP checks</h2>
          <p>
            In a second terminal at the repository root, run the following commands. Espresso sends
            a single GET to the home page and checks for HTTP 200.
          </p>
          <Code
            label="Terminal 2 · Check the home page"
            text={
              'cd engine\ngo run ./cmd/brewqa doctor --root ../apps/web\ngo run ./cmd/brewqa espresso --target http://127.0.0.1:3000 --path / --expect 200'
            }
          />
          <p>
            Look for <strong>PASS</strong>. To review a reusable plan, open the example below.
            Previewing a plan sends no requests.
          </p>
          <details>
            <summary>Espresso HTTP plan</summary>
            <Code text={JSON.stringify(http, null, 2)} label="espresso-http.v1.json" />
          </details>
          <Code
            label="Preview from engine"
            text="go run ./cmd/brewqa plan --root .. --plan packages/contracts/examples/espresso-http.v1.json"
          />
        </section>
        <section id="browser">
          <h2>Browser checks</h2>
          <p>
            The Americano example fills a text field, clicks a button and checks the greeting. It
            uses an installed copy of Chrome. For Chromium or Edge, change the browser name in both
            commands.
          </p>
          <p>
            In terminal 1, stop the site with Ctrl+C and start the intentionally broken fixture from
            the repository root.
          </p>
          <Code
            label="Terminal 1 · Start the fixture"
            text="node fixtures/browser/serve.mjs buggy"
          />
          <details open>
            <summary>Americano browser plan</summary>
            <Code text={JSON.stringify(browser, null, 2)} label="americano-browser.v1.1.json" />
          </details>
          <Code label="Terminal 2 · Preview from engine" text={preview} />
          <p>
            Review the origin, asset, input and assertion. Only if you approve them, replace{' '}
            <code>REVIEWED_SHA256</code> with the full digest from your preview. The{' '}
            <code>--save</code> flag writes a local report.
          </p>
          <Code
            label="Terminal 2 · Run the approved plan"
            text={'go run ./cmd/brewqa test' + options + ' --save'}
          />
          <p>
            Step 3 should fail with <code>TEXT_MISMATCH</code>. The app greets a stranger instead of
            Sam. Note the run ID.
          </p>
        </section>
        <section id="app">
          <h2>Build, sign in and check an API</h2>
          <p>
            The local menu example builds a module, starts a Node app and waits for its readiness
            check. It verifies that anonymous requests receive HTTP 401, signs in with a disposable
            account, changes the first menu item and reads it back. After logout, the same endpoint
            must return 401 again.
          </p>
          <details>
            <summary>Americano application plan</summary>
            <Code text={JSON.stringify(appPlan, null, 2)} label="americano-app.v1.3.json" />
          </details>
          <Code
            label="Preview from engine"
            text="go run ./cmd/brewqa plan --root .. --plan packages/contracts/examples/americano-app.v1.3.json"
          />
          <p>
            Review both scripts and the requested permissions before running the{' '}
            <a href="https://github.com/dhananjaykakade/brewQA/blob/main/docs/testing/app-checks.md">
              local example
            </a>
            . Keep credentials out of the plan and chat. The runner sends the session cookie only on
            approved API steps.
          </p>
        </section>
        <section id="visual">
          <h2>Find visual regressions</h2>
          <p>
            Start the clean receipt example and review the plan. It marks a synthetic order ready
            and checks the page for common layout, labeling and image issues.
          </p>
          <Code
            label="Terminal 1 · Run from the repository root"
            text="node fixtures/browser/serve.mjs clean"
          />
          <details>
            <summary>Americano visual plan</summary>
            <Code text={JSON.stringify(visualPlan, null, 2)} label="americano-visual.v1.4.json" />
          </details>
          <Code
            label="Terminal 2 · Preview from engine"
            text="go run ./cmd/brewqa plan --root .. --plan packages/contracts/examples/americano-visual.v1.4.json"
          />
          <p>
            Review the visible content first. Saving a screenshot requires both <code>--save</code>{' '}
            and <code>--allow-screenshots</code>. The PNG stays in the local run folder and can
            contain private information.
          </p>
          <p>
            Follow the{' '}
            <a href="https://github.com/dhananjaykakade/brewQA/blob/main/docs/testing/visual-checks.md">
              comparison walkthrough
            </a>{' '}
            to pin a baseline and spot a color change. The{' '}
            <Link href="/reports">report viewer</Link> checks the image hashes before displaying the
            files you choose.
          </p>
          <h3>Draft checks with your assistant</h3>
          <p>
            Give your assistant a local origin and expected behavior. Ask it to call{' '}
            <code>brewqa_discover</code>, then <code>brewqa_draft</code>. Review the proposed paths,
            assertions and missing coverage. The draft makes no requests and saves no files.
          </p>
        </section>
        <section id="reports">
          <h2>Reports and retests</h2>
          <p>
            Stop the buggy fixture with Ctrl+C. Start the corrected variant in terminal 1. In
            terminal 2, confirm the plan is unchanged, then use the same digest and replace{' '}
            <code>RUN_ID</code> with the first run’s ID.
          </p>
          <Code label="Terminal 1 · Start the fix" text="node fixtures/browser/serve.mjs clean" />
          <Code
            label="Terminal 2 · Retest the greeting"
            text={'go run ./cmd/brewqa retest' + options + ' --run RUN_ID --only greeting --save'}
          />
          <p>
            The corrected greeting should pass. Stop the fixture with Ctrl+C. Open{' '}
            <code>.brewqa/runs/RUN_ID/summary.json</code> from the repository root in the viewer, or
            read <code>report.html</code> offline. Use synthetic data and non-sensitive identifiers.
          </p>
          <div className="actions">
            <Link href="/reports" className="button">
              Open report viewer
            </Link>
            <a
              href="https://github.com/dhananjaykakade/brewQA/blob/main/engine/README.md"
              className="text-link"
            >
              CLI reference <Chevron external />
            </a>
          </div>
        </section>
      </article>
    </div>
  );
}
