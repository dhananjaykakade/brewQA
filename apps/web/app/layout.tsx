import './styles.css';
import Link from 'next/link';
import type { Metadata } from 'next';
import { Nav } from './components/nav';
import type { ReactNode } from 'react';

export const metadata: Metadata = {
  title: { default: 'BrewQA | Local browser and HTTP testing', template: '%s | BrewQA' },
  description:
    'Review a plan, run browser and HTTP checks on your own machine, and inspect the results locally with BrewQA.',
};
export const dynamic = 'error';

export default function Layout({ children }: Readonly<{ children: ReactNode }>) {
  return (
    <html lang="en">
      <body>
        <a href="#content" className="skip">
          Skip to content
        </a>
        <Nav />
        <main id="content">{children}</main>
        <footer>
          <div className="shell foot">
            <Link href="/" className="wordmark">
              BrewQA
            </Link>
            <Link href="/docs">Documentation</Link>
            <Link href="/reports">Report viewer</Link>
            <a href="https://github.com/dhananjaykakade/brewQA/blob/main/SECURITY.md">Security</a>
            <a href="https://github.com/dhananjaykakade/brewQA">GitHub</a>
          </div>
        </footer>
      </body>
    </html>
  );
}
