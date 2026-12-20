/**
 * A schema is a checklist for the plan file itself. For example, it can catch a missing page
 * address before review. The Go runner separately decides whether the proposed actions are
 * allowed.
 *
 * @see https://zod.dev/json-schema
 */

import { z } from 'zod';

// Shape of the blueprint's read-only HTTP example. This draft grants no execution rights.
/** Describe a single page request, such as a required GET of /help expecting 200. */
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

/** Group one or more basic HTTP checks under an Espresso 1.0 plan. */
export const planSchema = z.strictObject({
  schemaVersion: z.literal('1.0'),
  planId: z.string().min(1),
  // Keep user information, paths and query strings out of the origin field.
  // The Go runner enforces a narrower loopback policy before approving a run.
  target: z.string().regex(/^https?:\/\/(?:[a-zA-Z0-9.-]+|\[[a-fA-F0-9:.]+\])(?::[0-9]{1,5})?\/?$/),
  profile: z.literal('espresso'),
  tasks: z.array(task).min(1),
});

/**
 * Give TypeScript users the fields of a basic plan so editors can point out a missing task
 * list.
 */
export type EspressoHttpPlan = z.infer<typeof planSchema>;

/**
 * Use a short, consistent name to connect a step with its dependencies or an element on a page.
 */
const identifier = z.string().regex(/^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$/);
/**
 * Limit the text typed or expected in an interaction. The name Sam fits within the printable
 * text limit.
 */
const literal = z.string().regex(/^[ -~]{1,128}$/);
/** Describe a page or asset path inside the app, such as /options. */
const route = z
  .string()
  .max(2048)
  .regex(/^\/(?!\/)[a-zA-Z0-9._~/-]*$/);
/**
 * List the original interactions. A greeting test can fill a name, click a button and check the
 * result.
 */
const basicActions = [
  z.strictObject({ action: z.literal('fill'), testId: identifier, value: literal }),
  z.strictObject({ action: z.literal('click'), testId: identifier }),
  z.strictObject({ action: z.literal('expectText'), testId: identifier, value: literal }),
] as const;
/**
 * Read the action name to decide which details are required. A click needs a test ID while
 * typing also needs a value.
 */
const interaction = z.discriminatedUnion('action', basicActions);
/**
 * Extend the original interactions with navigation, selection and checks such as confirming
 * that a box is ticked.
 */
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
/**
 * Build the rules shared by two browser plan versions while keeping each version's available
 * actions distinct.
 */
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
/** Use the original 1.1 action set for a single-page interaction such as the greeting. */
export const browserPlanSchema = browserSchema('1.1', interaction);
/** Allow a 1.2 journey to follow a link and check choices on the next page. */
export const journeyPlanSchema = browserSchema('1.2', journeyInteraction);
/** Describe a journey in TypeScript, including its link destinations and field checks. */
export type AmericanoJourneyPlan = z.infer<typeof journeyPlanSchema>;
/**
 * Describe a 1.1 browser check in TypeScript so a later navigation action cannot slip into an
 * older plan.
 */
export type AmericanoBrowserPlan = z.infer<typeof browserPlanSchema>;

/** Allow one plain value in an API field, such as true, 2 or "decaf". */
const scalar = z.union([z.boolean(), z.int(), z.string().regex(/^[ -~]{0,256}$/)]);
/** Limit field and cookie names to simple identifiers beginning with a letter. */
const name = z.string().regex(/^[A-Za-z][A-Za-z0-9_-]{0,63}$/);
/**
 * Describe a reviewed local program by file name, fingerprint and arguments. Even a comment
 * edit changes the fingerprint.
 */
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
/** Share scheduling details across app tasks, including the deadline and prerequisites. */
const shape = {
  id: identifier,
  dependsOn: z.array(identifier).max(15),
  required: z.boolean(),
  timeoutMs: z.int().positive().max(5000),
};
/**
 * Specify what a successful comparison must check. A menu reply can require both status 200 and
 * a count of two.
 */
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
/** Describe the required POST steps used to sign in or out with a test account. */
const sessionAction = {
  ...shape,
  required: z.literal(true),
  method: z.literal('POST'),
  path: route,
  expect: response.extend({ status: z.int().min(200).max(299) }),
};
/** Share the path and response expectations for API calls, with a named session when needed. */
const api = {
  ...shape,
  kind: z.literal('api'),
  path: route,
  session: identifier.optional(),
  expect: response,
};
/** Require the reviewed command on build and startup tasks. Both must be marked as required. */
const program = { ...shape, required: z.literal(true), command };

// The engine separately checks the dependency graph, entry bytes and operator grants.
/**
 * Combine app actions in version 1.3. For example, build the menu, start its server and check
 * access before and after login.
 */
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
/**
 * Describe the app suite in TypeScript so editors can distinguish build results from HTTP
 * replies.
 */
export type AmericanoAppPlan = z.infer<typeof suitePlanSchema>;

/** Request one screenshot without comparing it to a previous run. */
const capture = z.strictObject({ mode: z.literal('capture') });
/**
 * Choose a saved reference, its fingerprint and a pixel allowance. Zero means every pixel must
 * match.
 */
const comparison = z.strictObject({
  mode: z.literal('compare'),
  baselineRun: z.string().regex(/^[a-f0-9]{32}$/),
  sha256: z.string().regex(/^[a-f0-9]{64}$/),
  maxChangedPixels: z.int().min(0).max(115200),
});
/**
 * Choose between capture and comparison by reading the mode. Only comparison needs a reference
 * image.
 */
const visual = z.discriminatedUnion('mode', [capture, comparison]);
/** Reuse the journey's page rules with the app suite's prerequisite format. */
const pageCheck = journeyPlanSchema.shape.tasks.element.extend({ dependsOn: shape.dependsOn });
/** Keep the existing six non-browser task definitions identical when adding visual checks. */
const [build, start, login, logout, read, write] = suitePlanSchema.shape.tasks.element.options;
/**
 * Allow an audit, a screenshot or both on a 1.4 browser task. An audit can inspect the page
 * without typing into any fields.
 */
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
/** Describe a 1.4 plan in TypeScript, including the extra choices for page audits and images. */
export type AmericanoVisualPlan = z.infer<typeof visualPlanSchema>;

/**
 * Describe a form rule without exposing an answer. For example, valueMissing means a
 * required control is empty. The general invalid check also recognizes aria-invalid.
 * @see https://developer.mozilla.org/en-US/docs/Web/API/ValidityState
 */
const validity = z.enum([
  'valid',
  'invalid',
  'valueMissing',
  'typeMismatch',
  'patternMismatch',
  'tooShort',
  'tooLong',
  'rangeUnderflow',
  'rangeOverflow',
  'stepMismatch',
  'badInput',
  'customError',
]);

/**
 * Reuse existing interactions for Next and Back buttons. A submit step names a button,
 * never a destination or payload. The runner still requires separate permission.
 */
const formInteraction = z.discriminatedUnion('action', [
  ...journeyInteraction.options,
  z.strictObject({ action: z.literal('expectHidden'), testId: identifier }),
  z.strictObject({
    action: z.literal('expectRequired'),
    testId: identifier,
    value: z.enum(['true', 'false']),
  }),
  z.strictObject({ action: z.literal('expectValidity'), testId: identifier, value: validity }),
  z.strictObject({ action: z.literal('toggle'), testId: identifier }),
  z.strictObject({ action: z.literal('submit'), testId: identifier }),
]);

/**
 * A 1.5 form visit is an audited browser task. For example, select delivery, check
 * the email requirement and confirm Back preserves the invented address.
 */
export const formPlanSchema = journeyPlanSchema.extend({
  schemaVersion: z.literal('1.5'),
  tasks: z
    .array(
      journeyPlanSchema.shape.tasks.element.extend({
        audit: z.literal(true),
        steps: z.array(formInteraction).min(1).max(12),
        assets: z.array(route).min(1).max(16).optional(),
      }),
    )
    .min(1)
    .max(4),
});

/** Use the same plan shape in editor hints and in the published JSON Schema example. */
export type AmericanoFormPlan = z.infer<typeof formPlanSchema>;

/**
 * Name the example the owner approved. For instance, a boundary case might try
 * exactly two guests. The runner checks that the last step compares the field's
 * validity, its value or the displayed business result against the plan.
 */
export const rulePlanSchema = formPlanSchema.extend({
  schemaVersion: z.literal('1.6'),
  tasks: z
    .array(
      formPlanSchema.shape.tasks.element.extend({
        ruleCase: z.enum(['valid', 'invalid', 'boundary']),
      }),
    )
    .min(1)
    .max(4),
});

/** A checklist for one rule, such as testing the permitted sizes of a booking. */
export type AmericanoRulePlan = z.infer<typeof rulePlanSchema>;

/**
 * A workflow checks visible text while watching for a named problem. For example,
 * a correct drink summary still fails if the shop shows an unavailable item.
 * The Go policy also checks the opening and closing text and the distinct marker.
 */
export const workflowPlanSchema = formPlanSchema.extend({
  schemaVersion: z.literal('1.7'),
  tasks: z
    .array(formPlanSchema.shape.tasks.element.extend({ errorTestId: identifier }))
    .min(1)
    .max(4),
});

/** A 1.7 visit can verify one heading or several results during an order. */
export type AmericanoWorkflowPlan = z.infer<typeof workflowPlanSchema>;

/**
 * An owner gives each approved action a plain description. For example, the
 * tester can choose "Change the blend" without entering a value in the terminal.
 */
const menuLabel = z.string().regex(/^[A-Za-z0-9][A-Za-z0-9 ._-]{0,47}$/);
/** Limit recording to local controls. A submit or link is never a menu choice. */
const recordingChoice = z.discriminatedUnion('action', [
  basicActions[0].extend({ label: menuLabel }),
  basicActions[1].extend({ label: menuLabel }),
  z.strictObject({
    label: menuLabel,
    action: z.literal('select'),
    testId: identifier,
    value: literal,
  }),
  z.strictObject({ label: menuLabel, action: z.literal('toggle'), testId: identifier }),
]);

/**
 * A 1.8 menu fixes the first and last result. Only the tester chooses the
 * intervening actions. For example, add milk before changing the blend.
 * A saved recording and a new approval are required for replay.
 */
export const recordingPlanSchema = workflowPlanSchema.extend({
  schemaVersion: z.literal('1.8'),
  tasks: z
    .array(
      workflowPlanSchema.shape.tasks.element.extend({
        required: z.literal(true),
        dependsOn: z.array(identifier).max(0),
        steps: z.array(basicActions[2]).length(2),
        choices: z.array(recordingChoice).min(1).max(10),
      }),
    )
    .length(1),
});

/** An approved menu is separate from the redacted list of choices made in one visit. */
export type AmericanoRecordingPlan = z.infer<typeof recordingPlanSchema>;
