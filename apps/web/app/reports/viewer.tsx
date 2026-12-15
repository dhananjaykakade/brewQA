'use client';

import { maxBytes, readSummary, type Summary } from './summary';
import { useRef, useState } from 'react';
import { Chevron } from '../components/icons';
import { Evidence } from './evidence';
import example from './sample.json';
import Link from 'next/link';

export function Viewer() {
  const input = useRef<HTMLInputElement>(null);
  const [data, setData] = useState<Summary | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [sample, setSample] = useState(false);
  const [over, setOver] = useState(false);

  async function open(file: Blob | undefined, demo = false) {
    if (busy) return;
    setData(null);
    setError('');
    setSample(demo);
    if (!file || file.size > maxBytes) {
      setError('Choose a single summary.json up to 64 KiB.');
      return;
    }
    if (!window.crypto.subtle) {
      setError('Open this page over HTTPS or on localhost to check the file’s integrity.');
      return;
    }
    setBusy(true);
    try {
      setData(await readSummary(file));
    } catch {
      setError(
        'This file couldn’t be verified. Choose the original version 1 summary.json from a completed BrewQA run.',
      );
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <input
        hidden
        type="file"
        ref={input}
        accept=".json,application/json"
        aria-label="Choose summary.json"
        onChange={(event) => {
          const file = event.currentTarget.files?.[0];
          event.currentTarget.value = '';
          if (file) void open(file);
        }}
      />
      {!data ? (
        <>
          <div
            className={'dropzone' + (over ? ' over' : '')}
            onDragOver={(event) => {
              event.preventDefault();
              setOver(true);
            }}
            onDragLeave={() => setOver(false)}
            onDrop={(event) => {
              event.preventDefault();
              setOver(false);
              void open(
                event.dataTransfer.files.length === 1 ? event.dataTransfer.files[0] : undefined,
              );
            }}
          >
            <svg
              width="48"
              height="48"
              viewBox="0 0 48 48"
              stroke="currentColor"
              strokeWidth="2.4"
              fill="none"
              strokeLinejoin="round"
              strokeLinecap="round"
              aria-hidden="true"
            >
              <path d="M29 4H10v40h28V13L29 4v10h9M16 22h16M16 29h16M16 36h9" />
            </svg>
            <h2>Drop your summary.json here</h2>
            <p>Version 1 · Up to 64 KiB</p>
            <button
              className="button"
              type="button"
              disabled={busy}
              onClick={() => input.current?.click()}
            >
              {busy ? 'Checking…' : 'Choose file'}
            </button>
            {error && <p role="alert">{error}</p>}
          </div>
          <div className="actions">
            <button
              type="button"
              className="text-link"
              disabled={busy}
              onClick={() => void open(new Blob([JSON.stringify(example)]), true)}
            >
              View a sample report <Chevron />
            </button>
            <Link className="text-link" href="/docs#reports">
              Where to find your file <Chevron />
            </Link>
          </div>
        </>
      ) : (
        <section className="result">
          <div className="result-title">
            <div>
              <p>
                {sample ? 'Sample report' : data.report.retestOf ? 'Retest' : 'Local report'} ·{' '}
                {data.report.planId}
              </p>
              <h2 role="status">{data.report.verdict}</h2>
            </div>
            <button
              type="button"
              className="text-link"
              onClick={() => {
                setData(null);
                setError('');
              }}
            >
              Close report
            </button>
          </div>
          <p>
            {data.report.results.length} of {data.report.totalTasks} checks included ·{' '}
            {new Date(data.finishedAt).toLocaleString()} · BrewQA {data.engineVersion}
          </p>
          <div className="scroll-table" tabIndex={0} role="region" aria-label="Task results">
            <table>
              <thead>
                <tr>
                  <th>Check</th>
                  <th>Result</th>
                  <th>Expected</th>
                  <th>Actual</th>
                  <th>Time</th>
                </tr>
              </thead>
              <tbody>
                {data.report.results.map((row) => (
                  <tr key={row.id}>
                    <th scope="row">
                      {row.id}
                      <small>
                        {row.browser || row.kind || 'HTTP'} ·{' '}
                        {row.required ? 'Required' : 'Optional'}
                        {row.audit ? ' · Page checks' : ''}
                        {row.steps ? ' · ' + row.steps + ' steps' : ''}
                      </small>
                    </th>
                    <td>
                      {row.outcome}
                      {row.code && (
                        <small>
                          {row.code}
                          {row.failedStep ? ' · Step ' + row.failedStep : ''}
                        </small>
                      )}
                    </td>
                    <td>{row.kind === 'build' ? 'Exit 0' : row.expectedStatus}</td>
                    <td>
                      {row.exitCode !== undefined
                        ? 'Exit ' + row.exitCode
                        : (row.actualStatus ?? '—')}
                    </td>
                    <td>{row.durationMs} ms</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <Evidence rows={data.report.results} />
          <details>
            <summary>Run details</summary>
            <p>
              Run ID <code>{data.report.runId}</code>
            </p>
            {data.report.retestOf && (
              <p>
                Retest of <code>{data.report.retestOf}</code>
              </p>
            )}
            <p>
              Plan SHA-256 <code>{data.report.sha256}</code>
            </p>
            <p>The checksum matches the file contents. It cannot prove who created the report.</p>
          </details>
        </section>
      )}
    </>
  );
}
