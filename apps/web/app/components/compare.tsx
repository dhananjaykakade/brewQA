'use client';

/**
 * Two pictures of the same practice receipt share one frame. Moving the divider lets the reader
 * see exactly where the color changed.
 *
 * @see https://ui.aceternity.com/components/compare
 * @see https://react.dev/reference/react
 */

import Image from 'next/image';
import { useState } from 'react';

// Aceternity UI Compare, using a native slider for touch and keyboard support.
/**
 * Start halfway across the receipt. Drag the slider, tap it or use arrow keys to reveal more of
 * the original or changed picture.
 */
export function Compare() {
  const [position, setPosition] = useState(50);
  return (
    <figure className="comparison">
      <figcaption>
        <span>Original</span>
        <span>Changed</span>
      </figcaption>
      <div className="receipt">
        <Image
          src="/receipt-changed.png"
          width={840}
          height={914}
          unoptimized
          alt="Café receipt with a red Mark as ready button"
        />
        <Image
          src="/receipt-original.png"
          width={840}
          height={914}
          unoptimized
          alt="Original receipt with a green Mark as ready button"
          style={{ clipPath: 'inset(0 ' + (100 - position) + '% 0 0)' }}
        />
        <div className="rail" aria-hidden="true" style={{ left: position + '%' }}>
          <svg
            width="44"
            height="44"
            viewBox="0 0 44 44"
            fill="none"
            stroke="currentColor"
            strokeWidth="2.5"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="m18 16-6 6 6 6m8-12 6 6-6 6" />
          </svg>
        </div>
        <input
          type="range"
          aria-label="Compare receipt screenshots"
          min={0}
          max={100}
          value={position}
          aria-valuetext={position + '% original, ' + (100 - position) + '% changed'}
          onChange={(event) => setPosition(event.currentTarget.valueAsNumber)}
        />
      </div>
    </figure>
  );
}
