/**
 * Reduce observations from one isolated PostgreSQL operation to five numbers.
 * For example, record two reads with different invented IDs. Pass the SQL text
 * and the separate parameters received by the driver, then discard both.
 * Never log an observation or use customer data. A placeholder alone cannot
 * establish what happened in other queries or on a deployed database.
 *
 * @example
 * summarizeQueries(['cedar', 'maple'].map((input) => ({
 *   input, text: 'select $1::text', params: [input]
 * })))
 * // Two bound samples, one template and zero literal occurrences.
 *
 * @see https://node-postgres.com/features/queries
 * @see https://www.prisma.io/docs/orm/prisma-client/observability-and-logging/logging
 */
export function summarizeQueries(samples) {
  if (!Array.isArray(samples) || samples.length < 2 || samples.length > 100) {
    throw new Error('Expected 2 to 100 observations of one operation.');
  }
  const inputs = new Set();
  const templates = new Set();
  let boundSamples = 0;
  let literalOccurrences = 0;
  for (const sample of samples) {
    const { input, text, params } = sample ?? {};
    if (
      typeof input !== 'string' ||
      !input.trim() ||
      typeof text !== 'string' ||
      !text.trim() ||
      !Array.isArray(params)
    ) {
      throw new Error('Each observation needs an invented value, statement and parameter list.');
    }
    inputs.add(input);
    templates.add(text);
    // Match the complete position. A reference to $10 cannot prove that $1 was used.
    for (const match of text.matchAll(/\$([1-9]\d*)\b/g)) {
      if (params[Number(match[1]) - 1] === input) {
        boundSamples++;
        break;
      }
    }
    if (text.includes(input)) literalOccurrences++;
  }
  return {
    samples: samples.length,
    distinctInputs: inputs.size,
    boundSamples,
    distinctTemplates: templates.size,
    literalOccurrences,
  };
}
