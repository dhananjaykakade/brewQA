import { readFileSync, writeFileSync } from 'node:fs';
import Ajv from 'ajv';
import { planSchema } from '../dist/plan.js';
import { z } from 'zod';

const schema = z.toJSONSchema(planSchema, { target: 'draft-7' });
const validate = new Ajv({ strict: true }).compile(schema);
for (const example of ['espresso-http.v1.json', 'espresso-dependencies.v1.json']) {
  const fixture = JSON.parse(readFileSync('examples/' + example, 'utf8'));
  if (!validate(fixture)) throw new Error(JSON.stringify(validate.errors));
}
if (!process.argv.includes('--check')) {
  writeFileSync('dist/espresso-http.v1.schema.json', JSON.stringify(schema, null, 2) + '\n');
}
console.info('Validated the draft Espresso HTTP schema and both examples.');
