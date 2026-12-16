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

const scalar = z.union([z.boolean(), z.int(), z.string().regex(/^[ -~]{0,256}$/)]);
const name = z.string().regex(/^[A-Za-z][A-Za-z0-9_-]{0,63}$/);
const command = z.strictObject({
  entry: z
    .string()
    .max(512)
    .regex(
      /^(?:(?!node_modules\/)[A-Za-z0-9_][A-Za-z0-9_.-]{0,99}\/)*[A-Za-z0-9_][A-Za-z0-9_.-]{0,95}\.mjs$/,
    ),
  sha256: z.string().regex(/^[a-f0-9]{64}$/),
  args: z.array(z.string().regex(/^(?!\/)(?!.*\.\.)[A-Za-z0-9_./=@+-]{1,128}$/)).max(16),
});
const shape = {
  id: identifier,
  dependsOn: z.array(identifier).max(15),
  required: z.boolean(),
  timeoutMs: z.int().positive().max(5000),
};
const response = z.strictObject({
  status: z.union([z.int().min(200).max(299), z.int().min(400).max(599)]),
  mediaType: z
    .string()
    .max(96)
    .regex(/^[a-z0-9.+-]+\/[a-z0-9.+-]+$/)
    .optional(),
  headers: z
    .array(z.strictObject({ name, value: z.string().regex(/^[ -~]{1,256}$/) }))
    .min(1)
    .max(8)
    .optional(),
  json: z
    .array(
      z.strictObject({
        pointer: z.string().regex(/^(\/[A-Za-z0-9_.-]{1,64}){1,8}$/),
        equals: scalar,
      }),
    )
    .min(1)
    .max(16)
    .optional(),
});
const sessionAction = {
  ...shape,
  required: z.literal(true),
  method: z.literal('POST'),
  path: route,
  expect: response.extend({ status: z.int().min(200).max(299) }),
};
const api = {
  ...shape,
  kind: z.literal('api'),
  path: route,
  session: identifier.optional(),
  expect: response,
};
const program = { ...shape, required: z.literal(true), command };

// The engine separately checks the dependency graph, entry bytes and operator grants.
export const suitePlanSchema = z.strictObject({
  schemaVersion: z.literal('1.3'),
  planId: identifier,
  profile: z.literal('americano'),
  target: journeyPlanSchema.shape.target,
  tasks: z
    .array(
      z.union([
        z.strictObject({
          ...program,
          kind: z.literal('build'),
          expect: z.strictObject({ exitCode: z.literal(0) }),
          timeoutMs: z.int().positive().max(120000),
        }),
        z.strictObject({
          ...program,
          kind: z.literal('start'),
          method: z.literal('GET'),
          path: route,
          expect: z.strictObject({ status: z.literal(200) }),
          timeoutMs: z.int().positive().max(30000),
        }),
        z.strictObject({ ...sessionAction, kind: z.literal('login'), cookie: name }),
        z.strictObject({ ...sessionAction, kind: z.literal('logout'), session: identifier }),
        z.strictObject({ ...api, method: z.enum(['GET', 'DELETE']) }),
        z.strictObject({
          ...api,
          method: z.enum(['POST', 'PUT', 'PATCH']),
          body: z
            .array(z.strictObject({ name, value: scalar }))
            .min(1)
            .max(16),
        }),
        journeyPlanSchema.shape.tasks.element.extend({ dependsOn: shape.dependsOn }),
      ]),
    )
    .min(1)
    .max(16),
});
export type AmericanoAppPlan = z.infer<typeof suitePlanSchema>;

const capture = z.strictObject({ mode: z.literal('capture') });
const comparison = z.strictObject({
  mode: z.literal('compare'),
  baselineRun: z.string().regex(/^[a-f0-9]{32}$/),
  sha256: z.string().regex(/^[a-f0-9]{64}$/),
  maxChangedPixels: z.int().min(0).max(115200),
});
const visual = z.discriminatedUnion('mode', [capture, comparison]);
const pageCheck = journeyPlanSchema.shape.tasks.element.extend({ dependsOn: shape.dependsOn });
const [build, start, login, logout, read, write] = suitePlanSchema.shape.tasks.element.options;
export const visualPlanSchema = suitePlanSchema.extend({
  schemaVersion: z.literal('1.4'),
  tasks: z
    .array(
      z.union([
        build,
        start,
        login,
        logout,
        read,
        write,
        pageCheck.extend({ audit: z.literal(true).optional(), visual: visual.optional() }),
        pageCheck
          .omit({ steps: true })
          .extend({ audit: z.literal(true), visual: visual.optional() }),
        pageCheck.omit({ steps: true }).extend({ visual }),
      ]),
    )
    .min(1)
    .max(16),
});
export type AmericanoVisualPlan = z.infer<typeof visualPlanSchema>;
