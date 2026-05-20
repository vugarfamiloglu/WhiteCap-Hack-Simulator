'use client';

import { useEffect, useState } from 'react';
import { Award, Crown, Drumstick, Ghost, GraduationCap, Hammer, Sparkles, Syringe, Trophy, User } from 'lucide-react';
import Header from '@/components/Header';
import CountUp from '@/components/CountUp';
import { api } from '@/lib/api';
import type { Achievement, User as UserType } from '@/lib/types';
import { useUser } from '@/lib/user-context';
import { timeAgo } from '@/lib/format';

const ICONS: Record<string, React.ComponentType<{ className?: string }>> = {
  drop: Drumstick,
  graduation: GraduationCap,
  hammer: Hammer,
  crown: Crown,
  brain: Sparkles,
  syringe: Syringe,
  ghost: Ghost,
  trophy: Trophy,
};

export default function ProfilePage() {
  const { user } = useUser();
  const [achievements, setAchievements] = useState<Achievement[]>([]);
  useEffect(() => {
    api.get<Achievement[]>('/api/achievements').then(setAchievements).catch(() => {});
  }, []);

  return (
    <>
      <Header title="Profile" />
      <main className="flex-1 space-y-6 p-6">
        {/* Identity card */}
        <section className="card card-elevated relative overflow-hidden p-7 animate-fade-in">
          <div className="pointer-events-none absolute inset-x-0 top-0 h-40 bg-gradient-to-b from-brand-500/15 to-transparent" />
          <div className="relative flex items-start gap-5">
            <div className="flex h-20 w-20 items-center justify-center rounded-full bg-gradient-to-br from-brand-500 to-emerald-700 text-3xl font-display font-bold text-white shadow-glow-lg ring-2 ring-brand-500/40">
              {(user?.username ?? '?').slice(0, 1).toUpperCase()}
            </div>
            <div className="flex-1">
              <h2 className="font-display text-2xl font-bold">{user?.username ?? '—'}</h2>
              <p className="mt-0.5 text-sm text-slate-400">{user?.email}</p>
              <p className="mt-1 text-xs text-slate-500">
                Joined {user ? new Date(user.created_at).toLocaleDateString() : '—'}
              </p>
            </div>
            <div className="text-right">
              <div className="font-mono text-3xl font-bold text-brand-400">
                <CountUp value={user?.points ?? 0} />
              </div>
              <div className="text-xs uppercase tracking-wider text-slate-500">points</div>
            </div>
          </div>
        </section>

        {/* Achievements */}
        <section>
          <h2 className="mb-3 flex items-center gap-2 font-display text-base font-semibold">
            <Award className="h-4 w-4 text-brand-400" />
            Achievements
            <span className="text-xs font-normal text-slate-500">({achievements.length} unlocked)</span>
          </h2>

          {achievements.length === 0 ? (
            <div className="card p-8 text-center text-sm text-slate-500">
              Nothing unlocked yet. Solve your first lab to earn{' '}
              <span className="font-semibold text-brand-300">First Blood</span>.
            </div>
          ) : (
            <ul className="grid gap-3 md:grid-cols-2 lg:grid-cols-3 stagger-fade">
              {achievements.map((a) => {
                const Icon = ICONS[a.icon] ?? Award;
                return (
                  <li key={a.id} className="card card-hover relative overflow-hidden p-4">
                    <div className="pointer-events-none absolute -right-4 -top-4 h-24 w-24 rounded-full bg-brand-500/10 blur-2xl" />
                    <div className="relative flex items-start gap-3">
                      <div className="inline-flex h-12 w-12 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br from-brand-500/30 to-brand-700/10 text-brand-300 ring-1 ring-brand-500/40 shadow-glow">
                        <Icon className="h-6 w-6" />
                      </div>
                      <div className="min-w-0 flex-1">
                        <div className="font-display font-semibold text-white">{a.title}</div>
                        <p className="mt-0.5 text-xs text-slate-400">{a.description}</p>
                        <p className="mt-1.5 font-mono text-[10px] uppercase text-brand-400">
                          Unlocked {timeAgo(a.unlocked_at)}
                        </p>
                      </div>
                    </div>
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      </main>
    </>
  );
}
