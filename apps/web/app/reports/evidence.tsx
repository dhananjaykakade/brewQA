'use client';

/**
 * A report can refer to a screenshot by its fingerprint. The reader chooses the matching local
 * picture to see it alongside the reported issue.
 *
 * @see https://react.dev/reference/react
 * @see https://developer.mozilla.org/en-US/docs/Web/API/Web_Crypto_API
 */

import { readScreenshot, type Summary } from './summary';
import { useEffect, useRef, useState } from 'react';

/**
 * Explain each recognized issue in ordinary language and suggest a next step. For example, give
 * a nameless field a descriptive label.
 */
const help = {
  DUPLICATE_ID: 'Repeated IDs. Give each element a unique ID so labels point to the right control.',
  MISSING_IMAGE_ALT:
    'Images without alternative text. Give meaningful images a description and mark decorative images with empty alt text.',
  BROKEN_IMAGE: 'Images couldn’t load. Check the image files and their addresses.',
  UNLABELED_FIELD:
    'Form fields without a detected label. Connect each control to a descriptive label.',
  UNNAMED_BUTTON: 'Buttons without a detected name. Provide visible text or an accessible name.',
  HORIZONTAL_OVERFLOW:
    'Content runs off the side of the screen. Check wide elements and long text.',
};

/**
 * Show the local file picker and preview for one screenshot or difference map, then release the
 * preview when it is no longer needed.
 */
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
  /**
   * Validate the selected file against the report before displaying it. A picture from another
   * run with different bytes is rejected.
   */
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
      <figcaption>{title}</figcaption>
      {image ? (
        <>
          <button
            className="text-link"
            type="button"
            aria-label={'Close ' + title.toLowerCase() + ' for ' + id}
            onClick={() => setImage('')}
          >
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
            aria-label={busy ? 'Checking file' : 'Open ' + title.toLowerCase() + ' for ' + id}
            onClick={() => input.current?.click()}
          >
            {busy ? 'Checking file…' : 'Open ' + title.toLowerCase()}
          </button>
        </>
      )}
      {error && (
        <p role="alert">
          Choose the original 1280 × 900 PNG from this run. The file must match the report and be at
          most 5 MiB.
        </p>
      )}
      <details>
        <summary>File name</summary>
        <code>
          {kind}-{digest}.png
        </code>
      </details>
    </figure>
  );
}

/**
 * Show findings and available image choices next to the affected tasks so the reader can
 * investigate a particular check.
 */
export function Evidence({ rows }: { rows: Summary['report']['results'] }) {
  return rows
    .filter((row) => row.capture || row.issues || (row.audit && row.outcome === 'PASS'))
    .map((row) => {
      const visual = row.visual;
      const changed = visual?.changedPixels;
      const limit = visual?.maxChangedPixels;
      return (
        <section key={row.id} className="visual-check">
          <h3>{row.id}</h3>
          {row.audit && row.outcome === 'PASS' && <p>All six page checks passed.</p>}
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
              {changed !== undefined && limit !== undefined ? (
                <p data-comparison={changed > limit ? 'over' : 'within'}>
                  <strong>
                    {changed > limit ? 'Over the allowed limit.' : 'Within the allowed limit.'}
                  </strong>{' '}
                  {changed.toLocaleString()} {changed === 1 ? 'pixel' : 'pixels'} changed. The plan
                  allowed {limit.toLocaleString()}.
                  {visual.diffSha256 && ' The difference map marks changes in coral.'}
                </p>
              ) : (
                <p data-comparison="capture">
                  BrewQA saved a screenshot without comparing it to a reference.
                </p>
              )}
              <p>
                Open each image from the run folder. This tab checks each file before displaying it.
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
