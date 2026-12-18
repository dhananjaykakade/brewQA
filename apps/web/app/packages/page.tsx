/**
 * A package is an installable bundle. This guide shows how to check the local archive, install
 * it for development and try the example tests.
 *
 * @see https://nextjs.org/docs/app
 * @see https://docs.npmjs.com/cli/v11/configuring-npm/package-json
 */

import { Code } from '../components/copy';
import { Guide } from '../components/guide';
import Link from 'next/link';
import type { Metadata } from 'next';
import { source } from '../components/links';

/** Describe the package guide for browsers and search results. */
export const metadata: Metadata = {
  title: 'Packages',
  description:
    'Verify and install the private @brewqa/test archive, check a local page and troubleshoot failed assertions in Node.js.',
};

/**
 * Use the local development archive's exact name in the setup commands so readers can find it
 * in the build folder.
 */
const archive = 'brewqa-test-0.1.0-dev.tgz';

/**
 * Walk through building, verifying and installing the package, then explain the checks a
 * project can call.
 */
export default function Packages() {
  return (
    <Guide
      title="Packages"
      sections={[
        ['install', 'Choose a package'],
        ['archive', 'Get the archive'],
        ['verify', 'Check the file'],
        ['project', 'Install locally'],
        ['test', 'Run a test'],
        ['assertions', 'Assertions'],
        ['errors', 'Common errors'],
        ['cli', 'CLI only'],
      ]}
    >
      <section id="install">
        <h1>Use BrewQA in Node.js tests</h1>
        <p className="lead">
          Use <code>@brewqa/test</code> to check a local site from JavaScript or TypeScript.
        </p>
        <p>
          This private preview includes the command-line tool (CLI). Install it from a local archive
          with npm and Node.js 24 or 22.x (22.13 or later). There’s no public npm release.
        </p>
        <div className="actions">
          <a className="button" href="#archive">
            Install @brewqa/test
          </a>
          <a className="text-link" href="#cli">
            I only need the CLI
          </a>
        </div>
      </section>

      <section id="archive">
        <h2>1. Get the archive</h2>
        <p>
          If you already have <code>{archive}</code> and a trusted copy of its{' '}
          <code>SHA256SUMS</code> file, <a href="#verify">check the file</a>. Otherwise, follow the{' '}
          <Link href="/docs#install">source setup</Link> and build from the reviewed BrewQA folder.
        </p>
        <Code label="Build the packages" text="pnpm package:native" />
        <p>
          The command prints a folder under <code>packages/npm/dist/</code>. Replace{' '}
          <code>BUILD_DIRECTORY</code> with that full path to test the build offline.
        </p>
        <Code label="Test the local build" text={'pnpm check:npm --from "BUILD_DIRECTORY"'} />
        <p>
          Look for <code>Verified 14 SHA-256 digests</code>. For the CLI alone, skip to{' '}
          <a href="#cli">platform selection</a>.
        </p>
      </section>

      <section id="verify">
        <h2>2. Check the file</h2>
        <details>
          <summary>Starting with an empty folder?</summary>
          <p>
            Make a new folder for your test project. Save this file in it, then open a terminal in
            the same folder.
          </p>
          <Code label="package.json" text={'{ "name": "brewqa-practice", "private": true }'} />
        </details>
        <p>
          In your project, create <code>vendor/</code> beside <code>package.json</code>. Copy{' '}
          <code>{archive}</code> into it. From the project root, calculate the file’s SHA-256
          checksum.
        </p>
        <Code
          label="Read the archive checksum"
          text={`node -p "require('node:crypto').createHash('sha256').update(require('node:fs').readFileSync(process.argv[1])).digest('hex')" ./vendor/${archive}`}
        />
        <p>
          Compare all 64 characters with the line for this filename in the trusted{' '}
          <code>SHA256SUMS</code>. If they differ, stop and get a fresh copy from the reviewed
          build.
        </p>
      </section>

      <section id="project">
        <h2>3. Install in your project</h2>
        <p>
          The archive includes the native program, so you can run it without Go. If PowerShell
          blocks <code>npm</code>, use <code>npm.cmd</code>.
        </p>
        <Code
          label="Install for development"
          text={`npm install --save-dev --offline --ignore-scripts --no-audit --no-fund ./vendor/${archive}`}
        />
        <p id="version">
          Check your version. Expect <code>brewqa 0.1.0-dev</code>.
        </p>
        <Code
          label="Windows PowerShell"
          text={String.raw`.\node_modules\.bin\brewqa.cmd --version`}
        />
        <Code label="Linux or macOS" text="./node_modules/.bin/brewqa --version" />
        <details>
          <summary>How do I reinstall with npm ci?</summary>
          <p>
            Keep the archive at the path recorded in <code>package-lock.json</code>. For an offline
            install, your project’s other dependencies must already be cached.
          </p>
        </details>
      </section>

      <section id="test">
        <h2>4. Run a test</h2>
        <p>
          Start your own test site or use the <Link href="/examples#run">practice site</Link>. Save
          this file in the project root and change the port to match your site.
        </p>
        <Code
          label="site.test.mjs"
          text={`import { test } from 'node:test';
import { expectStatus } from '@brewqa/test';

test('home page opens', async () => {
  await expectStatus({ target: 'http://127.0.0.1:3000' });
});`}
        />
        <Code label="Run with Node.js" text="node --test site.test.mjs" />
        <p>
          The test passes when <code>/</code> returns HTTP 200.{' '}
          <Link href="/examples#status">Try an expected 404</Link>.
        </p>
      </section>

      <section id="assertions">
        <h2>Choose an assertion</h2>
        <p>
          Use <code>await</code> so your test runner catches failures. The same calls work in
          Node.js tests with Vitest, Jest or Playwright Test.
        </p>
        <ul>
          <li>
            <code>expectStatus</code> sends one GET with a five-second deadline. It never follows
            redirects. Set <code>path</code> and <code>expectedStatus</code> to check another route.
          </li>
          <li>
            <code>expectPlan</code> runs a <Link href="/examples#plan">reviewed plan</Link>. Pass
            the project root, plan file, exact target and approved SHA-256. Set{' '}
            <code>save: true</code> to keep a local report.
          </li>
          <li>
            <code>expectRetest</code> repeats <Link href="/examples#retest">selected checks</Link>{' '}
            and their prerequisites. Add <code>run</code> (the saved run ID) and <code>only</code>{' '}
            (the task IDs) to your original options.
          </li>
        </ul>
        <details>
          <summary>Browser checks and permissions</summary>
          <p>
            Use the <code>americano</code> profile with a separately installed Chrome, Chromium or
            Edge browser. Screenshots require <code>save: true</code> and{' '}
            <code>allowScreenshots: true</code>. The JavaScript API cannot authorize builds, app
            startup, sign-in or changes to app data.
          </p>
          <p>
            See the <a href={source + 'packages/npm/TESTING.md'}>testing guide</a> and{' '}
            <a href={source + 'packages/npm/assertions.d.mts'}>TypeScript definitions</a>.
          </p>
        </details>
      </section>

      <section id="errors">
        <h2>Understand a failure</h2>
        <p>
          A <code>STATUS_MISMATCH</code> can read “Expected HTTP 200, received 404.” Check the route
          and your app logs before changing the expected status.
        </p>
        <details>
          <summary>Other BrewQAError codes</summary>
          <ul>
            <li>
              For <code>TARGET_DENIED</code>, use a local address like{' '}
              <code>http://127.0.0.1:3000</code>. Put the route in <code>path</code> without a query
              or fragment.
            </li>
            <li>
              For <code>APPROVAL_MISMATCH</code>, check the exact address and preview the plan
              again. Review every change before updating the approved hash.
            </li>
            <li>
              For <code>INSTALLATION_ERROR</code>, repeat <a href="#verify">step 2</a> before
              reinstalling. Never edit the embedded checksums.
            </li>
          </ul>
        </details>
      </section>

      <section id="cli">
        <h2>Install just the CLI</h2>
        <p>
          Skip this if you installed <code>@brewqa/test</code>. Both provide the same{' '}
          <code>brewqa</code> command. For a smaller install, use the launcher and one platform
          archive from the <a href="#archive">same verified build</a>.
        </p>
        <Code
          label="Identify your platform"
          text={`node -p "process.platform + '-' + process.arch"`}
        />
        <p>
          In an empty project with a private <code>package.json</code>, replace{' '}
          <code>linux-x64</code> with the result and <code>BUILD_DIRECTORY</code> with the full
          build path.
        </p>
        <Code
          label="Install both files for a local trial"
          text={
            'npm install --offline --ignore-scripts --no-audit --no-fund --no-save --no-package-lock "BUILD_DIRECTORY/brewqa-0.1.0-dev.tgz" "BUILD_DIRECTORY/brewqa-linux-x64-0.1.0-dev.tgz"'
          }
        />
        <p>
          Run the <a href="#version">version check</a> for your system. If the launcher reports
          “Missing optional dependency”, check the platform filename and install both files
          together.
        </p>
        <details>
          <summary>Which platforms have been tested?</summary>
          <p>
            The build includes Windows, Linux and macOS on x64 and arm64. Local install tests passed
            on Windows x64 and Linux x64 under WSL. The other four targets were built only. See the{' '}
            <a href={source + 'docs/integrations/npm-distribution.md'}>platform results</a>.
          </p>
        </details>
      </section>
    </Guide>
  );
}
