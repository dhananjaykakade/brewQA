/* global document */
/**
 * This deliberately broken example always greets a stranger. Typing Sam should make the check
 * fail and show why a successful page load alone is insufficient.
 */

/** Read the visitor's name from the labeled field. */
const input = document.querySelector('[data-testid="name"]');
/** Enable the greeting only after a trusted input event with a nonblank name. */
const button = document.querySelector('[data-testid="greet"]');
/**
 * Update the status area after a trusted click. The short delay lets the test practice waiting
 * for the answer.
 */
const result = document.querySelector('[data-testid="result"]');
input.addEventListener('input', (event) => {
  button.disabled = !event.isTrusted || !input.value.trim();
});
button.addEventListener('click', (event) => {
  if (!event.isTrusted) return;
  setTimeout(() => {
    result.textContent = 'Hello, stranger!';
  }, 80);
});
