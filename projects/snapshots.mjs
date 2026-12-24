/**
 * Prepare a fixed test from selected local files. A reviewer can approve one exact combination
 * of inputs, browser and expected results. A changed build receives a different fingerprint.
 *
 * @see https://github.com/microsoft/TypeScript/wiki/Using-the-Compiler-API
 * @see https://github.com/dhananjaykakade/get-invoice
 * @see https://github.com/dhananjaykakade/evolve-ai-updated
 * @see https://nodejs.org/api/fs.html
 * @see https://nodejs.org/api/crypto.html
 */

import {
  closeSync,
  constants,
  fstatSync,
  lstatSync,
  openSync,
  readSync,
  realpathSync,
} from 'node:fs';
import { isAbsolute, join, resolve } from 'node:path';
import { createHash } from 'node:crypto';
import ts from 'typescript';

/**
 * Stop at the first unmet condition using a short reason. A linked file produces LINK_DENIED
 * without printing its contents or location.
 */
export function check(condition, code) {
  if (!condition) throw new Error(code);
}

// Only named files are eligible. No globbing, project imports or environment loading.
/**
 * Read one regular file within the size limit. When a review fingerprint is
 * requested, include the bytes so a changed script invalidates the approval.
 */
export function read(root, relative, limit, hash) {
  let path = root;
  for (const part of relative.split('/')) {
    check(part && part !== '.' && part !== '..' && !/[\\:]/.test(part), 'PATH_DENIED');
    path = join(path, part);
    check(!lstatSync(path).isSymbolicLink(), 'LINK_DENIED');
  }
  check(lstatSync(path).isFile() && realpathSync(path) === path, 'PATH_DENIED');
  const fd = openSync(
    path,
    constants.O_RDONLY | (constants.O_NOFOLLOW ?? 0) | (constants.O_NONBLOCK ?? 0),
  );
  try {
    const stat = fstatSync(fd);
    check(stat.isFile() && stat.size > 0 && stat.size <= limit, 'INPUT_LIMIT');
    const data = Buffer.alloc(stat.size);
    check(readSync(fd, data) === data.length, 'INPUT_CHANGED');
    hash?.update(JSON.stringify([relative, data.length])).update(data);
    return data.toString('utf8');
  } finally {
    closeSync(fd);
  }
}

// Render the native control structure of one literal JSX form. Discard text,
// styles, URLs, events, defaults, options and code. Never evaluate an expression.
/**
 * Rebuild just the native controls of a single form. A required email box keeps its type and
 * label relationship while its address, label text and event handlers stay private.
 */
export function formMarkup(source) {
  const file = ts.createSourceFile(
    'input.tsx',
    source,
    ts.ScriptTarget.Latest,
    false,
    ts.ScriptKind.TSX,
  );
  check(!file.parseDiagnostics.length, 'TSX_INVALID');
  const forms = [];
  /**
   * Find literal forms by following the structure of the source. A comment containing the word
   * form cannot create an extra screen.
   */
  function visit(node) {
    if (ts.isJsxElement(node) && node.openingElement.tagName.getText(file) === 'form')
      forms.push(node);
    ts.forEachChild(node, visit);
  }
  visit(file);
  check(forms.length === 1, 'ONE_FORM_REQUIRED');
  const ids = new Map();
  /**
   * Give matching references the same anonymous number. A label and the field it names both get
   * field-1 even if the label comes first.
   */
  const id = (value) => {
    check(value.length > 0, 'EMPTY_ID');
    if (!ids.has(value)) ids.set(value, ids.size + 1);
    return 'field-' + ids.get(value);
  };
  /**
   * Keep only safe control structure. For example, a checkbox can stay required, but an
   * instruction to calculate that state at runtime needs a rendered check.
   */
  function render(node) {
    if (ts.isJsxText(node)) return node.text.trim() ? 'x' : '';
    if (ts.isJsxExpression(node) && !node.expression) return '';
    check(ts.isJsxElement(node) || ts.isJsxSelfClosingElement(node), 'DYNAMIC_FORM');
    const tag = node.openingElement ?? node;
    const kind = tag.tagName.getText(file);
    /**
     * Repeat the same safe conversion for nested elements. A wrapper around a label and a text
     * box still yields the two related elements.
     */
    const children = () => node.children?.map(render).join('') ?? '';
    if (!['form', 'label', 'fieldset', 'input', 'textarea', 'select', 'option'].includes(kind)) {
      check(
        !['script', 'style', 'template', 'details'].includes(kind) &&
          !/(Input|Select|Textarea|TextArea|Field|Checkbox|Radio|Switch)$/.test(kind),
        'UNSUPPORTED_MARKUP',
      );
      check(
        !tag.attributes.properties.some(
          (p) =>
            !ts.isJsxAttribute(p) ||
            ['hidden', 'inert', 'aria-hidden'].includes(p.name.getText(file)),
        ),
        'UNSUPPORTED_MARKUP',
      );
      return children();
    }
    let attrs = '';
    for (const prop of tag.attributes.properties) {
      check(ts.isJsxAttribute(prop), 'DYNAMIC_FORM');
      const key = prop.name.getText(file);
      const value = prop.initializer;
      if (['required', 'disabled', 'readOnly', 'multiple', 'hidden', 'inert'].includes(key)) {
        if (
          value &&
          ts.isJsxExpression(value) &&
          value.expression?.kind === ts.SyntaxKind.FalseKeyword
        )
          continue;
        check(
          !value ||
            (ts.isJsxExpression(value) && value.expression?.kind === ts.SyntaxKind.TrueKeyword),
          'DYNAMIC_FORM',
        );
        attrs += ' ' + key;
      } else if (['aria-required', 'aria-hidden', 'aria-disabled', 'aria-readonly'].includes(key)) {
        check(
          value && ts.isStringLiteral(value) && ['true', 'false'].includes(value.text),
          'DYNAMIC_FORM',
        );
        attrs += ' ' + key + '="' + value.text + '"';
      } else if (['type', 'htmlFor', 'id', 'aria-label'].includes(key)) {
        check(value && ts.isStringLiteral(value), 'DYNAMIC_FORM');
        if (key === 'type') {
          check(
            /^(?:text|email|url|tel|number|search|date|month|time|week|datetime-local|radio|checkbox|password|hidden|file|range|color)$/.test(
              value.text,
            ),
            'BAD_FIELD_TYPE',
          );
          attrs += ' type="' + value.text + '"';
        } else if (key === 'aria-label') {
          if (value.text.trim()) attrs += ' aria-label="label"';
        } else attrs += ' ' + (key === 'htmlFor' ? 'for' : 'id') + '="' + id(value.text) + '"';
      } else if (['minLength', 'maxLength', 'min', 'max', 'step', 'pattern'].includes(key)) {
        // Only the presence of a constraint matters for this inventory.
        attrs += ' ' + key + '="1"';
      }
    }
    const start = '<' + kind + attrs + '>';
    if (kind === 'input') return start;
    return start + (kind === 'textarea' ? '' : children()) + '</' + kind + '>';
  }
  return render(forms[0]);
}

/**
 * Use the built landing page to check its real heading and pause switch. Expecting the switch
 * to stay off after a click is the deliberate failure.
 */
function invoice(load) {
  const html = load('.next/server/app/index.html');
  // Exact, inert fragments from the built public landing page. No Next.js scripts.
  const heading = html.match(
    /<h1 id="landing-title">([A-Za-z .,!?'-]+<em>[A-Za-z .,!?'-]+<\/em>)<\/h1>/,
  );
  const control = html.match(
    /<label class="invoice-motion-control"><input type="checkbox"\/> ([A-Za-z ]+)<\/label>/,
  );
  check(heading && control, 'INVOICE_MARKUP_CHANGED');
  const page =
    '<h1 data-testid="title">' +
    heading[1] +
    '</h1><label><input data-testid="pause" type="checkbox"> ' +
    control[1] +
    '</label>';
  const steps = [
    { action: 'expectText', testId: 'title', value: 'Turn your work into an invoice.' },
    { action: 'expectChecked', testId: 'pause', value: 'false' },
    { action: 'click', testId: 'pause' },
  ];
  return {
    framework: 'Next.js',
    route: '/',
    page,
    cases: [
      {
        id: 'baseline',
        fields: 1,
        required: 0,
        steps: [...steps, { action: 'expectChecked', testId: 'pause', value: 'true' }],
      },
    ],
    negative: {
      path: '/',
      steps: [...steps, { action: 'expectChecked', testId: 'pause', value: 'false' }],
      code: 'CHECKED_MISMATCH',
    },
  };
}

/**
 * Load the local exam module in a minimal page. Check the actual access message because a page
 * with a problem can still return HTTP 200. In the workflow profile, compare the
 * built confirmation route with the error route. No exam is taken or submitted.
 * @see https://github.com/dhananjaykakade/evolve-ai-updated/blob/cada16be81eef58af8e6467f797c992594f0b47e/Evolve-Exam/src/pages/SubmittedTest.tsx
 * @see https://github.com/dhananjaykakade/evolve-ai-updated/blob/cada16be81eef58af8e6467f797c992594f0b47e/Evolve-Exam/src/pages/TestError.tsx
 * @see https://developer.mozilla.org/en-US/docs/Web/API/MutationObserver
 */
function exam(load, workflow) {
  const html = load('dist/index.html');
  const modules = [
    ...html.matchAll(
      /<script type="module"(?: crossorigin)? src="(\/assets\/[a-zA-Z0-9_-]+\.js)"/g,
    ),
  ];
  check(modules.length === 1 && html.includes('<div id="root"></div>'), 'EXAM_MARKUP_CHANGED');
  const js = load('dist' + modules[0][1], 2 << 20);
  if (workflow) {
    // Name the app's own heading and alerts without adding any text or changing visibility.
    const page = `<div id="root"></div><script>
      new MutationObserver(() => {
        for (const el of document.querySelectorAll('#root h1')) el.dataset.testid='title';
        for (const el of document.querySelectorAll('#root [role=alert]')) el.dataset.testid='alert';
      }).observe(document.getElementById('root'), {childList:true,subtree:true});
    </script><script type="module" src="/bundle.js"></script>`;
    const steps = [
      { action: 'expectText', testId: 'title', value: 'Test Submitted Successfully!' },
    ];
    return {
      framework: 'React + Vite',
      route: '/submitted',
      page,
      js,
      errorTestId: 'alert',
      cases: [
        {
          id: 'confirmation',
          fields: 0,
          required: 0,
          steps,
          workflow: { checkpoints: [1], matched: 1 },
        },
      ],
      negative: {
        path: '/error',
        steps,
        code: 'SCREEN_ERROR',
        workflow: { checkpoints: [1], matched: 0 },
      },
    };
  }
  // Mark the app's own alert for the existing exact-text assertion. Ignore CDN tags.
  const page =
    '<div id="root"></div><script>new MutationObserver((_,watch)=>{const el=document.querySelector("[role=alert]");if(el){el.dataset.testid="alert";watch.disconnect()}}).observe(document.body,{childList:true,subtree:true})</script><script type="module" src="/bundle.js"></script>';
  return {
    framework: 'React + Vite',
    route: '/error',
    page,
    js,
    cases: [
      {
        id: 'baseline',
        fields: 0,
        required: 0,
        steps: [
          {
            action: 'expectText',
            testId: 'alert',
            value: 'Invalid test configuration or access denied',
          },
        ],
      },
    ],
    negative: { path: '/brewqa-missing-page', code: 'CONSOLE_ERROR' },
  };
}

/**
 * Check a disposable invoice. Opening both optional sections should reveal eleven more
 * controls. Adding one line reveals six and removing it should keep the first description.
 */
function editor(js) {
  /**
   * Make an exact check for the displayed row count. The text 2 is expected after one extra
   * line is added.
   */
  const count = (value) => ({ action: 'expectText', testId: 'count', value });
  const retained = { action: 'expectValue', testId: 'first', value: 'Demo service' };
  const add = [
    { action: 'fill', testId: 'first', value: 'Demo service' },
    { action: 'click', testId: 'add' },
    count('2'),
    retained,
    { action: 'expectVisible', testId: 'second' },
  ];
  return {
    framework: 'Next.js',
    route: '/',
    js,
    guided: true,
    examples: ['Demo service'],
    page: '<div id="root"></div><script src="/bundle.js"></script>',
    cases: [
      {
        id: 'initial',
        steps: [
          count('1'),
          { action: 'toggle', testId: 'branding' },
          { action: 'expectVisible', testId: 'logo' },
          { action: 'toggle', testId: 'payment' },
          { action: 'expectVisible', testId: 'instructions' },
          { action: 'toggle', testId: 'branding' },
          { action: 'expectHidden', testId: 'logo' },
          { action: 'toggle', testId: 'payment' },
          { action: 'expectHidden', testId: 'instructions' },
        ],
        // Each checkpoint names a completed step, the visible count and the hidden count.
        checkpoints: [
          [1, 26, 11],
          [3, 33, 4],
          [5, 37, 0],
          [7, 30, 7],
          [9, 26, 11],
        ],
        sensitiveKind: 'file',
        fields: 26,
        hidden: 11,
        required: 0,
      },
      { id: 'added', steps: add, checkpoints: [[5, 32, 11]], fields: 32, hidden: 11, required: 0 },
      {
        id: 'removed',
        steps: [...add, { action: 'click', testId: 'remove' }, count('1'), retained],
        checkpoints: [
          [5, 32, 11],
          [8, 26, 11],
        ],
        fields: 26,
        hidden: 11,
        required: 0,
      },
    ],
    negative: { path: '/', steps: [...add, count('1')], code: 'TEXT_MISMATCH' },
  };
}

/**
 * Exercise Evolve AI's student form in isolation. After correcting an email the password
 * must still be flagged. The test never enters a password or creates a student account.
 */
function student(js) {
  /** Check one field after the form's own validation runs, for example an invalid email. */
  const validity = (testId, value) => ({ action: 'expectValidity', testId, value });
  const review = { action: 'submit', testId: 'review' };
  const malformed = [
    { action: 'fill', testId: 'name', value: 'Sam Taylor' },
    { action: 'fill', testId: 'email', value: 'sam' },
    review,
    validity('email', 'invalid'),
    validity('password', 'invalid'),
    validity('name', 'valid'),
  ];
  const corrected = [
    ...malformed,
    { action: 'fill', testId: 'email', value: 'sam@example.test' },
    validity('email', 'valid'),
    validity('password', 'invalid'),
    { action: 'expectValue', testId: 'email', value: 'sam@example.test' },
  ];
  /** All three inputs stay on screen even as each error appears or clears. */
  const sample = (id, steps, invalid) => ({
    id,
    steps,
    invalid,
    fields: 3,
    hidden: 0,
    required: 0,
    sensitiveKind: 'password',
    checkpoints: [[steps.length, 3, 0]],
  });
  return {
    framework: 'React + Vite',
    route: '/',
    js,
    guided: true,
    examples: ['Sam Taylor', 'sam@example.test'],
    page: '<div id="root"></div><script src="/bundle.js"></script>',
    cases: [
      sample(
        'empty',
        [
          review,
          validity('name', 'invalid'),
          validity('email', 'invalid'),
          validity('password', 'invalid'),
        ],
        3,
      ),
      sample('malformed', malformed, 2),
      sample('corrected', corrected, 1),
    ],
    negative: {
      path: '/',
      steps: [...corrected, validity('email', 'invalid')],
      code: 'VALIDITY_MISMATCH',
    },
  };
}

/**
 * Start at USD 40.00 in the real editor. A 10% discount leaves USD 36.00.
 * At 100% the line is free. One hundredth more should trigger the app's own error.
 * The workflow follows the visible line total and stops when that error appears.
 * @see https://github.com/dhananjaykakade/get-invoice/blob/2b99885ba4a9701549f64c703ea9b7fb748070f4/src/modules/invoices/domain.ts
 */
function discount(js, workflow) {
  /** Enter only made-up details. There is no Save step. */
  const fill = (testId, value) => ({ action: 'fill', testId, value });
  /** Compare the amount shown on the first invoice line with a reviewed amount. */
  const total = (value) => ({ action: 'expectText', testId: 'total', value });
  /** Verify the starting price before checking one discount or its rejection. */
  const example = (id, kind, percent, result) => {
    const steps = [
      fill('number', 'DEMO-1'),
      fill('company', 'Example Studio'),
      fill('client', 'Example Buyer'),
      fill('first', 'Demo service'),
      fill('quantity', '2'),
      fill('price', '20'),
      total('USD 40.00'),
      fill('discount', percent),
      result,
    ];
    return {
      id,
      steps,
      fields: 26,
      hidden: 11,
      required: 0,
      checkpoints: [[steps.length, 26, 11]],
      rule: { case: kind, expected: 'approvedText', observed: 'approvedText' },
    };
  };
  const regular = example('ten-percent', 'valid', '10', total('USD 36.00'));
  if (workflow) {
    const opening = { action: 'expectText', testId: 'add', value: 'Add line item' };
    const steps = [opening, ...regular.steps];
    const checkpoints = [1, 8, 10];
    return {
      ...editor(js),
      errorTestId: 'discount-error',
      cases: [
        {
          id: 'line-total',
          steps,
          fields: 26,
          hidden: 11,
          required: 0,
          checkpoints: [[10, 26, 11]],
          workflow: { checkpoints, matched: 3 },
        },
      ],
      // The editor validates the change as soon as it is typed. Even though
      // Add line item is still visible, the visit must stop at the discount.
      negative: {
        path: '/',
        steps: [...steps.slice(0, -2), fill('discount', '100.01'), opening],
        failedStep: 9,
        code: 'SCREEN_ERROR',
        workflow: { checkpoints, matched: 2 },
      },
    };
  }
  return {
    ...editor(js),
    cases: [
      regular,
      example('over-limit', 'invalid', '100.01', {
        action: 'expectText',
        testId: 'discount-error',
        value: 'Enter a percentage from 0 to 100.',
      }),
      example('full-discount', 'boundary', '100', total('USD 0.00')),
    ],
    negative: {
      path: '/',
      steps: [...regular.steps.slice(0, -1), total('USD 35.99')],
      code: 'TEXT_MISMATCH',
      rule: { ...regular.rule, observed: 'differentText' },
    },
  };
}

/**
 * Check the real two-character minimum. Wait for the password error to confirm
 * that validation ran before treating a name without an error as acceptable.
 * @see https://github.com/dhananjaykakade/evolve-ai-updated/blob/cada16be81eef58af8e6467f797c992594f0b47e/Evolve-main/src/components/forms/StudentForm.tsx
 */
function studentName(js) {
  /** Keep the password empty so even the two-letter example cannot create an account. */
  const example = (id, kind, name, expected) => {
    const steps = [
      { action: 'fill', testId: 'name', value: name },
      { action: 'fill', testId: 'email', value: 'sam@example.test' },
      { action: 'submit', testId: 'review' },
      { action: 'expectValidity', testId: 'password', value: 'invalid' },
      { action: 'expectValidity', testId: 'name', value: expected },
    ];
    return {
      id,
      steps,
      fields: 3,
      hidden: 0,
      required: 0,
      sensitiveKind: 'password',
      invalid: expected === 'valid' ? 1 : 2,
      checkpoints: [[steps.length, 3, 0]],
      rule: { case: kind, expected, observed: expected === 'valid' ? 'valid' : 'ariaInvalid' },
    };
  };
  return {
    ...student(js),
    cases: [
      example('three-letters', 'valid', 'Sam', 'valid'),
      example('one-letter', 'invalid', 'J', 'invalid'),
      example('two-letters', 'boundary', 'Jo', 'valid'),
    ],
    negative: {
      path: '/',
      steps: example('control', 'valid', 'J', 'valid').steps,
      code: 'VALIDITY_MISMATCH',
      rule: { case: 'valid', expected: 'valid', observed: 'ariaInvalid' },
    },
  };
}

/**
 * Resolve the operator’s chosen directory and refuse ambiguous locations. A drive root or a
 * link cannot stand in for an approved project.
 */
export function approvedRoot(root) {
  check(
    root && isAbsolute(root) && !/^[\\/]{2}/.test(root) && !lstatSync(root).isSymbolicLink(),
    'EXPLICIT_ROOT_REQUIRED',
  );
  const dir = realpathSync(root);
  check(resolve(dir, '..') !== dir && lstatSync(dir).isDirectory(), 'BAD_ROOT');
  return dir;
}

/**
 * Record two real components without saving an invoice or registering a student.
 * The invoice uses the app's own total. The student fixture confirms both
 * synthetic answers reached their fields. It never reads the password field.
 * @see https://github.com/dhananjaykakade/get-invoice/blob/2b99885ba4a9701549f64c703ea9b7fb748070f4/src/modules/invoices/domain.ts
 * @see https://github.com/dhananjaykakade/evolve-ai-updated/blob/cada16be81eef58af8e6467f797c992594f0b47e/Evolve-main/src/components/forms/StudentForm.tsx
 */
function recording(js, invoiceCheck) {
  const fixture = invoiceCheck ? discount(js, true) : student(js);
  const workflow = fixture.cases[0].steps;
  const fields = invoiceCheck
    ? workflow.filter((step) => step.action === 'fill')
    : ['name', 'email'].map((testId, i) => ({
        action: 'fill',
        testId,
        value: fixture.examples[i],
      }));
  const labels = invoiceCheck
    ? ['Sample number', 'Studio', 'Buyer', 'Description', 'Quantity', 'Unit price', 'Discount']
    : ['Student name', 'Contact address'];
  const choices = fields.map((step, i) => ({ ...step, label: labels[i] }));
  const order = invoiceCheck ? [1, 3, 2, 4, 6, 5, 7] : [2, 1];
  const steps = invoiceCheck
    ? [workflow[0], workflow.at(-1)]
    : [
        { action: 'expectText', testId: 'review', value: 'Check sample' },
        { action: 'expectText', testId: 'progress', value: 'Both samples present' },
      ];
  const page =
    fixture.page +
    (invoiceCheck
      ? ''
      : `<p data-testid="progress"></p><script>
    // Indicate that both sample values reached the controls, without echoing them.
    document.addEventListener('input',()=>{
      const form=document.querySelector('#root form');
      const ready=form.elements.namedItem('name').value==='Sam Taylor' &&
        form.elements.namedItem('email').value==='sam@example.test';
      document.querySelector('[data-testid="progress"]').textContent=ready?'Both samples present':'';
    });
  </script>`);
  // Change the accessible name on the SAME test ID. A missing element or a
  // different HTTP response would not prove that replay compared the controls.
  const changed = invoiceCheck ? 'quantity' : 'name';
  const different =
    page +
    `<script>
    // React may have rendered already. Check once now and again when a control mounts.
    const mark=()=>{
      const field=document.querySelector('[data-testid="${changed}"]');
      if (!field) return;
      observer.disconnect();
      field.setAttribute('aria-label','Different destination');
      field.addEventListener('input',()=>{throw Error('Unexpected edit')});
    };
    const observer=new MutationObserver(mark);
    observer.observe(document.getElementById('root'),{childList:true,subtree:true,attributes:true});
    mark();
  </script>`;
  return {
    js,
    page,
    framework: fixture.framework,
    route: fixture.route,
    errorTestId: invoiceCheck ? 'discount-error' : 'unexpected-error',
    choices,
    order,
    cases: [
      { id: 'practice', steps, workflow: { checkpoints: [1, order.length + 2], matched: 2 } },
    ],
    negative: {
      path: '/',
      page: different,
      code: 'REPLAY_TARGET_CHANGED',
      failedStep: invoiceCheck ? 7 : 3,
      workflow: { checkpoints: [1, order.length + 2], matched: 1 },
    },
  };
}

/**
 * Turn the agreed cases into browser checks at the temporary local address. Each check starts
 * fresh so the removal case must first add a line.
 */
export function planFor(suite, target) {
  /**
   * Build one required page visit with its approved steps and assets. The static form needs no
   * script, while the exam uses one local bundle.
   */
  const task = (id, path, steps, rule) => ({
    id,
    kind: 'browser',
    method: 'GET',
    path,
    expect: { status: 200 },
    timeoutMs: 15000,
    dependsOn: [],
    required: true,
    audit: true,
    ruleCase: rule?.case,
    errorTestId: suite.errorTestId,
    choices: suite.choices,
    steps,
    assets: suite.js ? ['/bundle.js'] : undefined,
  });
  let schemaVersion = suite.guided ? '1.5' : '1.4';
  if (suite.cases[0].rule) schemaVersion = '1.6';
  if (suite.errorTestId) schemaVersion = '1.7';
  if (suite.choices) schemaVersion = '1.8';
  return {
    schemaVersion,
    planId: 'local-regression',
    target,
    profile: 'americano',
    tasks: [
      ...suite.cases.map((c) => task(c.id, suite.route, c.steps, c.rule)),
      ...(suite.choices
        ? []
        : [task('control', suite.negative.path, suite.negative.steps, suite.negative.rule)]),
    ],
  };
}

/**
 * Keep each component beside its only permitted bundle. For example, the
 * invoice replay must never load the student form, even if both files exist.
 */
const components = new Map([
  ['editor', { file: 'invoice-editor.js', build: editor }],
  ['discount', { file: 'invoice-editor.js', build: discount }],
  ['invoice-workflow', { file: 'invoice-editor.js', build: (js) => discount(js, true) }],
  ['invoice-replay', { file: 'invoice-editor.js', build: (js) => recording(js, true) }],
  ['student', { file: 'evolve-student.js', build: student }],
  ['name', { file: 'evolve-student.js', build: studentName }],
  ['student-replay', { file: 'evolve-student.js', build: (js) => recording(js, false) }],
]);

/**
 * Pick a supported project and bind the requested checks to the selected files. Changing the
 * expected number of required fields changes the review fingerprint.
 */
export function prepare({ root, profile, source, fields, required, browser, bundle }) {
  const component = components.get(profile);
  check(
    (component || ['invoice', 'exam', 'exam-workflow', 'form'].includes(profile)) &&
      ['chrome', 'chromium', 'edge'].includes(browser),
    'BAD_PROFILE_OR_BROWSER',
  );
  check(component || bundle === undefined, 'UNUSED_OPTIONS');
  const dir = approvedRoot(root);
  const hash = createHash('sha256').update(JSON.stringify([dir, profile, browser]));
  /**
   * Read the next named input under the same approved folder. A normal page gets a smaller size
   * allowance than a compiled browser script.
   */
  const load = (file, limit = 256 << 10) => read(dir, file, limit, hash);
  let suite;
  if (profile === 'form') {
    check(
      source &&
        /^(?:app|src|components|pages)\/(?:[a-zA-Z0-9_()[\]@-]+\/){0,20}[a-zA-Z0-9_-]+\.tsx$/.test(
          source,
        ),
      'BAD_FORM_SOURCE',
    );
    check(
      /^[1-9]\d{0,2}$/.test(fields) &&
        Number(fields) <= 256 &&
        /^(?:0|[1-9]\d{0,2})$/.test(required) &&
        Number(required) <= Number(fields),
      'BAD_EXPECTATION',
    );
    const page = formMarkup(load(source));
    suite = {
      framework: 'Next.js',
      route: '/',
      page,
      cases: [{ id: 'baseline', fields: Number(fields), required: Number(required) }],
      negative: { path: '/missing-label', page: page + '<input>', code: 'DOM_ISSUES' },
    };
  } else {
    check(source === undefined && fields === undefined && required === undefined, 'UNUSED_OPTIONS');
    if (component) {
      const assets = approvedRoot(bundle);
      hash.update(JSON.stringify(assets));
      suite = component.build(read(assets, component.file, 2 << 20, hash));
    } else suite = profile === 'invoice' ? invoice(load) : exam(load, profile === 'exam-workflow');
  }
  const digest = hash.update(JSON.stringify([suite, planFor(suite, 'loopback')])).digest('hex');
  return { dir, suite, digest };
}
