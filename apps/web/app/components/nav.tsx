'use client';

/**
 * The navigation offers the same destinations on a phone and a large screen. For example,
 * Reports leads to the local file viewer.
 *
 * @see https://nextjs.org/docs/app
 * @see https://react.dev/reference/react
 */

import { Cup, GitHub } from './icons';
import { useRef, useState } from 'react';
import Link from 'next/link';
import { repository } from './links';
import { usePathname } from 'next/navigation';

/**
 * Pair each visible menu label with its destination, including the demo section on the home
 * page.
 */
const links = [
  ['Dashboard', '/dashboard'],
  ['Demo', '/#demo'],
  ['Examples', '/examples'],
  ['Packages', '/packages'],
  ['Guides', '/docs'],
  ['Reports', '/reports'],
  ['Contribute', '/contributing'],
] as const;

/**
 * Mark the current page and control the mobile menu. Escape closes the menu and returns focus
 * to its button.
 */
export function Nav() {
  const [open, setOpen] = useState(false);
  const toggle = useRef<HTMLButtonElement>(null);
  const path = usePathname();
  return (
    <header
      className="topbar"
      onKeyDown={(event) => {
        if (event.key === 'Escape' && open) {
          setOpen(false);
          toggle.current?.focus();
        }
      }}
      onBlur={(event) => {
        if (!event.currentTarget.contains(event.relatedTarget)) setOpen(false);
      }}
    >
      <nav className="shell navigation" aria-label="Main">
        <Link href="/" className="brand" onClick={() => setOpen(false)}>
          <Cup />
          BrewQA
        </Link>
        <button
          type="button"
          ref={toggle}
          className="menu"
          aria-label={open ? 'Close navigation' : 'Open navigation'}
          aria-expanded={open}
          aria-controls="main-links"
          onClick={() => setOpen(!open)}
        >
          <svg width="24" height="24" viewBox="0 0 24 24" aria-hidden="true">
            <path
              d={open ? 'M5 5l14 14M19 5 5 19' : 'M3 8h18M3 16h18'}
              fill="none"
              stroke="currentColor"
              strokeLinecap="round"
              strokeWidth="1.7"
            />
          </svg>
        </button>
        <div id="main-links" className={open ? 'nav-links expanded' : 'nav-links'}>
          {links.map(([label, href]) => (
            <Link
              key={href}
              href={href}
              onClick={() => setOpen(false)}
              aria-current={path === href ? 'page' : undefined}
            >
              {label}
            </Link>
          ))}
        </div>
        <div className="nav-actions">
          <a className="github" href={repository} aria-label="BrewQA on GitHub">
            <GitHub />
            <span>GitHub</span>
          </a>
          <Link href="/docs" className="button" onClick={() => setOpen(false)}>
            Get started
          </Link>
        </div>
      </nav>
    </header>
  );
}
