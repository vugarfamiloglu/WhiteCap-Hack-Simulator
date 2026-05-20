import clsx from 'clsx';

interface Props {
  size?: number;
  className?: string;
  // When true, the inner mark gets a glowing pulse — used in the sidebar and hero.
  animated?: boolean;
}

// Hex-shield emblem with a stylised W inside.
// "White hat" -> shield. The W is built from straight strokes to read as
// terminal/circuitry rather than as a serif letter.
export default function Logo({ size = 36, className, animated }: Props) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 64 64"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      className={clsx(animated && 'drop-shadow-[0_0_12px_rgba(16,185,129,0.45)]', className)}
      aria-hidden="true"
    >
      <defs>
        <linearGradient id="wcGrad" x1="0" y1="0" x2="64" y2="64" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#34d399" />
          <stop offset="100%" stopColor="#059669" />
        </linearGradient>
        <linearGradient id="wcGradLight" x1="0" y1="0" x2="64" y2="64" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#6ee7b7" />
          <stop offset="100%" stopColor="#10b981" />
        </linearGradient>
      </defs>

      {/* Outer hex-shield */}
      <path
        d="M32 3 L56 17 L56 47 L32 61 L8 47 L8 17 Z"
        stroke="url(#wcGrad)"
        strokeWidth="2.5"
        strokeLinejoin="round"
        fill="rgba(16,185,129,0.04)"
      />

      {/* Inner accent ring */}
      <path
        d="M32 11 L48 21 L48 43 L32 53 L16 43 L16 21 Z"
        stroke="url(#wcGradLight)"
        strokeWidth="1"
        strokeOpacity="0.5"
        strokeLinejoin="round"
        fill="none"
      />

      {/* Stylised W — built from straight strokes for circuit feel */}
      <path
        d="M18 24 L24 42 L28 30 L32 42 L36 30 L40 42 L46 24"
        stroke="url(#wcGradLight)"
        strokeWidth="3"
        strokeLinecap="round"
        strokeLinejoin="round"
        fill="none"
        className={clsx(animated && 'animate-glow-pulse')}
      />

      {/* Tiny "cap" dot above — the "C" in WC, rendered as a hat tip */}
      <circle cx="32" cy="18" r="1.6" fill="#6ee7b7" />
    </svg>
  );
}
