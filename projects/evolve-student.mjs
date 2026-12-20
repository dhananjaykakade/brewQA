/**
 * Mount Evolve AI's actual student form with an empty password and no account service.
 * For example, correcting a malformed email should clear only the email error.
 * Bundle this entry from the reviewed Evolve-main checkout, never from a running app.
 *
 * @see https://github.com/dhananjaykakade/evolve-ai-updated
 * @see https://react.dev/reference/react-dom/client/createRoot
 * @see https://react-hook-form.com/docs/useform/handlesubmit
 * @see https://esbuild.github.io/api/
 */

import { createElement, useLayoutEffect } from 'react';
import { createRoot } from 'react-dom/client';
import StudentForm from './src/components/forms/StudentForm';

/**
 * Give the local controls stable test names. The component keeps its own labels,
 * validation and error handling. A successful registration callback is an error here.
 */
function StudentFixture() {
  useLayoutEffect(() => {
    const form = globalThis.document.querySelector('#root form');
    for (const name of ['name', 'email', 'password']) {
      form.elements.namedItem(name).dataset.testid = name;
    }
    form.querySelector('button[type="submit"]').dataset.testid = 'review';
  }, []);
  return createElement(StudentForm, {
    isLoading: false,
    submitLabel: 'Check sample',
    /** Fail closed if an empty password is ever accepted. No student is created. */
    onSubmit: () => {
      throw new Error('Unexpected acceptance of incomplete form');
    },
  });
}

createRoot(globalThis.document.getElementById('root')).render(createElement(StudentFixture));
