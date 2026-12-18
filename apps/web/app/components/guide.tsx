/**
 * Long guides share a table of contents. For example, a reader on a phone can open “On this
 * page” to jump directly to installation.
 *
 * @see https://react.dev/reference/react
 */

import type { ReactNode } from 'react';

/** Supply the title, section names and matching page anchors along with the article. */
interface GuideProps {
  title: string;
  sections: readonly (readonly [id: string, label: string])[];
  children: ReactNode;
}

/** Build the links once for both the desktop sidebar and the expandable phone menu. */
export function Guide({ title, sections, children }: GuideProps) {
  const links = sections.map(([id, label]) => (
    <a key={id} href={'#' + id}>
      {label}
    </a>
  ));

  return (
    <div className="shell docs">
      <nav className="index" aria-label="On this page">
        <strong>{title}</strong>
        {links}
      </nav>
      <details className="mobile-index">
        <summary>On this page</summary>
        <nav aria-label={title}>{links}</nav>
      </details>
      <article>{children}</article>
    </div>
  );
}
