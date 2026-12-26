/**
 * The guide uses actual plan files from the contracts folder. When an example changes, readers
 * see the same details the command-line tool will review.
 *
 * @see https://nextjs.org/docs/app
 * @see https://go.dev/doc/
 */

import { repository, source } from '../components/links';
import appPlan from '../../../../packages/contracts/examples/americano-app.v1.3.json';
import browser from '../../../../packages/contracts/examples/americano-browser.v1.1.json';
import { Chevron } from '../components/icons';
import { Code } from '../components/copy';
import formJourney from '../../../../packages/contracts/examples/americano-forms.v1.5.json';
import formPlan from '../../../../fixtures/browser/inspect-options.json';
import { Guide } from '../components/guide';
import http from '../../../../packages/contracts/examples/espresso-dependencies.v1.json';
import Link from 'next/link';
import type { Metadata } from 'next';
import recording from '../../../../packages/contracts/examples/americano-recording.v1.8.json';
import rulePlan from '../../../../packages/contracts/examples/americano-rules.v1.6.json';
import tasting from '../../../../fixtures/browser/inspect-tasting.json';
import visualPlan from '../../../../packages/contracts/examples/americano-visual.v1.4.json';
import workflow from '../../../../packages/contracts/examples/americano-workflow.v1.7.json';

/** Set a recognizable page title and description for the documentation. */
export const metadata: Metadata = {
  title: 'Documentation',
  description:
    'Check a local page, catch a broken greeting in Chrome and verify the fix with a saved BrewQA report.',
};

/** Start local command examples from the repository root using Go and the engine subfolder. */
const cli = 'go -C engine run ./cmd/brewqa';
/** Pair each example with its source file so the preview and copyable command stay together. */
const examples = {
  http: { file: 'espresso-dependencies.v1.json', plan: http },
  browser: { file: 'americano-browser.v1.1.json', plan: browser },
  app: { file: 'americano-app.v1.3.json', plan: appPlan },
  visual: { file: 'americano-visual.v1.4.json', plan: visualPlan },
  tasting: { file: 'americano-forms.v1.5.json', plan: formJourney },
  rules: { file: 'americano-rules.v1.6.json', plan: rulePlan },
  workflow: { file: 'americano-workflow.v1.7.json', plan: workflow },
  recording: { file: 'americano-recording.v1.8.json', plan: recording },
};

/**
 * Build the two path arguments for a chosen example. The project root is one level above the
 * engine folder.
 */
function planArgs(example: keyof typeof examples) {
  return '--root .. --plan packages/contracts/examples/' + examples[example].file;
}

/** Show the exact plan and the command that previews it without executing any checks. */
function Preview({ example }: { example: keyof typeof examples }) {
  const { file, plan } = examples[example];
  return (
    <>
      <details>
        <summary>Read the {plan.planId} plan</summary>
        <Code text={JSON.stringify(plan, null, 2)} label={file} />
      </details>
      <Code label={'Preview ' + plan.planId} text={cli + ' plan ' + planArgs(example)} />
    </>
  );
}

/**
 * Prepare the greeting run example with an approval placeholder. A person must review the plan
 * before supplying the real fingerprint.
 */
const greeting =
  planArgs('browser') +
  ' --target ' +
  browser.target +
  ' --approve REVIEWED_SHA256 --profile americano --browser chrome --save';

/** Reuse the same coffee order after the fix so only the shop changes. */
const order =
  planArgs('workflow') +
  ' --target ' +
  workflow.target +
  ' --profile americano --browser chrome --approve REVIEWED_SHA256 --save';

/** Record and replay at the same coffee shop. Each visit needs its own reviewed fingerprint. */
const practice = planArgs('recording') + ' --target ' + recording.target + ' --browser chrome';

/** Use the same two-control sample for the preview and the approved local field listing. */
const formArgs = ' --root .. --plan fixtures/browser/inspect-options.json';

/** Keep the first tasting visit read-only. It can suggest two guests without choosing delivery. */
const tastingArgs = ' --root .. --plan fixtures/browser/inspect-tasting.json';

/**
 * Guide readers from installing the tools to reviewing a plan, running selected checks and
 * understanding the results.
 */
export default function Docs() {
  return (
    <Guide
      title="Documentation"
      sections={[
        ['start', 'Quickstart'],
        ['install', 'Local setup'],
        ['connect', 'Connect a project'],
        ['http', 'HTTP checks'],
        ['browser', 'Browser checks'],
        ['reports', 'Retest a fix'],
        ['workflows', 'Visible results'],
        ['recording', 'Record and replay'],
        ['forms', 'Form fields'],
        ['rules', 'Business rules'],
        ['app', 'Login and APIs'],
        ['visual', 'Visual checks'],
        ['security', 'Security evidence'],
        ['readiness', 'Release readiness'],
        ['assistants', 'AI assistants'],
        ['benchmarks', 'Benchmarks'],
      ]}
    >
      <section id="start">
        <h1>Your first check</h1>
        <p className="lead">Find a broken greeting and see what changes after a fix.</p>
        <p>
          In the demo, choose <strong>Run demo</strong>. The form greets Sam with “Hello, stranger!”
          Choose <strong>Apply fix and retest</strong> to see it use Sam’s name.
        </p>
        <div className="actions">
          <Link href="/#demo" className="button">
            Try the demo
          </Link>
          <Link href="/reports" className="text-link">
            Open report viewer <Chevron />
          </Link>
        </div>
        <p>
          No setup needed. In the viewer, choose <strong>View a sample report</strong>. The missing
          page passes because the check expected a 404 and got one.
        </p>
        <p>
          Unsure what to test? Open the <Link href="/dashboard">testing dashboard</Link>, choose a
          question and compare two examples. Copy the checklist for the person preparing your local
          test. Review the real steps and permissions together before running anything.
        </p>
        <p>
          To check your own site, follow the local setup below. Already writing JavaScript tests?{' '}
          <Link href="/packages">Install the test package</Link> and try a{' '}
          <Link href="/examples">working example</Link>. All real checks run on your computer.
        </p>
        <p>
          Curious how it works?{' '}
          <a href={source + 'docs/code-guide.md'}>Follow Sam’s greeting through the code</a> or see{' '}
          <a href={source + 'docs/engineering/third-party-sources.md'}>which tools BrewQA uses</a>.
        </p>
      </section>

      <section id="install">
        <h2>Set up a local copy</h2>
        <p>
          Use Git, Go 1.26.12 or a newer patched release, Node.js 24 and pnpm 10.15.1. Review the{' '}
          <a href={source + 'docs/development/development-workflow.md'}>Git hooks</a> before
          installing dependencies.
        </p>
        <details>
          <summary>Need the source code?</summary>
          <Code
            label="Clone BrewQA"
            text={'git clone --branch main ' + repository + '.git\ncd brewQA'}
          />
        </details>
        <p>
          Run every command from the BrewQA folder. Open two terminals there. Keep the site running
          in the first one so you can view your reports.
        </p>
        <Code
          label="Terminal 1 — Start the site"
          text={'pnpm install --frozen-lockfile\npnpm dev'}
        />
        <p>
          Check that your site started at <code>{http.target}</code>. If port 3000 was busy, note
          the address the terminal printed. Only test local apps you control.
        </p>
        <details>
          <summary>Can I install BrewQA with npm?</summary>
          <p>
            See the <Link href="/packages">package guide</Link> for this private preview. It
            explains how to install <code>@brewqa/test</code> for JavaScript and TypeScript or just
            the command-line tool. To build the archives yourself, the first command below tests an
            offline install in a temporary folder. The second keeps a build in{' '}
            <code>packages/npm/dist/</code>.
          </p>
          <Code label="Build private packages" text={'pnpm check:npm\npnpm package:native'} />
          <p>
            The launcher checks the native program’s version and SHA-256 before it starts. Offline
            installs were tested on Windows x64 and Linux x64 under WSL. The other four targets were
            built only. See the <a href={source + 'packages/npm/README.md'}>install guide</a>.
          </p>
        </details>
      </section>

      <section id="connect">
        <h2>Connect a project</h2>
        <p>
          BrewQA asks for permission on the computer running your test app. Keep the private link
          there. This website never needs a project folder, password or link.
        </p>
        <ol>
          <li>
            <strong>Choose a test copy.</strong> Ask your teammate to start it with invented data
            and prepare the checks you chose in the <Link href="/dashboard">dashboard</Link>. Use
            the <a href={source + 'docs/testing/project-connection.md'}>local setup guide</a>{' '}
            together.
          </li>
          <li>
            <strong>Open the private link</strong> printed by <code>brewqa connect</code>. Check the
            folder, local address and every step. If anything looks wrong, choose{' '}
            <strong>Cancel</strong>.
          </li>
          <li>
            <strong>Choose permissions for one run.</strong> For example, filling in a name and
            rehearsing a form submission need different access. Select{' '}
            <strong>Approve and run</strong> when you agree. See the result in the terminal. Press{' '}
            <kbd>Ctrl+C</kbd> there to stop.
          </li>
        </ol>
        <h3>Try it with two sample pages</h3>
        <p>
          Follow <a href="#install">local setup</a> first. With BrewQA running at{' '}
          <code>{http.target}</code>, use terminal 2 to open a review. The command alone visits no
          pages.
        </p>
        <Code
          label="Review the sample pages"
          text={cli + ' connect ' + planArgs('http') + ' --target ' + http.target}
        />
        <p>
          The home page should open and the missing page should return 404. Both count as a match.
          Try cancelling first. Start again for a fresh link. Each link expires in five minutes.
        </p>
        <details>
          <summary>What can the private page approve?</summary>
          <p>
            It covers page and browser checks against an already running local app. Screenshots
            require both capture and saving. To see a saved result, open the run’s{' '}
            <code>summary.json</code> in the <Link href="/reports">report viewer</Link>.
          </p>
          <p>
            For builds, sign-in or API changes, follow <a href="#app">Login&nbsp;and&nbsp;APIs</a>.
            Use the <a href="#recording">recording&nbsp;guide</a> to record or replay a visit.
          </p>
        </details>
      </section>

      <section id="http">
        <h2>Check the home page</h2>
        <p>
          In terminal 2, run Espresso, BrewQA’s HTTP check. It requests the home page once. If you
          used a different port, change the address in this command first.
        </p>
        <Code
          label="Terminal 2 — Expect HTTP 200"
          text={cli + ' espresso --target ' + http.target + ' --path / --expect 200'}
        />
        <p>
          Look for <strong>PASS</strong> and <strong>received 200</strong>. This confirms the page
          answered. A browser check can also tell you what a visitor sees.
        </p>
        <details>
          <summary>Save a report like the sample</summary>
          <p>
            This plan expects the home page to return 200 before it tries a missing page. Previewing
            a plan reads the file without contacting the app.
          </p>
          <Preview example="http" />
          <p>
            Check that both paths, the expected results and the address on port 3000 match what you
            want to test. If you approve, replace <code>REVIEWED_SHA256</code> with the full SHA-256
            printed by the preview. This code identifies the exact plan.
          </p>
          <Code
            label="Save the two HTTP checks"
            text={
              cli +
              ' test ' +
              planArgs('http') +
              ' --target ' +
              http.target +
              ' --approve REVIEWED_SHA256 --profile espresso --save'
            }
          />
          <p>
            Copy the run ID. <a href="#reports">Open the report</a> to see each check.
          </p>
        </details>
      </section>

      <section id="browser">
        <h2>Catch the broken greeting</h2>
        <p>
          Americano 1.1 repeats the demo in a fresh browser. It enters “Sam”, clicks “Say hello” and
          expects “Hello, Sam!” Use an installed copy of Chrome, or replace <code>chrome</code> with{' '}
          <code>chromium</code> or <code>edge</code> in both the test and retest.
        </p>
        <p>
          <strong>1. Start the broken example.</strong> Open a third terminal in the BrewQA folder.
          Check that port 4173 is free, then leave this server running.
        </p>
        <Code label="Terminal 3 — Broken greeting" text="node fixtures/browser/serve.mjs buggy" />
        <p>
          <strong>2. Review the plan in terminal 2.</strong> Check the address, the allowed script,
          the name and the expected greeting. The preview sends no requests.
        </p>
        <Preview example="browser" />
        <p>
          <strong>3. Run the test.</strong> If you approve, replace <code>REVIEWED_SHA256</code>{' '}
          with the full SHA-256 from the greeting preview. The <code>--save</code> flag keeps a
          local report.
        </p>
        <Code label="Terminal 2 — Test the greeting" text={cli + ' test ' + greeting} />
        <p>
          Expect <strong>NOT READY</strong> and <code>TEXT_MISMATCH</code> at step 3. That’s the
          bug. Keep the run ID and the plan’s SHA-256 for the retest.
        </p>
      </section>

      <section id="reports">
        <h2>Read a report and retest</h2>
        <p>
          Try a sample first. Choose <strong>Try a failed order</strong> in the viewer. The café
          couldn’t add milk at step 7. Choose <strong>See the fix</strong> to compare three
          confirmed results with four after the fix.
        </p>
        <div className="actions">
          <Link href="/reports" className="button">
            Open report viewer
          </Link>
          <a href={source + 'engine/README.md'} className="text-link">
            CLI reference <Chevron external />
          </a>
        </div>
        <h3>Check your own result</h3>
        <ol>
          <li>
            In the test folder, find <code>.brewqa/runs/RUN_ID/summary.json</code>. Use the ID
            printed when you saved the report. Open that original file in the viewer, or use{' '}
            <code>report.html</code> offline.
          </li>
          <li>
            Compare <strong>Expected</strong> with <strong>Actual</strong>. A page can return 200
            and still show the wrong greeting. Open <strong>How to retest a check</strong> to choose
            a check and copy a request for a trusted teammate.
          </li>
          <li>
            After the fix, review the same plan and save a new report. Choose{' '}
            <strong>Compare a retest</strong> and open the new summary. If you opened the newer file
            first, use <strong>Compare reports</strong> and choose the earlier file.
          </li>
        </ol>
        <p>
          Each version 1 summary can be up to 64 KiB. Both stay in this tab. Only the repeated
          checks have new results. Use the earlier run to retest any other failures.
        </p>
        <details>
          <summary>What does the verdict mean?</summary>
          <p>
            <strong>NOT READY</strong> means a required check failed.
          </p>
          <p>
            <strong>INCOMPLETE</strong> means a required result is missing or the run stopped early.
          </p>
          <p>
            <strong>REVIEW</strong> means an optional check needs attention or no check was
            required.
          </p>
          <p>
            <strong>PASSED CHECKED SCOPE</strong> covers only the checks listed in this report.
          </p>
        </details>
        <p>
          <strong>Retest the greeting.</strong> Stop the broken example in terminal 3 with Ctrl+C.
          Start the corrected version on the same port.
        </p>
        <Code label="Terminal 3 — Fixed greeting" text="node fixtures/browser/serve.mjs clean" />
        <p>
          In terminal 2, replace <code>RUN_ID</code> with the failed run’s ID. Leave the original
          plan unchanged. If the expectation changed, review a new plan and start a full test.
        </p>
        <Code
          label="Terminal 2 — Review the greeting retest"
          text={
            cli +
            ' connect ' +
            planArgs('browser') +
            ' --target ' +
            browser.target +
            ' --browser chrome --run RUN_ID --only greeting'
          }
        />
        <p>
          Open the private link on this computer. Check the earlier run ID and the three greeting
          steps. If you agree, allow the visit and Chrome, choose{' '}
          <strong>Save a local report</strong>, then <strong>Approve and run</strong>. Compare the
          new summary with the failed run. The greeting should now pass. Stop the example with
          Ctrl+C in terminal 3.
        </p>
        <details>
          <summary>Retest entirely in the terminal</summary>
          <p>
            Use this alternative with the original, reviewed fingerprint and run ID. Check the
            requested access before you run it.
          </p>
          <Code
            label="Terminal 2 — Retest the failed check"
            text={cli + ' retest ' + greeting + ' --run RUN_ID --only greeting'}
          />
        </details>
        <p>
          For a longer example, the{' '}
          <a href={source + 'engine/README.md#test-a-two-page-journey'}>
            Americano 1.2 walkthrough
          </a>{' '}
          follows a link, selects decaf and checks the milk option.
        </p>
      </section>

      <section id="workflows">
        <h2>The page opened. Did the order work?</h2>
        <p>
          The menu and order page both return HTTP 200. Then the shop shows “Decaf with milk”
          alongside “Milk is unavailable”. BrewQA stops at the warning, even though the drink looks
          right.
        </p>
        <ol>
          <li>Open the menu and look for “Customize your coffee”.</li>
          <li>Follow the link. The drink starts as “Regular”.</li>
          <li>Choose decaf. Check that the summary changes to “Decaf”.</li>
          <li>Add milk. Expect “Decaf with milk” with no order error.</li>
        </ol>
        <details>
          <summary>Try the order and retest the fix</summary>
          <p>
            Use two terminals at the project root. Stop any earlier practice server with Ctrl+C.
            This example never places a real order.
          </p>
          <Code
            label="Start the broken shop in terminal 1"
            text="node fixtures/browser/serve.mjs buggy"
          />
          <Preview example="workflow" />
          <p>
            In terminal 2, review the four text checks and the error marker <code>order-error</code>
            . If you agree, replace <code>REVIEWED_SHA256</code> with the preview’s fingerprint.
          </p>
          <Code label="Check the order in terminal 2" text={cli + ' test ' + order} />
          <p>
            Expect <strong>3 of 4 confirmed</strong>. Step 7 shows <code>SCREEN_ERROR</code>. Keep
            the run ID. Stop the shop with Ctrl+C and start the fixed version.
          </p>
          <Code
            label="Start the fixed shop in terminal 1"
            text="node fixtures/browser/serve.mjs clean"
          />
          <p>
            Use the same fingerprint and replace <code>RUN_ID</code> with the failed run’s ID.
          </p>
          <Code
            label="Retest the order in terminal 2"
            text={cli + ' retest ' + order + ' --run RUN_ID --only customize'}
          />
          <p>
            In the <Link href="/reports">report&nbsp;viewer</Link>, open the failed summary, choose{' '}
            <strong>Compare a retest</strong> and open the new summary. Look for{' '}
            <strong>4 of 4 confirmed</strong>. Stop the shop with Ctrl+C.
          </p>
        </details>
        <p>
          For your own app,{' '}
          <a href={source + 'docs/testing/rendered-workflows.md'}>
            choose text that proves each step worked
          </a>{' '}
          and ask a developer to identify the error panel that should stop the check.
        </p>
      </section>

      <section id="recording">
        <h2>Record and replay an order</h2>
        <p>
          Add milk first, then switch to decaf. On the next visit, BrewQA checks each control before
          repeating your choice.
        </p>
        <ol>
          <li>Choose actions by number in the terminal. BrewQA runs them in a fresh browser.</li>
          <li>Review the steps in order. The recording leaves out field values and page text.</li>
          <li>Approve the replay only if the steps look right. Expect “Decaf with milk”.</li>
        </ol>
        <details>
          <summary>Record a practice order</summary>
          <p>
            Use two terminals at the project root. Stop any earlier practice server first. The menu
            uses sample data. No order leaves your computer.
          </p>
          <Code label="Start the shop in terminal 1" text="node fixtures/browser/serve.mjs clean" />
          <Preview example="recording" />
          <p>
            In terminal 2, check the two choices and the expected drink. If you agree, replace{' '}
            <code>MENU_SHA256</code> with the preview’s fingerprint.
          </p>
          <Code
            label="Start recording in terminal 2"
            text={cli + ' record ' + practice + ' --approve MENU_SHA256 --save'}
          />
          <p>
            Enter <strong>2</strong> to add milk, <strong>1</strong> to change the blend and{' '}
            <strong>0</strong> to finish. Press Enter after each number. Use <strong>q</strong> to
            discard the visit. You have three minutes. Keep the recording ID.
          </p>
          <p>
            Replace <code>RECORDING_ID</code> with that 32-character ID. This review stays offline.
          </p>
          <Code
            label="Review the recording"
            text={cli + ' plan ' + planArgs('recording') + ' --recording RECORDING_ID'}
          />
          <p>
            Check that “Add milk” comes first. Use the same ID and replace{' '}
            <code>REPLAY_SHA256</code> with the new fingerprint marked <strong>Replay</strong>.
          </p>
          <Code
            label="Replay the reviewed steps"
            text={
              cli +
              ' replay ' +
              practice +
              ' --recording RECORDING_ID --approve REPLAY_SHA256 --save'
            }
          />
          <p>
            Open the run’s <code>summary.json</code> in the{' '}
            <Link href="/reports">report&nbsp;viewer</Link>. Look for{' '}
            <strong>2 of 2 confirmed</strong>. Stop the shop with Ctrl+C.
          </p>
          <p>
            Now try a shop that has replaced “Milk” with “Oat milk”. Start it in terminal 1 and
            repeat the replay command in terminal 2.
          </p>
          <Code label="Start the changed shop" text="node fixtures/browser/serve.mjs changed" />
          <p>
            Expect <strong>Blocked at step 2 of 4</strong> in the new report. BrewQA left the
            renamed checkbox alone. Stop the shop with Ctrl+C.
          </p>
        </details>
        <p>
          If a control changes, check its purpose with your developer. Follow the{' '}
          <a href={source + 'docs/testing/record-replay.md'}>recording&nbsp;guide</a> to retest a
          fix or record a new visit.
        </p>
      </section>

      <section id="forms">
        <h2>Which fields can a visitor see?</h2>
        <p>
          Start with the screen in front of you. Ask for a list of visible fields and which ones are
          required. BrewQA can flag a missing label without copying anyone’s answers.
        </p>
        <p>
          In our <a href={source + 'projects/README.md'}>invoice example</a>, one item showed{' '}
          <strong>26 fields</strong>. Adding a second item raised that to <strong>32</strong>.
          Removing it brought the count back to 26. We also checked that the first description
          stayed intact.
        </p>
        <details>
          <summary>Try it with two coffee options</summary>
          <p>
            Start the sample on port 4173 if it’s stopped. In a second terminal, preview the check.
            Look for <code>{formPlan.tasks[0]!.path}</code> with <code>audit</code> set to{' '}
            <code>true</code>. This plan makes no choices and submits nothing.
          </p>
          <Code label="Start the coffee example" text="node fixtures/browser/serve.mjs clean" />
          <Code label="Preview the field check" text={cli + ' plan' + formArgs} />
          <p>
            If you approve, replace <code>REVIEWED_SHA256</code> with this preview’s fingerprint.
            The following command uses an installed copy of Chrome.
          </p>
          <Code
            label="List the visible fields"
            text={
              cli +
              ' test' +
              formArgs +
              ' --target ' +
              formPlan.target +
              ' --profile americano --browser chrome --approve REVIEWED_SHA256 --forms'
            }
          />
          <p>
            Expect a selection list for the blend and a checkbox for milk. Both appear as
            “Standalone” because the page has no surrounding form. Stop the sample with Ctrl+C.
          </p>
        </details>
        <p>
          If the next question depends on an answer, describe what should change. BrewQA can suggest
          made-up answers and explain why they fit. It asks you to decide on private details or
          choices that affect the next screen.
        </p>
        <details>
          <summary>What changes if I choose email delivery?</summary>
          <ol>
            <li>
              <strong>Start with pickup.</strong> The coffee tasting asks for a guest count and a
              delivery method. Groups can have 2, 4 or 6 guests, so BrewQA suggests 2.
            </li>
            <li>
              <strong>Choose email.</strong> An address becomes required. The browser should flag
              both an empty box and an incomplete address.
            </li>
            <li>
              <strong>Go back from review.</strong> Check that the invented address{' '}
              <code>sam@example.test</code> is still there.
            </li>
          </ol>
          <p>
            Start the example if it’s stopped. In a second terminal, preview this first visit to{' '}
            <code>{tasting.tasks[0]!.path}</code>. It makes no choices. If you approve it, replace{' '}
            <code>REVIEWED_SHA256</code> with the fingerprint from this preview.
          </p>
          <Code label="Start the tasting example" text="node fixtures/browser/serve.mjs clean" />
          <Code label="Preview the tasting form" text={cli + ' plan' + tastingArgs} />
          <Code
            label="Suggest answers without typing"
            text={
              cli +
              ' test' +
              tastingArgs +
              ' --target ' +
              tasting.target +
              ' --profile americano --browser chrome --approve REVIEWED_SHA256 --suggest'
            }
          />
          <p>
            To try the steps above, review the second plan separately. Its final confirmation needs
            explicit permission to run the local form handler. No booking is sent.
          </p>
          <Preview example="tasting" />
          <p>
            <a href={source + 'docs/testing/form-journeys.md'}>Follow the tasting walkthrough</a> to
            run the approved steps and read the field changes.
          </p>
        </details>
        <p>
          <a href={source + 'docs/testing/form-discovery.md'}>Read the field guide</a> to see what
          hidden and omitted counts mean.
        </p>
      </section>

      <section id="rules">
        <h2>Should a group of three get through?</h2>
        <p>
          The tasting accepts groups of 2, 4 or 6. Tell BrewQA which examples should work, which
          should fail and what to check at each limit.
        </p>
        <ul>
          <li>
            <strong>Valid.</strong> Choose 4 guests. The review should say “4 guests, pickup”.
          </li>
          <li>
            <strong>Invalid.</strong> Try 3. The field should flag a number between allowed values.
            That rejection counts as a pass.
          </li>
          <li>
            <strong>Boundary.</strong> Try 2 and 6 separately. Neither should show a field error.
          </li>
        </ul>
        <details>
          <summary>Try all four cases locally</summary>
          <p>
            Start the practice page in one terminal, then preview the plan in another. Each case
            starts fresh. No booking is sent.
          </p>
          <Code label="Start the practice page" text="node fixtures/browser/serve.mjs clean" />
          <Preview example="rules" />
          <p>
            Check the answers and expected results. If you agree, replace{' '}
            <code>REVIEWED_SHA256</code> with the fingerprint from this preview.
          </p>
          <Code
            label="Check group sizes in Chrome"
            text={
              cli +
              ' test ' +
              planArgs('rules') +
              ' --target ' +
              rulePlan.target +
              ' --profile americano --browser chrome --approve REVIEWED_SHA256 --save'
            }
          />
          <p>
            Open the saved <code>summary.json</code> in the{' '}
            <Link href="/reports">report&nbsp;viewer</Link>. Compare Expected and Actual. “Not
            checked” means the comparison never finished. Stop the practice page with Ctrl+C.
          </p>
        </details>
        <p>
          <a href={source + 'docs/testing/business-rules.md'}>Write your own examples</a> for a
          discount limit, a minimum name length or another rule you know.
        </p>
      </section>

      <section id="app">
        <h2>Check login and API access</h2>
        <p>
          The Americano 1.3 example builds and starts a menu app on port 4174. A visitor gets a 401.
          A temporary user signs in, moves decaf to the top and reads back the change. After
          sign-out, an anonymous request must get 401 again.
        </p>
        <Preview example="app" />
        <p>
          Review the scripts first. They run with your permissions. To build and start the app,
          supply <code>--allow-build</code>, <code>--allow-start</code> and the full Node path with{' '}
          <code>--node</code>. Use <code>--allow-auth</code> for sign-in and sign-out, and{' '}
          <code>--allow-write</code> to update the menu.
        </p>
        <p>
          Follow the <a href={source + 'docs/testing/app-checks.md'}>eight-step menu example</a> to
          create a disposable test account. Keep real credentials out of plans and chats.
        </p>
      </section>

      <section id="visual">
        <h2>Compare a receipt screenshot</h2>
        <p>
          Start the clean example in terminal 3 if it’s stopped. In terminal 2, preview the
          Americano 1.4 plan. It checks for “Order ready” on a sample receipt and looks for six page
          issues, including broken images and missing labels.
        </p>
        <Code label="Terminal 3 — Sample receipt" text="node fixtures/browser/serve.mjs clean" />
        <Preview example="visual" />
        <p>
          Use synthetic data. Screenshots can reveal private details. To save a reference, review
          the page and replace <code>CAPTURE_DIGEST</code> with this plan’s SHA-256 only if you
          approve the capture.
        </p>
        <Code
          label="Terminal 2 — Save a reference image"
          text={
            cli +
            ' test ' +
            planArgs('visual') +
            ' --target ' +
            visualPlan.target +
            ' --approve CAPTURE_DIGEST --profile americano --browser chrome --allow-screenshots --save'
          }
        />
        <p>
          Open the screenshot in the saved HTML report. The{' '}
          <a href={source + 'docs/testing/visual-checks.md'}>comparison walkthrough</a> uses its
          image hash and run ID to catch a color change. The{' '}
          <Link href="/reports">report&nbsp;viewer</Link> checks each PNG you choose against the
          summary. Stop the example with Ctrl+C when you finish.
        </p>
      </section>

      <section id="security">
        <h2>Who can read a private receipt?</h2>
        <p>
          In the <Link href="/dashboard#security">security example</Link>, the owner gets the
          receipt and a second person is turned away. Switch to the request limit to see why a
          blocked request needs more context.
        </p>
        <p>
          After <a href="#install">local setup</a>, try these invented observations. The file
          records two allowed requests and a third refusal. Supply the agreed limit of two so BrewQA
          can compare them. The reviewer reads the named files offline.
        </p>
        <Code
          label="Review the sample observations"
          text={cli + ' security --root ../fixtures/security --controls controls.json --limit 2'}
        />
        <p>
          Expect <strong>CHECKED</strong> for the selected comparisons. Follow the{' '}
          <a href={source + 'docs/testing/security-review.md'}>security walkthrough</a> to review
          selected source files, browser files and package reports. Keep private files on your
          computer and confirm any warnings with your team.
        </p>
      </section>

      <section id="readiness">
        <h2>What still needs checking before release?</h2>
        <p>
          Compare the <Link href="/dashboard#readiness">two release examples</Link>. Four pages can
          open successfully while the checkout still needs testing. Start with the empty checklist
          from the BrewQA folder after <a href="#install">local setup</a>.
        </p>
        <Code label="Show missing evidence" text={cli + ' readiness --root ..'} />
        <p>
          Expect <strong>INCOMPLETE</strong>. Follow the{' '}
          <a href={source + 'docs/testing/production-readiness.md'}>release walkthrough</a> to pair
          saved runs with their original plans. <strong>NOT READY</strong> means a blocker needs
          attention. <strong>REVIEW</strong> still needs a person to check the build, settings,
          stored data, outside services and recovery.
        </p>
      </section>

      <section id="assistants">
        <h2>Ask an assistant to draft checks</h2>
        <p>
          Try these commands first. They check your setup, list pages and propose two tests without
          contacting the site or saving a plan.
        </p>
        <Code
          label="Find pages and draft a plan"
          text={
            cli +
            ' doctor --root ../apps/web\n' +
            cli +
            ' discover --root ../apps/web\n' +
            cli +
            ' draft --root .. --package apps/web --target ' +
            http.target +
            ' --path / --path /docs'
          }
        />
        <p>
          Connect an assistant using the <a href={source + 'plugins/README.md'}>MCP setup guide</a>.
          Start with inspection only. Ask it to use <code>brewqa_discover</code> and{' '}
          <code>brewqa_draft</code>. Review the plan, address and actions before granting permission
          to run. Your assistant may send tool results to its provider.
        </p>
        <details>
          <summary>Which clients have been tested?</summary>
          <p>
            The local Codex integration caught a bug and verified the fix. Claude Code and Gemini
            CLI connected to BrewQA. The Grok Build terminal loaded Cursor’s project settings and
            listed all ten tools. Cursor desktop and Codex Cloud remain unverified.
          </p>
        </details>
      </section>

      <section id="benchmarks">
        <h2>Measure test speed</h2>
        <p>
          The HTTP benchmark starts its own local example. For the browser benchmark, use an
          installed copy of Chrome, Chromium or Edge on Windows or Linux.
        </p>
        <Code label="HTTP benchmark" text="pnpm --silent benchmark" />
        <Code label="Chrome benchmark" text="pnpm --silent benchmark --browser chrome" />
        <p>
          Each command prints JSON for five cold and twenty warm trials. Check failures first.
          Compare the median (p50) and the slower end (p95) of each group. Every browser run starts
          a fresh profile and samples CPU and memory separately for BrewQA, the browser and its
          helpers. See the <a href={source + 'benchmarks/README.md'}>benchmark guide</a>.
        </p>
      </section>
    </Guide>
  );
}
