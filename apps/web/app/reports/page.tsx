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
  description:
    'Find the failed step, plan a retest and compare saved BrewQA reports on this device.',
};
/** Show the viewer and its instructions without asking the server to open any files. */
export default function Reports() {
  return (
    <section className="shell reports">
      <noscript>
        <p>
          Enable JavaScript to read a summary here, or open report.html in your saved run folder.
        </p>
      </noscript>
      <Viewer />
    </section>
  );
}
