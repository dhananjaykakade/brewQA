import plan from '@brewqa/contracts/example';

export default function Home() {
  return (
    <main>
      <header>
        <strong>BrewQA</strong>
        <span>Engineering preview</span>
      </header>
      <article>
        <section>
          <p className="label">Draft contract / v{plan.schemaVersion}</p>
          <h1>What a test plan looks like</h1>
          <p>
            This example expects the home page to return HTTP 200. With your app running locally,
            you can check that status from the BrewQA CLI.
          </p>
          <p>The page displays the plan without contacting the target. No test has run.</p>
          <a href="https://github.com/dhananjaykakade/brewQA">
            Project on GitHub <span aria-hidden="true">↗</span>
          </a>
        </section>
        <figure>
          <figcaption>espresso-http.v1.json</figcaption>
          <pre tabIndex={0} aria-label="HTTP plan example">
            <code>{JSON.stringify(plan, null, 2)}</code>
          </pre>
        </figure>
      </article>
    </main>
  );
}
