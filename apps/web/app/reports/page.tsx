/**
 * The reports page opens a viewer in the visitor's own browser. A person can try the saved
 * example before selecting a private report.
 *
 * @see https://nextjs.org/docs/app
 */

import type { Metadata } from 'next';
import { Viewer } from './viewer';

/** Name the report viewer in the browser tab and describe its purpose. */
export const metadata: Metadata = {
  title: 'Report viewer',
  description: 'Explore a sample report or open your own BrewQA summary on this device.',
};
/** Show the viewer and its instructions without asking the server to open any files. */
export default function Reports() {
  return (
    <section className="shell reports">
      <h1>Report viewer</h1>
      <p className="lead">See which checks passed. Your files stay on this device.</p>
      <noscript>
        <p>
          Enable JavaScript to read a summary here, or open report.html in your saved run folder.
        </p>
      </noscript>
      <Viewer />
    </section>
  );
}
