import './styles.css';
import Link from 'next/link';
import type { Metadata } from 'next';
import { Nav } from './components/nav';
import type { ReactNode } from 'react';

export const metadata: Metadata = {
  title: { default: 'BrewQA | Check your website on your own computer', template: '%s | BrewQA' },
  description:
    'Find broken pages, test buttons and spot visual changes. Try a sample, read the setup guide or open a private BrewQA report.',
};
export const dynamic = 'error';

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
            <Link href="/" className="wordmark">
              BrewQA
            </Link>
            <Link href="/#demo">Try the demo</Link>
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
