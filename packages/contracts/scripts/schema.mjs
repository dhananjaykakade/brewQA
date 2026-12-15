import {
  browserPlanSchema,
  journeyPlanSchema,
  planSchema,
  suitePlanSchema,
  visualPlanSchema,
} from '../dist/plan.js';
import { readFileSync, writeFileSync } from 'node:fs';
import Ajv from 'ajv';
import { z } from 'zod';

function validateExamples(source, name, examples) {
  const schema = z.toJSONSchema(source, { target: 'draft-7' });
  const validate = new Ajv({ strict: true }).compile(schema);
  for (const example of examples) {
    const fixture = JSON.parse(readFileSync('examples/' + example, 'utf8'));
    source.parse(fixture);
    if (!validate(fixture)) throw new Error(JSON.stringify(validate.errors));
  }
  if (!process.argv.includes('--check')) {
    writeFileSync('dist/' + name + '.schema.json', JSON.stringify(schema, null, 2) + '\n');
  }
}
validateExamples(planSchema, 'espresso-http.v1', [
  'espresso-http.v1.json',
  'espresso-dependencies.v1.json',
]);
validateExamples(browserPlanSchema, 'americano-browser.v1.1', ['americano-browser.v1.1.json']);
validateExamples(journeyPlanSchema, 'americano-journey.v1.2', ['americano-journey.v1.2.json']);
validateExamples(suitePlanSchema, 'americano-app.v1.3', ['americano-app.v1.3.json']);
validateExamples(visualPlanSchema, 'americano-visual.v1.4', ['americano-visual.v1.4.json']);
console.info('Validated Espresso HTTP, Americano browser, app and visual plans.');
