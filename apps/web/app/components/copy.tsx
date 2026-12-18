'use client';

/**
 * A reader can copy a full command from a guide without retyping paths or punctuation. Copying
 * a command never executes it.
 *
 * @see https://react.dev/reference/react
 * @see https://developer.mozilla.org/en-US/docs/Web/API/Clipboard/writeText
 */

import { useEffect, useRef, useState } from 'react';

/** Show a labeled code sample and briefly announce whether it was copied. */
export function Code({ text, label }: { text: string; label: string }) {
  const [result, setResult] = useState('');
  const code = useRef<HTMLElement>(null);
  useEffect(() => {
    if (!result) return;
    const timer = window.setTimeout(() => setResult(''), 3000);
    return () => window.clearTimeout(timer);
  }, [result]);
  /**
   * Ask the browser to copy the exact text. If access is refused, select it so the reader can
   * use the normal copy shortcut.
   */
  async function copy() {
    try {
      await navigator.clipboard.writeText(text);
      setResult('Copied');
    } catch {
      const selection = window.getSelection();
      if (selection && code.current) selection.selectAllChildren(code.current);
      setResult('Copy manually');
    }
  }
  return (
    <div className="snippet">
      <div>
        <span>{label}</span>
        <button type="button" aria-label={'Copy ' + label} onClick={copy}>
          <svg
            aria-hidden="true"
            width="17"
            height="17"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            {result === 'Copied' ? (
              <path d="m4 12 5 5L20 6" />
            ) : (
              <>
                <rect x="8" y="8" width="13" height="13" rx="2.5" />
                <path d="M15 4V3H5a2 2 0 0 0-2 2v10h1" />
              </>
            )}
          </svg>
          <span role="status">{result || 'Copy'}</span>
        </button>
      </div>
      <pre tabIndex={0} aria-label={label}>
        <code ref={code}>
          {text
            .split(/(--[a-z][a-z0-9-]*)/g)
            .map((part, index) => (index % 2 === 1 ? <span key={index}>{part}</span> : part))}
        </code>
      </pre>
    </div>
  );
}
