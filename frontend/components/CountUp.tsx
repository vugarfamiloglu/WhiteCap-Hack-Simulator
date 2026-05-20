'use client';

import { useEffect, useRef, useState } from 'react';

// Animates a number from its previous value to the new one over ~500ms.
// Used in the header to make point increments feel earned.
interface Props {
  value: number;
  durationMs?: number;
  className?: string;
}

export default function CountUp({ value, durationMs = 600, className }: Props) {
  const [display, setDisplay] = useState(value);
  const previous = useRef(value);
  const rafRef = useRef<number | null>(null);

  useEffect(() => {
    const from = previous.current;
    const to = value;
    if (from === to) return;

    const start = performance.now();
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / durationMs);
      // ease-out cubic so the number rushes in then settles.
      const eased = 1 - Math.pow(1 - t, 3);
      setDisplay(Math.round(from + (to - from) * eased));
      if (t < 1) {
        rafRef.current = requestAnimationFrame(tick);
      } else {
        previous.current = to;
      }
    };
    rafRef.current = requestAnimationFrame(tick);

    return () => {
      if (rafRef.current !== null) cancelAnimationFrame(rafRef.current);
    };
  }, [value, durationMs]);

  return <span className={className}>{display.toLocaleString()}</span>;
}
