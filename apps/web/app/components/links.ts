/**
 * The website links to one source repository. Keeping its address here lets every guide point
 * to the same project.
 */

/** Use this address for project links such as the contribution page's link to GitHub. */
export const repository = 'https://github.com/dhananjaykakade/brewQA';

/**
 * A preview can introduce a guide before it reaches the main branch. Link to the copy
 * that was built for review, using only a full Git commit ID. For example, a branch name
 * or an incomplete ID falls back to the published files on main.
 *
 * @see https://vercel.com/docs/environment-variables/system-environment-variables
 */
export function sourceRoot(environment?: string, commit?: string) {
  const revision =
    environment === 'preview' && commit && /^[0-9a-f]{40}$/i.test(commit) ? commit : 'main';
  return repository + '/blob/' + revision + '/';
}

/** Start file links here. Adding README.md opens the project overview for this build. */
export const source = sourceRoot(process.env.VERCEL_ENV, process.env.VERCEL_GIT_COMMIT_SHA);
