/**
 * This page explains the community rules and how to raise a concern. Someone reporting an
 * incident can jump directly to the reporting section.
 *
 * @see https://nextjs.org/docs/app
 * @see https://docs.github.com/en/communities/maintaining-your-safety-on-github/reporting-abuse-or-spam
 */

import { Guide } from '../components/guide';
import Link from 'next/link';
import type { Metadata } from 'next';

/** Supply the page title and short description for browsers and search results. */
export const metadata: Metadata = {
  title: 'Code of conduct',
  description:
    'How to work with other BrewQA contributors, report a concern privately and understand how maintainers respond.',
};

/**
 * Organize expectations, reporting choices and the maintainer response in a guide with section
 * links.
 */
export default function CodeOfConduct() {
  return (
    <Guide
      title="Code of conduct"
      sections={[
        ['welcome', 'Our standard'],
        ['working-together', 'Working together'],
        ['report-a-concern', 'Report a concern'],
        ['how-maintainers-respond', 'Next steps'],
      ]}
    >
      <section id="welcome">
        <h1>Code of conduct</h1>
        <p className="lead">
          Everyone should feel safe asking questions and challenging a test result.
        </p>
        <p>
          This standard applies to everyone, including maintainers, in BrewQA issues, pull requests,
          reviews and project-related messages. It also applies when you represent BrewQA elsewhere.
        </p>
        <div className="actions">
          <a className="button" href="#report-a-concern">
            Report a concern
          </a>
        </div>
      </section>

      <section id="working-together">
        <h2>Working together</h2>
        <ul>
          <li>
            Welcome first-time contributors. Explain unfamiliar terms and give credit for ideas and
            fixes.
          </li>
          <li>
            Keep feedback specific. Try asking, “The login test still passes with the wrong
            password. Could we check the error message too?”
          </li>
          <li>
            Use made-up accounts in examples. Remove personal details and secrets from screenshots
            before sharing them.
          </li>
          <li>Respect requests to stop a conversation or move on.</li>
        </ul>
        <p>
          Personal attacks, discrimination, harassment, threats and unwanted sexual attention are
          unacceptable. Never publish someone’s private information without consent or retaliate
          against anyone who raises a concern or helps with a review.
        </p>
      </section>

      <section id="report-a-concern">
        <h2>Report a concern</h2>
        <p>
          You can report something you experienced or witnessed. You do not have to contact the
          person involved. Keep details out of public issues and comments.
        </p>
        <p>
          For abuse on GitHub, follow{' '}
          <a href="https://docs.github.com/en/communities/maintaining-your-safety-on-github/reporting-abuse-or-spam">
            GitHub’s reporting instructions
          </a>{' '}
          to contact GitHub Support directly. Use this route if a maintainer is involved or you
          cannot reach one privately.
        </p>
        <p>
          To have BrewQA review a concern, contact an uninvolved maintainer through a verified
          private channel. BrewQA has no published address for conduct reports. If you need to ask
          in public, a simple “How can I reach a maintainer privately?” is enough.
        </p>
        <p>
          Share what happened, when and where, and a link if safe. Leave out passwords, cookies, raw
          test logs and unrelated personal details.
        </p>
      </section>

      <section id="how-maintainers-respond">
        <h2>How maintainers respond</h2>
        <p>
          Maintainers with a conflict of interest step aside. Those reviewing a report share details
          only with people who need them to respond. When safe, they give everyone involved a chance
          to explain what happened privately.
        </p>
        <p>
          Maintainers consider the impact, severity and any pattern of behavior. They may ask for a
          correction, remove a comment, issue a warning or restrict participation temporarily or
          permanently.
        </p>
        <p>
          See the <Link href="/contributing">contributing guide</Link> for help proposing a change.
        </p>
      </section>
    </Guide>
  );
}
