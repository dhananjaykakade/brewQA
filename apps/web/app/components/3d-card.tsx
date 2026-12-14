'use client';

// Aceternity UI 3D Card Effect, adapted from ui.aceternity.com/registry/3d-card.json.
// One product layer, normalized tilt and a stationary pointer surface.
import type { PointerEvent, ReactNode } from 'react';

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

function reset(event: PointerEvent<HTMLDivElement>) {
  event.currentTarget.style.removeProperty('--yaw');
  event.currentTarget.style.removeProperty('--pitch');
}

export function CardContainer({ children }: { children: ReactNode }) {
  return (
    <div className="product" onPointerMove={move} onPointerLeave={reset} onPointerCancel={reset}>
      <div className="card-body">
        <div className="card-item">{children}</div>
      </div>
    </div>
  );
}
