'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { LogOut, Trophy } from 'lucide-react';
import CountUp from './CountUp';
import LogoutModal from './LogoutModal';
import { clearAuth } from '@/lib/auth';
import { useUser } from '@/lib/user-context';

export default function Header({ title, children }: { title: string; children?: React.ReactNode }) {
  const router = useRouter();
  const { user } = useUser();
  const [logoutOpen, setLogoutOpen] = useState(false);

  function doLogout() {
    setLogoutOpen(false);
    clearAuth();
    router.replace('/login');
  }

  return (
    <>
      <header className="flex items-center justify-between border-b border-slate-800 bg-ink-900/80 backdrop-blur-md px-6 py-4 animate-fade-in-fast">
        <div className="flex items-center gap-3">
          <h1 className="font-display text-xl font-semibold">{title}</h1>
          {children}
        </div>
        <div className="flex items-center gap-3">
          {user && (
            <>
              {/* Animated points pill — updates live via UserContext.refresh() */}
              <div className="hidden items-center gap-2 rounded-full border border-brand-500/30 bg-brand-500/10 px-3 py-1.5 shadow-glow md:flex">
                <Trophy className="h-4 w-4 text-brand-400" />
                <span className="font-mono font-bold text-brand-300">
                  <CountUp value={user.points} />
                </span>
                <span className="text-xs text-slate-400">pts</span>
              </div>
              <div className="text-right text-sm">
                <div className="font-medium">{user.username}</div>
                <div className="text-xs text-slate-500">{user.email}</div>
              </div>
            </>
          )}
          <button
            onClick={() => setLogoutOpen(true)}
            className="btn-secondary"
            title="Sign out"
            aria-label="Sign out"
          >
            <LogOut className="h-4 w-4" />
          </button>
        </div>
      </header>

      <LogoutModal
        open={logoutOpen}
        onCancel={() => setLogoutOpen(false)}
        onConfirm={doLogout}
      />
    </>
  );
}
