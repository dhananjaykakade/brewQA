'use client';

/**
 * A reader can copy a full command from a guide without retyping paths or punctuation. Copying
 * a command never executes it.
 *
 * @see https://react.dev/reference/react
 * @see https://developer.mozilla.org/en-US/docs/Web/API/Clipboard/writeText
 */

import { useEffect, useRef, useState } from 'react';

/**
 * Copy one exact piece of text on request. A guide can select the visible
 * command when copying is blocked. A checklist can open its own text field.
 * Keep the announcement separate so the button keeps a readable name.
 */
export function CopyButton({
  text,
  label,
  ariaLabel,
  className,
  onBlocked,
}: {
  text: string;
  label: string;
  ariaLabel?: string;
  className?: string;
  onBlocked: () => void;
}) {
  const [state, setState] = useState<'idle' | 'copying' | 'copied' | 'manual'>('idle');
  useEffect(() => {
    if (state !== 'copied' && state !== 'manual') return;
    const timer = window.setTimeout(() => setState('idle'), 3000);
    return () => window.clearTimeout(timer);
  }, [state]);

  /** For example, two quick clicks should only prompt for clipboard access once. */
  async function copy() {
    if (state === 'copying') return;
    setState('copying');
    try {
      await navigator.clipboard.writeText(text);
      setState('copied');
    } catch {
      setState('manual');
      onBlocked();
    }
  }

  const result = state === 'copied' ? 'Copied' : state === 'manual' ? 'Copy manually' : '';
  return (
    <>
      <button
        className={className}
        aria-label={ariaLabel}
        type="button"
        onClick={copy}
        aria-disabled={state === 'copying'}
      >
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
          {state === 'copied' ? (
            <path d="m4 12 5 5L20 6" />
          ) : (
            <>
              <rect x="8" y="8" width="13" height="13" rx="2.5" />
              <path d="M15 4V3H5a2 2 0 0 0-2 2v10h1" />
            </>
          )}
        </svg>
        {result || (state === 'copying' ? 'Copying…' : label)}
      </button>
      <span role="status" className="sr-only">
        {result}
      </span>
    </>
  );
}

/** Show a labeled command, e.g. a plan preview, with a way to copy it exactly. */
export function Code({ text, label }: { text: string; label: string }) {
  const code = useRef<HTMLElement>(null);
  return (
    <div className="snippet">
      <div>
        <span>{label}</span>
        <CopyButton
          text={text}
          label="Copy"
          ariaLabel={'Copy ' + label}
          onBlocked={() => {
            if (code.current) window.getSelection()?.selectAllChildren(code.current);
          }}
        />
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
