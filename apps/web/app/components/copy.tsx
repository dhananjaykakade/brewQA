'use client';

import { useEffect, useRef, useState } from 'react';

export function Code({ text, label }: { text: string; label: string }) {
  const [result, setResult] = useState('');
  const code = useRef<HTMLElement>(null);
  useEffect(() => {
    if (!result) return;
    const timer = window.setTimeout(() => setResult(''), 3000);
    return () => window.clearTimeout(timer);
  }, [result]);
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
          <span role="status">{result || 'Copy'}</span>
        </button>
      </div>
      <pre tabIndex={0} aria-label={label}>
        <code ref={code}>{text}</code>
      </pre>
    </div>
  );
}
