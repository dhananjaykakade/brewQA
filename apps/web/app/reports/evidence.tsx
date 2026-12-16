'use client';

import { readScreenshot, type Summary } from './summary';
import { useEffect, useRef, useState } from 'react';

const help = {
  DUPLICATE_ID: 'Repeated IDs. Give each element a unique ID and check label references.',
  MISSING_IMAGE_ALT:
    'Images without alternative text. Give meaningful images a description and mark decorative images with empty alt text.',
  BROKEN_IMAGE: 'Images failed to decode. Check the source and response format.',
  UNLABELED_FIELD:
    'Form fields without a detected label. Connect each control to a descriptive label.',
  UNNAMED_BUTTON: 'Buttons without a detected name. Provide visible text or an accessible name.',
  HORIZONTAL_OVERFLOW: 'Content extends beyond the viewport. Check fixed widths and long text.',
};

function Shot({ digest, kind, id }: { digest: string; kind: 'shot' | 'diff'; id: string }) {
  const input = useRef<HTMLInputElement>(null);
  const [image, setImage] = useState('');
  const [error, setError] = useState(false);
  const [busy, setBusy] = useState(false);
  const title = kind === 'shot' ? 'Screenshot' : 'Difference map';
  useEffect(
    () => () => {
      if (image) URL.revokeObjectURL(image);
    },
    [image],
  );
  const mounted = useRef(true);
  useEffect(() => {
    mounted.current = true;
    return () => {
      mounted.current = false;
    };
  }, []);
  async function choose(file: File) {
    setBusy(true);
    setError(false);
    try {
      const data = await readScreenshot(file, digest);
      if (mounted.current) setImage(URL.createObjectURL(data));
    } catch {
      setError(true);
    } finally {
      setBusy(false);
    }
  }
  return (
    <figure>
      <figcaption>
        {title} · {kind}-{digest}.png
      </figcaption>
      {image ? (
        <>
          <button className="text-link" type="button" onClick={() => setImage('')}>
            Close {title.toLowerCase()}
          </button>
          <img
            src={image}
            alt={title + ' for ' + id}
            width={1280}
            height={900}
            onError={() => {
              setImage('');
              setError(true);
            }}
          />
        </>
      ) : (
        <>
          <input
            ref={input}
            hidden
            type="file"
            accept="image/png"
            aria-label={'Choose ' + title.toLowerCase() + ' for ' + id}
            onChange={(event) => {
              const file = event.currentTarget.files?.[0];
              event.currentTarget.value = '';
              if (file) void choose(file);
            }}
          />
          <button
            type="button"
            disabled={busy}
            className="text-link"
            onClick={() => input.current?.click()}
          >
            {busy ? 'Checking file…' : 'Open ' + title.toLowerCase()}
          </button>
        </>
      )}
      {error && <p role="alert">Choose the original PNG that matches this report.</p>}
    </figure>
  );
}

export function Evidence({ rows }: { rows: Summary['report']['results'] }) {
  return rows
    .filter((row) => row.capture || row.issues)
    .map((row) => {
      const visual = row.visual;
      return (
        <section key={row.id} className="visual-check">
          <h3>{row.id}</h3>
          {row.issues && (
            <ul>
              {row.issues.map((item) => (
                <li key={item.code}>
                  <strong>{item.count}×</strong> {help[item.code]}
                </li>
              ))}
            </ul>
          )}
          {row.capture && !visual && <p>No screenshot was saved for this check.</p>}
          {visual && (
            <>
              {visual.changedPixels !== undefined && (
                <p>
                  <strong>{visual.changedPixels.toLocaleString()} pixels changed</strong> ·{' '}
                  {visual.maxChangedPixels?.toLocaleString()} allowed
                  {visual.diffSha256 ? ' · Coral marks changed pixels.' : ''}
                </p>
              )}
              <p>
                Open the matching files from the run folder. Each image is checked and displayed
                locally.
              </p>
              <div className="shots">
                <Shot id={row.id} digest={visual.sha256} kind="shot" />
                {visual.diffSha256 && <Shot id={row.id} digest={visual.diffSha256} kind="diff" />}
              </div>
            </>
          )}
        </section>
      );
    });
}
