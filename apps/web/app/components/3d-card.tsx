'use client';

/**
 * The cup illustration tilts slightly under a mouse. The pointer stays over a fixed area even
 * as the picture moves, which keeps the effect steady.
 *
 * @see https://ui.aceternity.com/components/3d-card-effect
 * @see https://react.dev/reference/react
 */

// Aceternity UI 3D Card Effect, adapted from ui.aceternity.com/registry/3d-card.json.
// One product layer, normalized tilt and a stationary pointer surface.
import type { PointerEvent, ReactNode } from 'react';

/**
 * Turn the distance from the center into a small rotation. Leave the picture still for touch
 * and reduced-motion preferences.
 */
function move(event: PointerEvent<HTMLDivElement>) {
  if (
    event.pointerType !== 'mouse' ||
    !window.matchMedia(
      '(hover: hover) and (pointer: fine) and (prefers-reduced-motion: no-preference)',
    ).matches
  )
    return;
  const frame = event.currentTarget;
  const { left, top, width, height } = frame.getBoundingClientRect();
  frame.style.setProperty('--yaw', ((event.clientX - left) / width - 0.5) * 6 + 'deg');
  frame.style.setProperty('--pitch', (0.5 - (event.clientY - top) / height) * 5 + 'deg');
}

/**
 * Remove both angles when the pointer leaves so the illustration returns to its resting
 * position.
 */
function reset(event: PointerEvent<HTMLDivElement>) {
  event.currentTarget.style.removeProperty('--yaw');
  event.currentTarget.style.removeProperty('--pitch');
}

/** Wrap the illustration in a stationary frame and apply the movement to the layer inside it. */
export function CardContainer({ children }: { children: ReactNode }) {
  return (
    <div className="product" onPointerMove={move} onPointerLeave={reset} onPointerCancel={reset}>
      <div className="card-body">
        <div className="card-item">{children}</div>
      </div>
    </div>
  );
}
