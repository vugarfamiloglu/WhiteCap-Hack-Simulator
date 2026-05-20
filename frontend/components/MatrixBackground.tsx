'use client';

import { useEffect, useMemo } from 'react';

// Subtle "falling columns" background — looks like a matrix rain dialed
// way down so it doesn't fight the foreground content. Pure CSS, no canvas.
interface Props {
  density?: number;   // how many columns (default 24)
  intensity?: number; // 0-1, opacity multiplier (default 0.35)
}

export default function MatrixBackground({ density = 24, intensity = 0.35 }: Props) {
  const columns = useMemo(() => {
    return Array.from({ length: density }).map((_, i) => {
      const left = (i / density) * 100 + Math.random() * (100 / density);
      const duration = 6 + Math.random() * 14;
      const delay = -Math.random() * duration;
      const length = 6 + Math.floor(Math.random() * 10);
      const chars = Array.from({ length }).map(() =>
        String.fromCharCode(0x30a0 + Math.floor(Math.random() * 96)));
      return { left, duration, delay, chars };
    });
  }, [density]);

  // Refresh the character set every few seconds so it doesn't look static.
  useEffect(() => {
    const id = setInterval(() => {
      document.querySelectorAll<HTMLDivElement>('[data-matrix-col]').forEach((el) => {
        Array.from(el.querySelectorAll<HTMLSpanElement>('span')).forEach((s) => {
          if (Math.random() < 0.3) {
            s.textContent = String.fromCharCode(0x30a0 + Math.floor(Math.random() * 96));
          }
        });
      });
    }, 600);
    return () => clearInterval(id);
  }, []);

  return (
    <div className="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden="true">
      {columns.map((c, i) => (
        <div
          key={i}
          data-matrix-col
          className="absolute -top-40 flex flex-col items-center font-mono text-[11px] leading-tight text-brand-400"
          style={{
            left: `${c.left}%`,
            opacity: intensity,
            animation: `matrix-fall ${c.duration}s linear infinite`,
            animationDelay: `${c.delay}s`,
            textShadow: '0 0 6px rgba(16,185,129,0.7)',
          }}
        >
          {c.chars.map((ch, j) => (
            <span
              key={j}
              style={{
                opacity: Math.max(0.15, 1 - j / c.chars.length),
                color: j === 0 ? '#d1fae5' : undefined,
              }}
            >
              {ch}
            </span>
          ))}
        </div>
      ))}
    </div>
  );
}
