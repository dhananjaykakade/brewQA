/**
 * This is the common frame for every page. Visitors see the same navigation and footer whether
 * they start with a guide or a report.
 *
 * @see https://nextjs.org/docs/app
 */

import './styles.css';
import { repository, source } from './components/links';
import { Cup } from './components/icons';
import Link from 'next/link';
import type { Metadata } from 'next';
import { Nav } from './components/nav';
import type { ReactNode } from 'react';

/** Set the default title and a template so individual pages include the BrewQA name. */
export const metadata: Metadata = {
  title: { default: 'BrewQA | Check your website on your own computer', template: '%s | BrewQA' },
  description:
    'Find broken pages, test buttons and spot visual changes. Try a sample, read the setup guide or open a private BrewQA report.',
};
/**
 * Have the build reject a page that unexpectedly needs per-request data. Guides and examples
 * are intended to be static.
 */
export const dynamic = 'error';

/**
 * Wrap each page in the shared language, styles and navigation and put the footer after its
 * contents.
 */
export default function Layout({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <html lang="en">
      <head>
        <link
          rel="preload"
          as="font"
          type="font/woff2"
          href="/dm-sans-latin.woff2"
          crossOrigin="anonymous"
        />
      </head>
      <body>
        <a href="#content" className="skip">
          Skip to content
        </a>
        <Nav />
        <main id="content">{children}</main>
        <footer>
          <div className="shell foot">
            <Link href="/" className="wordmark brand">
              <Cup />
              BrewQA
            </Link>
            <div>
              <strong>Try BrewQA</strong>
              <Link href="/#demo">Try the demo</Link>
              <Link href="/#compare">Visual checks</Link>
              <Link href="/reports">Report viewer</Link>
            </div>
            <div>
              <strong>Learn</strong>
              <Link href="/examples">Examples</Link>
              <Link href="/packages">Packages</Link>
              <Link href="/docs">Documentation</Link>
            </div>
            <div>
              <strong>Community</strong>
              <Link href="/contributing">Contributing</Link>
              <Link href="/code-of-conduct">Code of conduct</Link>
              <a href={source + 'SECURITY.md'}>Security</a>
              <a href={repository}>GitHub</a>
            </div>
          </div>
        </footer>
      </body>
    </html>
  );
}
