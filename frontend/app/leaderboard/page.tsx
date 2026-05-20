'use client';

import { useEffect, useState } from 'react';
import { Crown, Medal, Trophy } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { LeaderboardRow } from '@/lib/types';
import { useUser } from '@/lib/user-context';
import clsx from 'clsx';

export default function LeaderboardPage() {
  const [rows, setRows] = useState<LeaderboardRow[]>([]);
  const [loading, setLoading] = useState(true);
  const { user } = useUser();
  const me = user?.username ?? '';

  useEffect(() => {
    api.get<LeaderboardRow[]>('/api/leaderboard', { auth: false })
      .then((d) => setRows(d || []))
      .finally(() => setLoading(false));
  }, []);

  const top3 = rows.slice(0, 3);
  const rest = rows.slice(3);

  return (
    <>
      <Header title="Leaderboard">
        <span className="badge bg-slate-800 text-slate-300 ring-1 ring-slate-700 font-mono">
          top {rows.length}
        </span>
      </Header>
      <main className="flex-1 space-y-6 p-6">
        {/* Podium for top 3 */}
        {top3.length > 0 && (
          <section className="grid gap-4 md:grid-cols-3 stagger-fade">
            {top3.map((r) => <PodiumCard key={r.username} row={r} highlight={r.username === me} />)}
          </section>
        )}

        {/* Full table */}
        <section className="card overflow-hidden animate-fade-in">
          <table className="w-full text-sm">
            <thead className="bg-ink-800/50 text-left text-[11px] uppercase tracking-wider text-slate-500">
              <tr>
                <th className="px-6 py-3">Rank</th>
                <th className="px-4 py-3">Player</th>
                <th className="px-4 py-3 text-right">Labs solved</th>
                <th className="px-6 py-3 text-right">Points</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-800">
              {loading ? (
                <tr><td colSpan={4} className="px-6 py-10 text-center text-slate-500">Loading...</td></tr>
              ) : rows.length === 0 ? (
                <tr><td colSpan={4} className="px-6 py-10 text-center text-slate-500">
                  Nobody on the board yet. Be the first.
                </td></tr>
              ) : (
                (rest.length > 0 ? rest : rows).map((r) => (
                  <tr key={r.username} className={clsx(
                    'transition-colors hover:bg-slate-800/40',
                    r.username === me && 'bg-brand-500/10 ring-1 ring-inset ring-brand-500/30',
                  )}>
                    <td className="px-6 py-3 font-mono text-slate-500">#{r.rank}</td>
                    <td className="px-4 py-3 font-medium">
                      {r.username}
                      {r.username === me && (
                        <span className="ml-2 rounded-full bg-brand-500/20 px-1.5 py-0.5 text-[10px] font-semibold uppercase text-brand-300">
                          you
                        </span>
                      )}
                    </td>
                    <td className="px-4 py-3 text-right text-slate-400">{r.solved_count}</td>
                    <td className="px-6 py-3 text-right font-mono font-bold text-brand-400">{r.points}</td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </section>
      </main>
    </>
  );
}

function PodiumCard({ row, highlight }: { row: LeaderboardRow; highlight: boolean }) {
  const styles = {
    1: { ring: 'ring-amber-400/60', bg: 'from-amber-500/15', icon: <Crown className="h-5 w-5" />, accent: 'text-amber-300', size: 'md:mt-0' },
    2: { ring: 'ring-slate-400/60', bg: 'from-slate-400/15', icon: <Medal className="h-5 w-5" />, accent: 'text-slate-200', size: 'md:mt-6' },
    3: { ring: 'ring-orange-400/60', bg: 'from-orange-500/15', icon: <Trophy className="h-5 w-5" />, accent: 'text-orange-300', size: 'md:mt-10' },
  }[row.rank as 1 | 2 | 3] ?? { ring: 'ring-slate-700', bg: 'from-slate-700/15', icon: <Trophy className="h-5 w-5" />, accent: 'text-slate-400', size: '' };

  return (
    <div className={clsx(
      'card card-elevated relative overflow-hidden p-5 ring-1 transition-all',
      styles.ring,
      styles.size,
      highlight && 'shadow-glow',
    )}>
      <div className={`pointer-events-none absolute inset-x-0 top-0 h-32 bg-gradient-to-b ${styles.bg} to-transparent`} />
      <div className="relative flex items-center justify-between">
        <span className={clsx('inline-flex h-10 w-10 items-center justify-center rounded-full bg-ink-800 ring-1', styles.ring, styles.accent)}>
          {styles.icon}
        </span>
        <span className="font-mono text-2xl font-bold text-slate-300">#{row.rank}</span>
      </div>
      <h3 className="relative mt-4 font-display text-lg font-semibold text-white">
        {row.username}
        {highlight && (
          <span className="ml-2 rounded-full bg-brand-500/20 px-1.5 py-0.5 text-[10px] font-semibold uppercase text-brand-300">
            you
          </span>
        )}
      </h3>
      <div className="relative mt-1 flex items-center justify-between text-xs">
        <span className="text-slate-400">{row.solved_count} labs solved</span>
        <span className={`font-mono text-2xl font-bold ${styles.accent}`}>{row.points}</span>
      </div>
    </div>
  );
}
