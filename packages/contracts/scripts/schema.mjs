/**
 * The contracts package describes the fields a plan may contain. This build step checks each
 * sample with two validators so tools reading the exported rules can agree with BrewQA.
 *
 * @see https://zod.dev/json-schema
 * @see https://ajv.js.org/json-schema.html
 */

import {
  browserPlanSchema,
  formPlanSchema,
  journeyPlanSchema,
  planSchema,
  recordingPlanSchema,
  rulePlanSchema,
  suitePlanSchema,
  visualPlanSchema,
  workflowPlanSchema,
} from '../dist/plan.js';
import { readFileSync, writeFileSync } from 'node:fs';
import Ajv from 'ajv';
import { z } from 'zod';

/**
 * Convert one set of Zod rules to JSON Schema and check its examples with both Zod and Ajv.
 * With --check, perform the comparisons without writing schema files.
 */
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
validateExamples(formPlanSchema, 'americano-forms.v1.5', ['americano-forms.v1.5.json']);
validateExamples(rulePlanSchema, 'americano-rules.v1.6', ['americano-rules.v1.6.json']);
validateExamples(workflowPlanSchema, 'americano-workflow.v1.7', ['americano-workflow.v1.7.json']);
validateExamples(recordingPlanSchema, 'americano-recording.v1.8', [
  'americano-recording.v1.8.json',
]);
console.info(
  'Validated Espresso HTTP, Americano browser, app, visual, form, rule, workflow and recording plans.',
);
