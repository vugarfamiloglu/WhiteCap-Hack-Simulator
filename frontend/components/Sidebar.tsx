'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { BookOpen, FlaskConical, LayoutDashboard, Trophy, User } from 'lucide-react';
import clsx from 'clsx';
import Logo from './Logo';

const items = [
  { href: '/dashboard',   label: 'Dashboard',   icon: LayoutDashboard },
  { href: '/labs',        label: 'Labs',        icon: FlaskConical },
  { href: '/theory',      label: 'Theory',      icon: BookOpen },
  { href: '/leaderboard', label: 'Leaderboard', icon: Trophy },
  { href: '/profile',     label: 'Profile',     icon: User },
];

export default function Sidebar() {
  const pathname = usePathname();
  return (
    <aside className="hidden w-64 shrink-0 flex-col border-r border-slate-800 bg-ink-900/80 backdrop-blur-md px-3 py-5 md:flex">
      <Link href="/dashboard" className="mb-8 flex items-center gap-2.5 px-3 font-display text-lg font-bold animate-fade-in-fast">
        <Logo size={28} animated />
        <span className="bg-gradient-to-r from-white to-brand-200 bg-clip-text text-transparent">
          WhiteCap
        </span>
      </Link>

      <nav className="flex-1 space-y-1">
        {items.map((it, i) => {
          const active = pathname === it.href || pathname?.startsWith(it.href + '/');
          const Icon = it.icon;
          return (
            <Link key={it.href} href={it.href}
              className={clsx(
                'group relative flex items-center gap-3 rounded-lg px-3 py-2.5 text-sm font-medium transition-all duration-200 animate-slide-in-right',
                active
                  ? 'bg-gradient-to-r from-brand-500/15 to-transparent text-brand-300 shadow-[inset_2px_0_0_0_#10b981]'
                  : 'text-slate-400 hover:bg-slate-800/50 hover:text-slate-100 hover:translate-x-0.5'
              )}
              style={{ animationDelay: `${i * 60}ms` }}>
              <Icon className={clsx('h-4 w-4 transition-colors',
                active ? 'text-brand-400 drop-shadow-[0_0_6px_rgba(16,185,129,0.7)]' : 'text-slate-500 group-hover:text-slate-300')} />
              <span>{it.label}</span>
              {active && (
                <span className="ml-auto h-1.5 w-1.5 rounded-full bg-brand-400 shadow-glow" />
              )}
            </Link>
          );
        })}
      </nav>

      <div className="rounded-lg border border-slate-800 bg-ink-800/60 p-3 text-xs text-slate-400">
        <div className="mb-1 flex items-center gap-1.5 font-mono text-[10px] uppercase tracking-wider text-brand-400">
          <span className="h-1.5 w-1.5 rounded-full bg-brand-500 animate-pulse" />
          Status: operational
        </div>
        <p className="font-mono text-[11px]">v1.0.0 · MIT</p>
      </div>
    </aside>
  );
}
