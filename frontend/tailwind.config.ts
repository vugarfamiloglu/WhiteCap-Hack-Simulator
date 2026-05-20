import type { Config } from 'tailwindcss';

const config: Config = {
  darkMode: 'class',
  content: ['./app/**/*.{ts,tsx}', './components/**/*.{ts,tsx}', './lib/**/*.{ts,tsx}'],
  theme: {
    extend: {
      colors: {
        // Neon green — defender's hat, terminal phosphor.
        brand: {
          50: '#ecfdf5', 100: '#d1fae5', 200: '#a7f3d0', 300: '#6ee7b7',
          400: '#34d399', 500: '#10b981', 600: '#059669', 700: '#047857',
          800: '#065f46', 900: '#064e3b',
        },
        // Deep, almost-black surfaces for the operator-console feel.
        ink: {
          950: '#05080d',
          900: '#0a0e15',
          800: '#0f1520',
        },
      },
      fontFamily: {
        sans: ['Inter', 'system-ui', 'BlinkMacSystemFont', 'Segoe UI', 'sans-serif'],
        mono: ['JetBrains Mono', 'Fira Code', 'ui-monospace', 'Menlo', 'Consolas', 'monospace'],
        display: ['Space Grotesk', 'Inter', 'system-ui', 'sans-serif'],
      },
      boxShadow: {
        card: '0 1px 3px 0 rgba(0,0,0,0.05), 0 1px 2px -1px rgba(0,0,0,0.04)',
        glow: '0 0 24px -4px rgba(16, 185, 129, 0.45)',
        'glow-lg': '0 0 48px -8px rgba(16, 185, 129, 0.55)',
        'inner-glow': 'inset 0 0 24px -8px rgba(16, 185, 129, 0.25)',
      },
      keyframes: {
        'fade-in': {
          '0%': { opacity: '0', transform: 'translateY(8px)' },
          '100%': { opacity: '1', transform: 'translateY(0)' },
        },
        'fade-in-fast': {
          '0%': { opacity: '0' },
          '100%': { opacity: '1' },
        },
        'slide-in-right': {
          '0%': { opacity: '0', transform: 'translateX(16px)' },
          '100%': { opacity: '1', transform: 'translateX(0)' },
        },
        'glow-pulse': {
          '0%, 100%': { boxShadow: '0 0 12px -2px rgba(16, 185, 129, 0.3)' },
          '50%':      { boxShadow: '0 0 30px -2px rgba(16, 185, 129, 0.7)' },
        },
        'scan': {
          '0%':   { transform: 'translateY(-100%)', opacity: '0' },
          '50%':  { opacity: '0.5' },
          '100%': { transform: 'translateY(100vh)', opacity: '0' },
        },
        'spin-slow': {
          '0%':   { transform: 'rotate(0deg)' },
          '100%': { transform: 'rotate(360deg)' },
        },
        'shake': {
          '0%, 100%': { transform: 'translateX(0)' },
          '20%, 60%': { transform: 'translateX(-6px)' },
          '40%, 80%': { transform: 'translateX(6px)' },
        },
        'pop': {
          '0%':   { transform: 'scale(0.85)', opacity: '0' },
          '60%':  { transform: 'scale(1.04)', opacity: '1' },
          '100%': { transform: 'scale(1)' },
        },
        'cursor-blink': {
          '0%, 49%':   { opacity: '1' },
          '50%, 100%': { opacity: '0' },
        },
        'matrix-fall': {
          '0%':   { transform: 'translateY(-100%)', opacity: '0' },
          '15%':  { opacity: '0.8' },
          '100%': { transform: 'translateY(100vh)', opacity: '0' },
        },
        'shimmer': {
          '0%':   { backgroundPosition: '-1000px 0' },
          '100%': { backgroundPosition: '1000px 0' },
        },
      },
      animation: {
        'fade-in':        'fade-in 0.5s cubic-bezier(0.16, 1, 0.3, 1) both',
        'fade-in-fast':   'fade-in-fast 0.25s ease-out both',
        'slide-in-right': 'slide-in-right 0.4s cubic-bezier(0.16, 1, 0.3, 1) both',
        'glow-pulse':     'glow-pulse 3s ease-in-out infinite',
        'scan':           'scan 8s linear infinite',
        'spin-slow':      'spin-slow 18s linear infinite',
        'shake':          'shake 0.4s cubic-bezier(.36,.07,.19,.97) both',
        'pop':            'pop 0.4s cubic-bezier(0.34, 1.56, 0.64, 1) both',
        'cursor-blink':   'cursor-blink 1s step-end infinite',
        'matrix-fall':    'matrix-fall linear infinite',
        'shimmer':        'shimmer 2s linear infinite',
      },
    },
  },
  plugins: [],
};

export default config;
