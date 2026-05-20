'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { ArrowRight, CheckCircle2, FlaskConical, Sparkles, Target, Trophy, XCircle } from 'lucide-react';
import Header from '@/components/Header';
import CountUp from '@/components/CountUp';
import { api } from '@/lib/api';
import type { Dashboard } from '@/lib/types';
import { difficultyClass, timeAgo } from '@/lib/format';

export default function DashboardPage() {
  const [data, setData] = useState<Dashboard | null>(null);

  useEffect(() => {
    api.get<Dashboard>('/api/dashboard').then(setData).catch(() => {});
  }, []);

  if (!data) {
    return (
      <>
        <Header title="Dashboard" />
        <main className="flex-1 space-y-4 p-6">
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
            {[0, 1, 2, 3].map((i) => (
              <div key={i} className="card p-5">
                <div className="skeleton h-4 w-24" />
                <div className="mt-3 skeleton h-8 w-16" />
              </div>
            ))}
          </div>
        </main>
      </>
    );
  }

  const recent = data.recent ?? [];
  const nextLabs = data.next_labs ?? [];

  return (
    <>
      <Header title="Operator dashboard" />
      <main className="flex-1 space-y-6 p-6">
        <section className="grid gap-4 md:grid-cols-2 lg:grid-cols-4 stagger-fade">
          <Stat icon={<Trophy className="h-5 w-5" />} label="Points"
            value={<CountUp value={data.stats.points} />}
            sub={`rank #${data.stats.rank} of ${data.stats.total_users}`}
            accent="brand" />
          <Stat icon={<CheckCircle2 className="h-5 w-5" />} label="Solved"
            value={<><CountUp value={data.stats.solved_count} /> / {data.stats.total_labs}</>}
            sub={`${data.stats.percent_solved}% of catalogue`}
            accent="emerald" />
          <Stat icon={<FlaskConical className="h-5 w-5" />} label="In progress"
            value={<CountUp value={data.stats.in_progress_count} />}
            sub="labs started but not solved"
            accent="blue" />
          <Stat icon={<Target className="h-5 w-5" />} label="Attempts"
            value={<CountUp value={data.stats.attempts_total} />}
            sub="payloads submitted"
            accent="amber" />
        </section>

        <section className="grid gap-4 lg:grid-cols-3 stagger-fade">
          <div className="card card-elevated p-5 lg:col-span-2">
            <div className="mb-4 flex items-center justify-between">
              <h2 className="flex items-center gap-2 font-display text-base font-semibold">
                <Sparkles className="h-4 w-4 text-brand-400" />
                Recent attempts
              </h2>
              <Link href="/labs" className="text-xs text-brand-400 hover:text-brand-300">All labs →</Link>
            </div>

            {recent.length === 0 ? (
              <div className="rounded-lg border border-dashed border-slate-800 p-8 text-center text-sm text-slate-500">
                Nothing yet. <Link href="/labs" className="text-brand-400 hover:underline">Pick a lab</Link> and try a payload.
              </div>
            ) : (
              <ul className="divide-y divide-slate-800 text-sm">
                {recent.map((r, i) => (
                  <li key={i}>
                    <Link href={`/labs/${r.lab_id}`}
                      className="-mx-2 flex items-center justify-between rounded-md py-3 px-2 transition-colors hover:bg-slate-800/40">
                      <div className="flex items-center gap-3">
                        {r.success
                          ? <CheckCircle2 className="h-4 w-4 text-emerald-400 drop-shadow-[0_0_4px_rgba(16,185,129,0.6)]" />
                          : <XCircle className="h-4 w-4 text-red-400" />}
                        <span className="font-medium">{r.lab_title}</span>
                      </div>
                      <span className="font-mono text-xs text-slate-500">{timeAgo(r.when)}</span>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </div>

          <div className="card card-elevated p-5">
            <h2 className="mb-4 flex items-center gap-2 font-display text-base font-semibold">
              <ArrowRight className="h-4 w-4 text-brand-400" />
              Suggested next
            </h2>
            {nextLabs.length === 0 ? (
              <div className="rounded-lg border border-dashed border-slate-800 p-8 text-center text-sm text-slate-500">
                You&apos;ve solved them all! 🎉
              </div>
            ) : (
              <ul className="space-y-2">
                {nextLabs.map((l) => (
                  <li key={l.id}>
                    <Link href={`/labs/${l.id}`}
                      className="block rounded-lg border border-slate-800 p-3 transition-all hover:border-brand-500/50 hover:bg-slate-800/40 hover:translate-x-0.5">
                      <div className="flex items-center justify-between gap-2">
                        <span className="text-sm font-medium">{l.title}</span>
                        <span className={difficultyClass(l.difficulty)}>{l.difficulty}</span>
                      </div>
                      <div className="mt-1 flex items-center justify-between text-xs text-slate-500">
                        <span>{l.category}</span>
                        <span className="font-mono text-brand-400">{l.points} pts</span>
                      </div>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </div>
        </section>
      </main>
    </>
  );
}

function Stat({
  icon, label, value, sub, accent,
}: {
  icon: React.ReactNode;
  label: string;
  value: React.ReactNode;
  sub?: string;
  accent: 'brand' | 'emerald' | 'blue' | 'amber';
}) {
  const accentGrad = {
    brand:   'from-brand-500/10',
    emerald: 'from-emerald-500/10',
    blue:    'from-blue-500/10',
    amber:   'from-amber-500/10',
  }[accent];
  const accentRing = {
    brand:   'ring-brand-500/30 text-brand-400',
    emerald: 'ring-emerald-500/30 text-emerald-400',
    blue:    'ring-blue-500/30 text-blue-400',
    amber:   'ring-amber-500/30 text-amber-400',
  }[accent];

  return (
    <div className="card relative overflow-hidden p-5 transition-all duration-300 hover:border-brand-500/30 hover:shadow-glow">
      <div className={`pointer-events-none absolute inset-x-0 top-0 h-32 bg-gradient-to-b ${accentGrad} to-transparent`} />
      <div className="relative flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-slate-400">
        <span className={`inline-flex h-8 w-8 items-center justify-center rounded-lg bg-ink-800 ring-1 ${accentRing}`}>
          {icon}
        </span>
        {label}
      </div>
      <div className="relative mt-3 font-display text-3xl font-bold tabular-nums text-white">{value}</div>
      {sub && <div className="relative mt-1 text-xs text-slate-500">{sub}</div>}
    </div>
  );
}
