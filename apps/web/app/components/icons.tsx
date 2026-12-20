/**
 * These small drawings accompany text links and actions. Screen readers can use the surrounding
 * text without reading out the shapes.
 *
 * @see https://brand.github.com/foundations/logo
 */

/** Draw the BrewQA cup used alongside the product name. */
export function Cup() {
  return (
    <svg viewBox="0 0 38 34" width="33" height="30" fill="none" aria-hidden="true">
      <path
        d="M27 12h3a5.5 5.5 0 1 1 0 11h-4M9 2c-2 3 3 3 1 6m6-6c-2 3 3 3 1 6m6-6c-2 3 3 3 1 6"
        stroke="currentColor"
        strokeWidth="2.15"
        strokeLinecap="round"
      />
      <path
        fill="currentColor"
        fillRule="evenodd"
        d="M2 11h27v6a13.5 13.5 0 1 1-27 0Zm7.4 8.8 5.1 5.2 8.4-9-1.9-1.8-6.6 7-3.2-3.2Z"
      />
    </svg>
  );
}
/** Show the direction of a link, with a different angle for links leaving the site. */
export function Chevron({ external = false }: { external?: boolean }) {
  return (
    <svg width="18" height="18" viewBox="0 0 20 20" fill="none" aria-hidden="true">
      <path
        d={external ? 'M5 15 15 5M5 5h10v10' : 'm7.5 4.5 5.5 5.5-5.5 5.5'}
        stroke="currentColor"
        strokeWidth="1.8"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  );
}
/** Draw the play symbol used for starting an example. */
export function Play() {
  return (
    <svg viewBox="0 0 24 24" width="21" height="21" fill="none" aria-hidden="true">
      <circle cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="1.6" />
      <path fill="currentColor" d="M9.5 7.2v9.6l7.5-4.8Z" />
    </svg>
  );
}
/**
 * Identify a link to GitHub with its familiar mark. See the GitHub brand guidance for use of
 * the mark.
 */
export function GitHub() {
  return (
    <svg aria-hidden="true" width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
      <path d="M12 .7A11.5 11.5 0 0 0 8.4 23.1c.6.1.8-.3.8-.6v-2.2c-3.1.7-3.9-1.3-3.9-1.3-.5-1.4-1.3-1.8-1.3-1.8-1.1-.7.1-.7.1-.7 1.2.1 1.8 1.2 1.8 1.2 1 1.8 2.7 1.3 3.4 1 .1-.8.4-1.3.7-1.6-2.6-.3-5.3-1.3-5.3-5.7 0-1.3.5-2.4 1.2-3.2-.1-.3-.5-1.5.2-3.1 0 0 .9-.3 3.2 1.2a11.2 11.2 0 0 1 5.8 0C17.3 4.8 18.3 5 18.3 5c.7 1.7.3 2.9.2 3.2.8.8 1.2 1.9 1.2 3.2 0 4.4-2.7 5.4-5.3 5.7.4.4.8 1.1.8 2.1v3.3c0 .3.2.7.8.6A11.5 11.5 0 0 0 12 .7Z" />
    </svg>
  );
}
