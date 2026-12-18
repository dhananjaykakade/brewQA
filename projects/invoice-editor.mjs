/**
 * This miniature invoice editor uses real controls and disposable data. Add an item, remove it,
 * and check whether the first description survived. No invoice goes to a customer.
 *
 * @see https://react.dev/reference/react-dom/client/createRoot
 * @see https://react.dev/reference/react
 * @see https://github.com/dhananjaykakade/get-invoice
 * @see https://esbuild.github.io/api/
 */

// Bundle this entry on stdin from a reviewed Get Invoice checkout. It runs
// only in the disposable browser, with synthetic state and no submit action.
import { createElement, useLayoutEffect, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { InvoiceFields } from './src/modules/invoices/editor-fields';
import { newInvoice } from './src/modules/invoices/domain';

/**
 * Mount the invoice fields with a fixed date and a count that BrewQA can read. Adding a second
 * row should change the count from 1 to 2 without submitting the form.
 */
function EditorFixture() {
  const [invoice, setInvoice] = useState(() => newInvoice('2026-01-01'));
  /**
   * Apply a change to the latest draft. Editing one description keeps the invoice date and the
   * other lines intact.
   */
  const update = (change) =>
    setInvoice((current) => ({
      ...current,
      ...(typeof change === 'function' ? change(current) : change),
    }));
  useLayoutEffect(() => {
    // Mark the real collapsible sections without opening them or touching a file input.
    for (const summary of globalThis.document.querySelectorAll('details > summary')) {
      if (summary.textContent.trim() === 'Branding and authorization') {
        summary.dataset.testid = 'branding';
        summary.parentElement.querySelector('input[type=file]').dataset.testid = 'logo';
      }
      if (summary.textContent.trim() === 'Payment and footer') {
        summary.dataset.testid = 'payment';
        summary.parentElement.querySelector('textarea').dataset.testid = 'instructions';
      }
    }
    const items = globalThis.document.getElementById('invoice-items');
    for (const button of items.querySelectorAll('button')) {
      if (button.textContent.trim() === 'Add line item') button.dataset.testid = 'add';
      if (button.textContent.trim() === 'Remove line 2') button.dataset.testid = 'remove';
    }
    const [first, second] = items.querySelectorAll('textarea');
    if (first) first.dataset.testid = 'first';
    if (second) second.dataset.testid = 'second';
  });
  return createElement(
    'form',
    { onSubmit: (event) => event.preventDefault() },
    createElement(InvoiceFields, {
      invoice,
      update,
      fail: () => {
        throw new Error('Editor rejected input');
      },
    }),
    createElement('p', { 'data-testid': 'count' }, invoice.lines.length),
  );
}

createRoot(globalThis.document.getElementById('root')).render(createElement(EditorFixture));
