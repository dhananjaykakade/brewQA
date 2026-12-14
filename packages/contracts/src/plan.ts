import { z } from 'zod';

// Shape of the blueprint's read-only HTTP example. This draft grants no execution rights.
const task = z.strictObject({
  id: z.string().min(1),
  kind: z.literal('http'),
  method: z.literal('GET'),
  path: z.string().regex(/^\/(?!\/)[^\\\s#]*$/),
  expect: z.strictObject({ status: z.int().min(100).max(599) }),
  timeoutMs: z.int().positive(),
  dependsOn: z.array(z.string().min(1)),
  required: z.boolean(),
});

export const planSchema = z.strictObject({
  schemaVersion: z.literal('1.0'),
  planId: z.string().min(1),
  // Keep user information, paths and query strings out of the origin field.
  // Authorization and DNS checks belong to the future local policy layer.
  target: z.string().regex(/^https?:\/\/(?:[a-zA-Z0-9.-]+|\[[a-fA-F0-9:.]+\])(?::[0-9]{1,5})?\/?$/),
  profile: z.literal('espresso'),
  tasks: z.array(task).min(1),
});

export type EspressoHttpPlan = z.infer<typeof planSchema>;
