/* global document */
/**
 * This working example uses the name the visitor entered. Typing Sam and clicking the button
 * produces “Hello, Sam!” after a short delay.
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
    result.textContent = 'Hello, ' + input.value + '!';
  }, 80);
});
