/**
 * The dashboard is a static starting point. For example, someone can choose
 * a form check without entering a project address or opening a report.
 * @see https://nextjs.org/docs/app
 */
import './dashboard.css';
import { checks } from './checks';
import Link from 'next/link';
import type { Metadata } from 'next';
import { Planner } from './planner';

/** The tab title identifies the dashboard independently of the report viewer. */
export const metadata: Metadata = {
  title: 'Testing dashboard',
  description:
    'Explore sample checks, review the permissions and copy a checklist for a local test.',
};

/**
 * Keep the checklist and guide links available even with JavaScript off.
 * For example, a reader can still find the permissions for form submissions.
 */
export default function Dashboard() {
  return (
    <section className="shell dashboard" aria-labelledby="dashboard-title">
      <div className="dashboard-head">
        <div>
          <h1 id="dashboard-title">Testing dashboard</h1>
          <p>Explore a sample and see what to approve before testing on your computer.</p>
        </div>
        <Link className="report-link" href="/reports" prefetch={false}>
          <svg
            aria-hidden="true"
            viewBox="0 0 24 24"
            width="20"
            height="20"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinejoin="round"
          >
            <path d="M3 18V5a1 1 0 0 1 1-1h5l3 3h7a1 1 0 0 1 1 1v3M3 19l2.5-8H22l-2.6 8.2a1 1 0 0 1-1 .8H4a1 1 0 0 1-1-1Z" />
          </svg>
          Open a report
        </Link>
      </div>
      <Planner />
      <noscript>
        <p>
          Use these checklists and local guides with JavaScript off. This page cannot run tests or
          grant access.
        </p>
        {checks.map((check) => (
          <section key={check.id} className="print-check">
            <h2>{check.question}</h2>
            <p>
              {check.prepare} {check.permission}
            </p>
            <Link href={'/docs#' + check.id}>{check.name} guide</Link>
          </section>
        ))}
      </noscript>
    </section>
  );
}
