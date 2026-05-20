import type { Metadata } from 'next';
import { UserProvider } from '@/lib/user-context';
import './globals.css';

export const metadata: Metadata = {
  title: 'WhiteCap — Ethical Hacking Simulator',
  description: 'Hands-on labs for OWASP Top 10 vulnerabilities. Self-hosted, no real attacks.',
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en" className="dark">
      <body>
        <UserProvider>{children}</UserProvider>
      </body>
    </html>
  );
}
