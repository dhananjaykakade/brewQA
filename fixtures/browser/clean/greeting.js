/* global document */
const input = document.querySelector('[data-testid="name"]');
const button = document.querySelector('[data-testid="greet"]');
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
