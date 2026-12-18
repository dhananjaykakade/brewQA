/**
 * This guide follows a first contribution from describing a problem to opening a pull request.
 * It includes the local checks needed before review.
 *
 * @see https://nextjs.org/docs/app
 */

import { repository, source } from '../components/links';
import { Code } from '../components/copy';
import { Guide } from '../components/guide';
import Link from 'next/link';
import type { Metadata } from 'next';

/** Describe the contribution guide in the browser and in search results. */
export const metadata: Metadata = {
  title: 'Contributing',
  description:
    'Report a confusing step, set up a local copy of BrewQA and check your first change before opening a pull request.',
};

/**
 * Present setup instructions, safe reporting links and the commands to verify an example
 * contribution.
 */
export default function Contributing() {
  return (
    <Guide
      title="Contributing"
      sections={[
        ['first', 'First contribution'],
        ['issues', 'Report a problem'],
        ['setup', 'Local setup'],
        ['checks', 'Test your change'],
        ['review', 'Pull request'],
      ]}
    >
      <section id="first">
        <h1>Contributing to BrewQA</h1>
        <p className="lead">You can help by pointing out a confusing instruction.</p>
        <p>
          Pick one of the <Link href="/examples">examples</Link> and read it as a first-time user.
          Where did you pause? Suggest a sentence that would have helped. You can do this without
          installing anything.
        </p>
        <div className="actions">
          <a className="button" href={repository + '/issues'}>
            Browse GitHub issues
          </a>
          <Link className="text-link" href="/code-of-conduct">
            Code of conduct
          </Link>
        </div>
      </section>

      <section id="issues">
        <h2>Report a problem</h2>
        <p>
          For a suspected vulnerability, follow the{' '}
          <a href={source + 'SECURITY.md'}>private reporting instructions</a>. Use made-up data and
          remove names, tokens and private paths from anything you share.
        </p>
        <p>
          For a bug, search existing issues first. Add details to a matching report or{' '}
          <a href={repository + '/issues/new/choose'}>open an issue</a>. Include the page or
          command, the shortest steps to reproduce it, what you expected and what happened. Mention
          your operating system and relevant versions.
        </p>
        <p>For a new feature, discuss who needs it and how to tell it works before writing code.</p>
      </section>

      <section id="setup">
        <h2>Set up a local copy</h2>
        <p>
          Use Git, Node.js 24, pnpm 10.15.1 and Go 1.26.12 or a newer patched release. Review the{' '}
          <a href={source + 'docs/development/development-workflow.md'}>Git hooks</a> that run
          checks when you commit and push. If you lack write access, fork BrewQA on GitHub and use
          your fork’s URL in the first command.
        </p>
        <Code
          label="Start a documentation branch"
          text={`git clone --branch main ${repository}.git
cd brewQA
git switch -c docs/report-example
pnpm install --frozen-lockfile
git config --local --get core.hooksPath`}
        />
        <p>
          The last command should print <code>.husky/_</code>. See the{' '}
          <a href={source + 'INSTRUCTIONS.md'}>setup instructions</a> for troubleshooting.
        </p>
      </section>

      <section id="checks">
        <h2>Test your change</h2>
        <p>
          For example, clarify the sample report in <code>apps/web/app/docs/page.tsx</code>. Run{' '}
          <code>pnpm dev</code> and open <code>/docs</code> at the address it prints. Check that
          readers can tell why the missing page passes when the expected status is 404. Stop the
          preview with <kbd>Ctrl</kbd> + <kbd>C</kbd> before verifying.
        </p>
        <p>
          For behavior changes, add a regression test and cover both success and rejection. See the{' '}
          <Link href="/packages">package guide</Link> for JavaScript test examples.
        </p>
        <Code
          label="Check the repository and review edits"
          text={'pnpm verify\ngit status --short\ngit diff\ngit diff --check'}
        />
        <p>
          Stage only the files you reviewed. Check the staged changes with{' '}
          <code>git diff --cached</code> and <code>git diff --cached --check</code>.
        </p>
      </section>

      <section id="review">
        <h2>Open a pull request</h2>
        <p>
          Use a Conventional Commit subject such as <code>docs(web): explain the expected 404</code>{' '}
          for both the commit and pull request title. Push your branch only after checks pass and{' '}
          <code>git status --short</code> lists no changes.
        </p>
        <p>
          Target BrewQA’s <code>main</code> branch. Fill in the{' '}
          <a href={source + '.github/PULL_REQUEST_TEMPLATE.md'}>pull request template</a> with test
          results, any skipped checks and why, and any changes to privacy or permissions. Wait for
          review and the Windows, Linux and security checks. Never bypass hooks or push directly to{' '}
          <code>main</code>.
        </p>
      </section>
    </Guide>
  );
}
