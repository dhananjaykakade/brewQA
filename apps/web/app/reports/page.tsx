import type { Metadata } from 'next';
import { Viewer } from './viewer';

export const metadata: Metadata = { title: 'Report viewer' };
export default function Reports() {
  return (
    <section className="shell reports">
      <h1>Report viewer</h1>
      <p className="lead">Open a BrewQA summary in this tab. Your file stays on your device.</p>
      <Viewer />
    </section>
  );
}
