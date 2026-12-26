/**
 * Each entry pairs a question with a local rehearsal. For example, a discount
 * above 100% is a useful rejection in a rules check but stops a normal checkout.
 * These are fixed teaching examples. The dashboard never loads a project.
 *
 * @see ../../../../projects/README.md
 * @see ../../../../docs/testing/production-readiness.md
 */

/** Read across a row, e.g. apply a discount, expect $36, see $36. */
type Comparison = readonly [action: string, expected: string, observed: string];

/** A warning or gap has its own meaning, even if the page opened successfully. */
interface Scenario {
  label: string;
  rows: readonly Comparison[];
  outcome: 'Matched' | 'Stopped' | 'Mismatch' | 'Review' | 'Incomplete';
  note: string;
}

/** Keep the same starting steps when comparing two paths through an example. */
interface Example {
  id: string;
  name: string;
  start?: readonly Comparison[];
  cases: readonly [Scenario, Scenario];
}

/** Every question has an example, something to prepare and a specific permission boundary. */
export interface Check {
  id: string;
  name: string;
  question: string;
  prepare: string;
  permission: string;
  examples: readonly [Example, ...Example[]];
}

/** IDs also name the local guide sections. Keep the first example safe to show without a script. */
export const checks = [
  {
    id: 'workflows',
    name: 'User journeys',
    question: 'Can someone finish a task?',
    prepare: 'Pick a task and name the messages or totals you expect along the way.',
    permission:
      'Approve the local address, browser and steps. Name any warning that should stop the test.',
    examples: [
      {
        id: 'invoice',
        name: 'Get Invoice',
        start: [
          ['Open the editor', 'Add line item', 'Add line item'],
          ['Enter 2 items at $20', '$40.00', '$40.00'],
        ],
        cases: [
          {
            label: '10% off',
            rows: [['Apply 10% off', '$36.00', '$36.00']],
            outcome: 'Matched',
            note: 'All three checks matched. The invoice was never saved.',
          },
          {
            label: '100.01% off',
            rows: [['Apply 100.01% off', 'No warning', 'Discount error']],
            outcome: 'Stopped',
            note: 'Two of three checks passed. Entering the discount at step 9 stopped the visit.',
          },
        ],
      },
      {
        id: 'exam',
        name: 'Evolve AI',
        cases: [
          {
            label: 'Confirmation',
            rows: [['Open the result', 'Exam confirmation', 'Exam confirmation']],
            outcome: 'Matched',
            note: 'The confirmation appeared. This visit did not submit an exam.',
          },
          {
            label: 'Error page',
            rows: [['Open the error page', 'Exam confirmation', 'Access error']],
            outcome: 'Stopped',
            note: 'The page loaded, but an alert stopped the check at step 1.',
          },
        ],
      },
    ],
  },
  {
    id: 'forms',
    name: 'Forms and fields',
    question: 'Which fields appear as I go?',
    prepare: 'Choose a form and list the extra fields each choice should reveal or hide.',
    permission:
      'Review the sample answers. Submitting to a local form needs separate permission. Leave passwords and file uploads alone.',
    examples: [
      {
        id: 'editor',
        name: 'Get Invoice',
        cases: [
          {
            label: 'Show options',
            rows: [
              ['Open the editor', '26 fields', '26 fields'],
              ['Show branding', '33 fields', '33 fields'],
              ['Show payment options', '37 fields', '37 fields'],
            ],
            outcome: 'Matched',
            note: 'New fields appeared at each step. File inputs still need a person to review them.',
          },
          {
            label: 'Add a line',
            rows: [
              ['Open the editor', '1 line', '1 line'],
              ['Add an item', '1 line', '2 lines'],
            ],
            outcome: 'Mismatch',
            note: 'We deliberately expected one line. The editor added a second line with six more fields.',
          },
        ],
      },
      {
        id: 'student',
        name: 'Evolve AI',
        start: [['Check an empty form', '3 errors', '3 errors']],
        cases: [
          {
            label: 'Bad email',
            rows: [['Add a name and a bad email', '2 errors', '2 errors']],
            outcome: 'Matched',
            note: 'The email and empty password still needed attention.',
          },
          {
            label: 'Correct email',
            rows: [
              ['Add a name and a bad email', '2 errors', '2 errors'],
              ['Fix the email', '1 error', '1 error'],
            ],
            outcome: 'Matched',
            note: 'Only the password was missing. No account was created.',
          },
        ],
      },
    ],
  },
  {
    id: 'rules',
    name: 'Business rules',
    question: 'Does the app enforce a limit?',
    prepare:
      'Give an allowed value, a value outside the limit and the exact boundary. Say what should happen each time.',
    permission:
      'Review each example, expected amount or error and the browser steps before allowing a local visit.',
    examples: [
      {
        id: 'discount',
        name: 'Get Invoice',
        start: [['Start with 2 items', '$40.00', '$40.00']],
        cases: [
          {
            label: 'At the limit',
            rows: [['Apply 100% off', '$0.00', '$0.00']],
            outcome: 'Matched',
            note: 'The editor accepted the largest allowed discount.',
          },
          {
            label: 'Over the limit',
            rows: [['Apply 100.01% off', 'Discount error', 'Discount error']],
            outcome: 'Matched',
            note: 'Rejecting the discount is the correct result for this rule.',
          },
        ],
      },
    ],
  },
  {
    id: 'http',
    name: 'Page responses',
    question: 'Do my pages open as expected?',
    prepare: 'List each local page and whether it should open or say it cannot be found.',
    permission:
      'Approve the exact local address and page paths. The runner only reads those pages and stops at redirects.',
    examples: [
      {
        id: 'pages',
        name: 'Sample site',
        start: [['Open the home page', 'Page opens', 'Page opens']],
        cases: [
          {
            label: 'Removed page',
            rows: [['Visit a missing link', 'Not found', 'Not found']],
            outcome: 'Matched',
            note: 'A missing page is correct when you expect it to be gone.',
          },
          {
            label: 'Broken link',
            rows: [['Visit a missing link', 'Page opens', 'Not found']],
            outcome: 'Mismatch',
            note: 'The same response fails when the link should still work.',
          },
        ],
      },
    ],
  },
  {
    id: 'visual',
    name: 'Visual changes',
    question: 'Has the design changed?',
    prepare:
      'Pick a trusted reference image and decide how much change is acceptable. Use a page with invented data.',
    permission:
      'Approve the browser actions, screenshot capture and local saving separately. Images can include private details.',
    examples: [
      {
        id: 'receipt',
        name: 'Café receipt',
        start: [['Confirm the order', 'Order ready', 'Order ready']],
        cases: [
          {
            label: 'Original',
            rows: [['Compare the button', 'Green button', 'Green button']],
            outcome: 'Matched',
            note: 'The receipt matched the saved reference image.',
          },
          {
            label: 'Changed',
            rows: [['Compare the button', 'Green button', 'Red button']],
            outcome: 'Mismatch',
            note: 'The order worked, but the button changed color. This example allows no pixel changes.',
          },
        ],
      },
    ],
  },
  {
    id: 'app',
    name: 'Sign-in and access',
    question: 'Who can see private pages?',
    prepare:
      'Use a temporary account. List what people can see before sign-in, while signed in and after sign-out.',
    permission:
      'Review builds, startup and sign-in separately. Approve changes to test data only if needed. Never share a real password.',
    examples: [
      {
        id: 'menu',
        name: 'Private menu',
        start: [['Open as a guest', 'Sign-in required', 'Sign-in required']],
        cases: [
          {
            label: 'Signed in',
            rows: [['Read the menu', 'Menu available', 'Menu available']],
            outcome: 'Matched',
            note: 'The test account could read the menu after signing in.',
          },
          {
            label: 'Signed out',
            rows: [['Read after sign-out', 'Sign-in required', 'Sign-in required']],
            outcome: 'Matched',
            note: 'The previous session could no longer open the private menu.',
          },
        ],
      },
    ],
  },
  {
    id: 'recording',
    name: 'Record and replay',
    question: 'Do the same steps still work?',
    prepare:
      'Pick actions from a prepared list. Check the order, labels and final result before repeating them.',
    permission:
      'Approve recording and saving the choices locally. Review and approve the replay separately. Stop if any control changes.',
    examples: [
      {
        id: 'student',
        name: 'Evolve AI',
        cases: [
          {
            label: 'Original labels',
            rows: [['Replay email then name', 'Both fields filled', 'Both fields filled']],
            outcome: 'Matched',
            note: 'Both checks matched without a password or a form submission.',
          },
          {
            label: 'Renamed field',
            rows: [['Find the name field', 'Original label', 'Changed label']],
            outcome: 'Stopped',
            note: 'Replay stopped at step 3 before typing into the renamed field.',
          },
        ],
      },
    ],
  },
  {
    id: 'security',
    name: 'Security evidence',
    question: 'What needs a security review?',
    prepare:
      'Choose the files, dependency reports or test results to inspect. Agree on the request limit before comparing it.',
    permission:
      'Name only files the local reviewer may read. It works offline. Keep credentials private and confirm warnings with a developer.',
    examples: [
      {
        id: 'access',
        name: 'Sample receipt',
        cases: [
          {
            label: 'Access',
            rows: [
              ['Owner requests it', 'Receipt available', 'Receipt available'],
              ['Another user asks', 'Access denied', 'Access denied'],
            ],
            outcome: 'Matched',
            note: 'Only these saved responses were compared. Other accounts still need checking.',
          },
          {
            label: 'Request limit',
            rows: [['Third request', 'Limit not supplied', 'Request refused']],
            outcome: 'Incomplete',
            note: 'A refusal alone proves little. Supply the expected limit to compare the result.',
          },
        ],
      },
    ],
  },
  {
    id: 'readiness',
    name: 'Release readiness',
    question: 'What still needs checking?',
    prepare:
      'Collect full runs, their original plans and security evidence for one build. Flag what nobody has tested.',
    permission:
      'Choose the local evidence to read. This review never starts a test or approves a release. A person makes the decision.',
    examples: [
      {
        id: 'release',
        name: 'Sample release',
        cases: [
          {
            label: 'Pages only',
            rows: [['Review a saved run', 'Test a full task', 'Only pages checked']],
            outcome: 'Incomplete',
            note: 'Four pages passed. All eleven release categories still need evidence.',
          },
          {
            label: 'Full example',
            rows: [['Review local results', 'All categories covered', '20 checks completed']],
            outcome: 'Review',
            note: 'Five human checks remain, including data recovery and rollback.',
          },
        ],
      },
    ],
  },
] as const satisfies readonly Check[];

/**
 * A public fragment selects an example, never a folder, permission or command.
 * For example, #workflows/exam/2 shows the error page. Unrecognized values
 * fall back to a known choice without echoing them to the page or clipboard.
 */
export function selection(hash: string) {
  const [id, sample, mode] = /^#[a-z]{1,20}(?:\/[a-z]{1,20}(?:\/2)?)?$/.test(hash)
    ? hash.slice(1).split('/')
    : [];
  const check: Check = checks.find((entry) => entry.id === id) ?? checks[0];
  const example =
    (id === check.id && check.examples.find((entry) => entry.id === sample)) || check.examples[0];
  const alternate = id === check.id && sample === example.id && mode === '2';
  return { check, example, scenario: example.cases[alternate ? 1 : 0] };
}

/**
 * Give a teammate a readable request, including what would count as success.
 * For example, the invoice request names the expected total, never a command
 * or an approval. Keep form values and project paths out of the handoff.
 */
export function checklist({ check, example, scenario }: ReturnType<typeof selection>) {
  return [
    'BrewQA checklist — ' + check.name,
    check.question,
    '',
    'Prepare — ' + check.prepare,
    'Permissions to review — ' + check.permission,
    '',
    'Example only — ' + example.name + ' (' + scenario.label + ')',
    ...[...(example.start ?? []), ...scenario.rows].map(
      ([action, expected]) => '- ' + action + '. Expect ' + expected + '.',
    ),
    'Sample outcome — ' + scenario.outcome + '. ' + scenario.note,
    '',
    'Agree on your own expected results before testing. This checklist grants no access.',
  ].join('\n');
}
