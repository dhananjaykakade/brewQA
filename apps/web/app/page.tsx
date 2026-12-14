import { Chevron, Play } from './components/icons';
import { CardContainer } from './components/3d-card';
import { Demo } from './components/demo';
import Image from 'next/image';
import Link from 'next/link';

export default function Home() {
  return (
    <>
      <section className="hero" aria-labelledby="headline">
        <h1 id="headline">You vibe. We verify.</h1>
        <p>Local browser and HTTP testing for the apps you build with AI.</p>
        <div className="actions">
          <Link className="button" href="/docs">
            Get started
          </Link>
          <a className="text-link" href="#demo">
            Try the demo <Play />
          </a>
        </div>
        <CardContainer>
          <Image
            src="/brewqa.webp"
            width={2172}
            height={724}
            alt="A blue BrewQA cup with a checkmark in the foam, between two keyboard keys"
            unoptimized
            preload
          />
        </CardContainer>
      </section>
      <Demo />
      <section aria-labelledby="workflow" className="workflow">
        <div className="shell split">
          <div>
            <h2 id="workflow">
              What runs on
              <br /> your machine?
            </h2>
            <p className="lead">
              Every check. Your app, test data and saved reports stay in your workspace.
            </p>
            <Link className="text-link" href="/docs">
              Read the guide <Chevron />
            </Link>
          </div>
          <div className="details">
            <details open>
              <summary>HTTP checks</summary>
              <p>
                Use Espresso to check a local route against the status you expect. A missing page
                can be a pass when the plan expects a 404.
              </p>
              <Link href="/docs#http">
                Try an HTTP check <Chevron />
              </Link>
            </details>
            <details>
              <summary>Browser interactions</summary>
              <p>
                Use Americano to fill fields, click controls and check visible text in a fresh
                Chromium profile. Review the page, assets and actions first.
              </p>
              <Link href="/docs#browser">
                Try a browser check <Chevron />
              </Link>
            </details>
            <details>
              <summary>Reports and retests</summary>
              <p>
                Save a run on your machine. Inspect the results in this browser and retest the
                failed check with its prerequisites from the CLI.
              </p>
              <Link href="/reports">
                Open the report viewer <Chevron />
              </Link>
            </details>
          </div>
        </div>
      </section>
    </>
  );
}
