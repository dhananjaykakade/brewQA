'use client';

/**
 * This practice check uses a saved response, so changing a selection makes no network request.
 * A missing page passes when the expectation is 404.
 *
 * @see https://react.dev/reference/react
 */

import { pages, statusExample } from '../examples/status';
import { Chevron } from './icons';
import { Code } from './copy';
import Link from 'next/link';
import { useState } from 'react';

/**
 * Let the reader choose a page and an expected status. Update the comparison and the matching
 * code example together.
 */
export function PageCheck({ expanded = false }: { expanded?: boolean }) {
  const [page, setPage] = useState(pages[0]!);
  const [expected, setExpected] = useState(200);
  const [showCode, setShowCode] = useState(expanded);
  const { code, passed } = statusExample(page, expected);

  return (
    <div className="page-check">
      <div className="check-controls">
        {!expanded && (
          <div className="check-heading">
            <h2>Try a page check</h2>
            <p>Use a saved response.</p>
          </div>
        )}
        <label>
          Sample page
          <select
            value={page.id}
            onChange={(event) => {
              const selected = pages.find(({ id }) => id === event.target.value);
              if (selected) setPage(selected);
            }}
          >
            {pages.map(({ id, label }) => (
              <option key={id} value={id}>
                {label}
              </option>
            ))}
          </select>
        </label>
        <label>
          Expected response
          <select value={expected} onChange={(event) => setExpected(Number(event.target.value))}>
            <option value={200}>200 OK</option>
            <option value={404}>404 Not found</option>
          </select>
        </label>
        <div
          className={'check-outcome ' + (passed ? 'match' : 'mismatch')}
          role="status"
          aria-atomic="true"
        >
          <svg
            width="26"
            height="26"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <circle cx="12" cy="12" r="9.5" />
            <path d={passed ? 'm8 12 3 3 5-6' : 'm9 9 6 6m0-6-6 6'} />
          </svg>
          <div>
            <strong>{passed ? 'Passed' : 'Failed'}</strong>
            <span>
              <span className="sr-only">Expected {expected}. </span>Received {page.actualStatus}
            </span>
          </div>
        </div>
        {!expanded && (
          <button
            type="button"
            className="text-link"
            aria-controls="check-code"
            aria-expanded={showCode}
            onClick={() => setShowCode(!showCode)}
          >
            <svg
              width="20"
              height="20"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="1.9"
              strokeLinecap="round"
              strokeLinejoin="round"
              aria-hidden="true"
            >
              <path d="m7 7-5 5 5 5m10-10 5 5-5 5M14 4l-4 16" />
            </svg>
            {showCode ? 'Hide code' : 'View code'}
          </button>
        )}
      </div>
      <noscript>
        <p>
          The sample home page returned 200, so it passed.{' '}
          {expanded ? (
            'The Node.js test below checks the same page.'
          ) : (
            <Link href="/examples">See the Node.js test</Link>
          )}
        </p>
      </noscript>
      <div id="check-code" hidden={!showCode}>
        <Code key={code} label="site.test.mjs" text={code} />
        {!expanded && (
          <div>
            <h3>Try it on your site</h3>
            <p>
              Copy this test and save it as <code>site.test.mjs</code>. Follow the local steps to
              install <code>@brewqa/test</code> and check your own page.
            </p>
            <Link href="/examples#run" className="text-link">
              Run this test locally <Chevron />
            </Link>
          </div>
        )}
      </div>
    </div>
  );
}
