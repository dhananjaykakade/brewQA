/**
 * Produce a numeric example with a temporary in-memory database, invented
 * identities and a clock we control. Running node fixtures/security/observe.mjs
 * prints the same observations as controls.json, without opening a server.
 *
 * @see https://nodejs.org/api/sqlite.html
 */
import { DatabaseSync } from 'node:sqlite';

/** Execute one prepared operation with two different labels. Only counts leave this function. */
function observeQuery() {
  const db = new DatabaseSync(':memory:');
  try {
    const inputs = ['Cedar', 'Maple'];
    const templates = new Set();
    let boundSamples = 0;
    let literalOccurrences = 0;
    for (const label of inputs) {
      const statement = db.prepare('SELECT ? AS label');
      templates.add(statement.sourceSQL);
      if (statement.sourceSQL.includes(label)) literalOccurrences++;
      if (statement.get(label).label === label) boundSamples++;
    }
    return {
      samples: inputs.length,
      distinctInputs: new Set(inputs).size,
      boundSamples,
      distinctTemplates: templates.size,
      literalOccurrences,
    };
  } finally {
    db.close();
  }
}

/** Model the same private receipt for its owner, a different member and a visitor. */
function readReceipt(member) {
  if (member === null) return 401;
  return member === 1 ? 200 : 403;
}

/** Allow two local calls per clock window. Moving to window 1 resets the allowance. */
function observeAllowance() {
  const counts = new Map();
  /** Count a simulated call in the given clock window, with no network request. */
  function request(window) {
    const count = (counts.get(window) ?? 0) + 1;
    counts.set(window, count);
    return count <= 2 ? 200 : 429;
  }
  return { statuses: [request(0), request(0), request(0)], afterReset: request(1) };
}

console.info(
  JSON.stringify({
    schemaVersion: 1,
    query: observeQuery(),
    authorization: { owner: readReceipt(1), other: readReceipt(2), anonymous: readReceipt(null) },
    rateLimit: observeAllowance(),
  }),
);
