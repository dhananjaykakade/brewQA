import type { Metadata } from 'next';
import { Viewer } from './viewer';

export const metadata: Metadata = {
  title: 'Report viewer',
  description: 'Explore a sample report or open your own BrewQA summary on this device.',
};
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
