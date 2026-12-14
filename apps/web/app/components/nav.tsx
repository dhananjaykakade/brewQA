'use client';

import { Chevron, Cup, GitHub } from './icons';
import { useRef, useState } from 'react';
import Link from 'next/link';
import { usePathname } from 'next/navigation';

const links = [
  ['Overview', '/'],
  ['How it works', '/#demo'],
  ['Documentation', '/docs'],
  ['Report viewer', '/reports'],
] as const;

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
        <a className="github" href="https://github.com/dhananjaykakade/brewQA">
          <GitHub />
          GitHub
          <Chevron external />
        </a>
      </nav>
    </header>
  );
}
