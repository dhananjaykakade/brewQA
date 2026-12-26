/**
 * The home page starts with questions a person can test, such as whether a page opens or a form
 * gives the right reply. Its examples use local demonstration data.
 *
 * @see https://nextjs.org/docs/app
 */

import { Chevron, Play } from './components/icons';
import { CardContainer } from './components/3d-card';
import { Compare } from './components/compare';
import { Demo } from './components/demo';
import Image from 'next/image';
import Link from 'next/link';
import { PageCheck } from './components/page-check';

/** Connect each testing question to a concrete explanation and a section of the guides. */
const checks = [
  [
    'Do my pages open?',
    'Check that visitors get the page they expect. You can even check that a missing link shows a helpful “not found” response.',
    '/docs#http',
    'Check a page',
  ],
  [
    'Can people complete a task?',
    'Test a form, follow a link or choose an option in a fresh browser. Check what someone sees after each action.',
    '/docs#browser',
    'Try a browser check',
  ],
  [
    'Does sign-in work?',
    'Start a test app on your computer, sign in with a test account and make sure private pages stay protected after sign-out.',
    '/docs#app',
    'Test sign-in',
  ],
  [
    'Can I use my AI assistant?',
    'Ask your assistant to suggest checks for the pages it finds. Review the plan and choose what BrewQA can run.',
    '/docs#assistants',
    'See assistant support',
  ],
  [
    'What changed after a fix?',
    'Save a report and repeat the failed check with the steps it depends on. Open both reports locally to compare results.',
    '/reports',
    'Open the report viewer',
  ],
] as const;

/**
 * Bring together the greeting exercise, page status example, receipt comparison and links to
 * local testing instructions.
 */
export default function Home() {
  return (
    <>
      <section className="hero" aria-labelledby="headline">
        <div className="welcome shell">
          <div className="intro">
            <h1 id="headline">
              You vibe.
              <br />
              We{' '}
              <span>
                verify.
                <svg viewBox="0 0 320 20" preserveAspectRatio="none" aria-hidden="true">
                  <path d="M3 16 Q126 -5 245 3 Q341 9 311 14 Q186 3 6 20Z" fill="currentColor" />
                </svg>
              </span>
            </h1>
            <p>Catch broken buttons, missing pages and layout&nbsp;changes on your own computer.</p>
            <div className="actions">
              <a className="button" href="#demo">
                <Play /> Try the demo
              </a>
              <Link className="text-link guide-link" href="/docs">
                <svg
                  aria-hidden="true"
                  width="20"
                  height="20"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  strokeWidth="1.8"
                  strokeLinejoin="round"
                >
                  <path d="M12 6Q8 3 2 5v14q6-2 10 1 4-3 10-1V5q-6-2-10 1v14" />
                </svg>
                Read the guide
              </Link>
            </div>
          </div>
          <div className="showpiece">
            <CardContainer>
              <Image
                src="/brewqa.webp"
                width={2172}
                height={724}
                alt="A blue BrewQA cup with a checkmark in the foam, between two keyboard keys"
                unoptimized
                preload
              />
            </CardContainer>
            <a className="pin visual-pin" href="#compare">
              <svg
                width="20"
                height="20"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <path d="M3 8V4h4m10 0h4v4m0 8v4h-4M7 20H3v-4" />
                <path d="M5 12Q12 3 19 12Q12 21 5 12Z" />
                <circle cx="12" cy="12" r="1.6" fill="currentColor" stroke="none" />
              </svg>
              Visual checks <Chevron />
            </a>
            <Link className="pin click-pin" href="/docs#browser">
              <svg
                width="20"
                height="20"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <path d="m8 8 13 5-5 2-2 6L8 8Zm-5 3H1m4-6L3 3m8 0V1m4 4 2-2M5 15l-2 2" />
              </svg>
              Click tests <Chevron />
            </Link>
          </div>
        </div>
        <div className="try-check shell" id="check">
          <PageCheck />
        </div>
      </section>
      <Demo />
      <section id="compare" className="visual-demo shell split" aria-labelledby="compare-title">
        <div>
          <h2 id="compare-title">Spot the difference.</h2>
          <p className="lead">
            The café’s order button still works, but it changed from green to red. Drag the divider
            to compare the screenshots.
          </p>
          <p>
            Pick a screenshot you trust. BrewQA checks the next one against it and highlights the
            pixels that changed.
          </p>
          <Link className="text-link" href="/docs#visual">
            Try a visual check <Chevron />
          </Link>
        </div>
        <Compare />
      </section>
      <section aria-labelledby="workflow" className="workflow">
        <div className="shell split">
          <div>
            <h2 id="workflow">What can I check?</h2>
            <p className="lead">
              Your app, test data and saved reports stay in your workspace. You choose which checks
              to run.
            </p>
            <Link className="text-link" href="/dashboard">
              Open testing dashboard <Chevron />
            </Link>
          </div>
          <div className="details">
            {checks.map(([question, answer, href, label], index) => (
              <details key={href} name="checks" open={index === 0}>
                <summary>{question}</summary>
                <p>{answer}</p>
                <Link className="text-link" href={href}>
                  {label} <Chevron />
                </Link>
              </details>
            ))}
          </div>
        </div>
      </section>
      <section className="setup" aria-labelledby="setup-title">
        <div className="shell">
          <div>
            <h2 id="setup-title">Read your first report.</h2>
            <p className="lead">
              Open the sample or choose a saved report. Your files stay on this device.
            </p>
          </div>
          <div className="actions">
            <Link className="button" href="/reports">
              Open report viewer
            </Link>
            <Link className="text-link" href="/docs#install">
              Set up BrewQA <Chevron />
            </Link>
          </div>
        </div>
      </section>
    </>
  );
}
