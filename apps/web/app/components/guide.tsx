import type { ReactNode } from 'react';

interface GuideProps {
  title: string;
  sections: readonly (readonly [id: string, label: string])[];
  children: ReactNode;
}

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
