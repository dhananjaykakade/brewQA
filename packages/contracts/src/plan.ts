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
  // The Go runner enforces a narrower loopback policy before approving a run.
  target: z.string().regex(/^https?:\/\/(?:[a-zA-Z0-9.-]+|\[[a-fA-F0-9:.]+\])(?::[0-9]{1,5})?\/?$/),
  profile: z.literal('espresso'),
  tasks: z.array(task).min(1),
});

export type EspressoHttpPlan = z.infer<typeof planSchema>;

const identifier = z.string().regex(/^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$/);
const literal = z.string().regex(/^[ -~]{1,128}$/);
const route = z
  .string()
  .max(2048)
  .regex(/^\/(?!\/)[a-zA-Z0-9._~/-]*$/);
const basicActions = [
  z.strictObject({ action: z.literal('fill'), testId: identifier, value: literal }),
  z.strictObject({ action: z.literal('click'), testId: identifier }),
  z.strictObject({ action: z.literal('expectText'), testId: identifier, value: literal }),
] as const;
const interaction = z.discriminatedUnion('action', basicActions);
const journeyInteraction = z.discriminatedUnion('action', [
  ...basicActions,
  z.strictObject({ action: z.literal('follow'), testId: identifier, value: route }),
  z.strictObject({ action: z.literal('select'), testId: identifier, value: literal }),
  z.strictObject({ action: z.literal('expectValue'), testId: identifier, value: literal }),
  z.strictObject({ action: z.literal('expectVisible'), testId: identifier }),
  z.strictObject({
    action: z.literal('expectChecked'),
    testId: identifier,
    value: z.enum(['true', 'false']),
  }),
]);

// Validation describes the shape. Go also checks the action order, path
// policy, dependency graph and permission to start a specific browser.
function browserSchema<V extends '1.1' | '1.2', A extends z.ZodType>(version: V, action: A) {
  return z.strictObject({
    schemaVersion: z.literal(version),
    planId: identifier,
    target: z.string().regex(/^http:\/\/(?:localhost|127\.0\.0\.1|\[::1\]):[1-9][0-9]{0,4}\/?$/),
    profile: z.literal('americano'),
    tasks: z
      .array(
        z.strictObject({
          id: identifier,
          kind: z.literal('browser'),
          method: z.literal('GET'),
          path: route,
          expect: z.strictObject({ status: z.literal(200) }),
          timeoutMs: z.int().positive().max(15000),
          dependsOn: z.array(identifier).max(3),
          required: z.boolean(),
          assets: z.array(route).max(16).optional(),
          steps: z.array(action).min(1).max(12),
        }),
      )
      .min(1)
      .max(4),
  });
}
export const browserPlanSchema = browserSchema('1.1', interaction);
export const journeyPlanSchema = browserSchema('1.2', journeyInteraction);
export type AmericanoJourneyPlan = z.infer<typeof journeyPlanSchema>;
export type AmericanoBrowserPlan = z.infer<typeof browserPlanSchema>;
