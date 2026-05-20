'use client';

import { useEffect, useMemo, useState } from 'react';
import Link from 'next/link';
import { CheckCircle2, Filter, FlaskConical, Search, Trophy, Zap } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { Difficulty, LabListItem, LabStatus } from '@/lib/types';
import { difficultyClass, statusClass, statusLabel } from '@/lib/format';
import clsx from 'clsx';

export default function LabsPage() {
  const [labs, setLabs] = useState<LabListItem[]>([]);
  const [loading, setLoading] = useState(true);
  const [q, setQ] = useState('');
  const [difficulty, setDifficulty] = useState<'all' | Difficulty>('all');
  const [status, setStatus] = useState<'all' | LabStatus>('all');
  const [category, setCategory] = useState('all');

  useEffect(() => {
    api.get<LabListItem[]>('/api/labs')
      .then((d) => setLabs(d || []))
      .finally(() => setLoading(false));
  }, []);

  const categories = useMemo(() => {
    const set = new Set<string>();
    for (const l of labs) set.add(l.category);
    return ['all', ...Array.from(set).sort()];
  }, [labs]);

  const filtered = labs.filter((l) => {
    if (q && !l.title.toLowerCase().includes(q.toLowerCase()) &&
            !l.category.toLowerCase().includes(q.toLowerCase())) return false;
    if (difficulty !== 'all' && l.difficulty !== difficulty) return false;
    if (status !== 'all' && l.status !== status) return false;
    if (category !== 'all' && l.category !== category) return false;
    return true;
  });

  const totals = useMemo(() => ({
    total: labs.length,
    solved: labs.filter(l => l.status === 'solved').length,
    inProgress: labs.filter(l => l.status === 'in_progress').length,
  }), [labs]);

  return (
    <>
      <Header title="Lab catalogue">
        <span className="badge bg-slate-800 text-slate-300 ring-1 ring-slate-700 font-mono">
          {totals.solved}/{totals.total} solved
        </span>
      </Header>
      <main className="flex-1 space-y-4 p-6">
        <div className="card flex flex-wrap items-center gap-2 p-3 animate-fade-in-fast">
          <Filter className="ml-1 h-4 w-4 text-slate-500" />
          <div className="relative max-w-xs flex-1">
            <Search className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-500" />
            <input className="input pl-9" placeholder="Search labs..." value={q} onChange={(e) => setQ(e.target.value)} />
          </div>
          <select className="input w-auto" value={difficulty} onChange={(e) => setDifficulty(e.target.value as any)}>
            <option value="all">All difficulties</option>
            <option value="beginner">Beginner</option>
            <option value="intermediate">Intermediate</option>
            <option value="advanced">Advanced</option>
          </select>
          <select className="input w-auto" value={status} onChange={(e) => setStatus(e.target.value as any)}>
            <option value="all">All status</option>
            <option value="not_started">Not started</option>
            <option value="in_progress">In progress</option>
            <option value="solved">Solved</option>
          </select>
          <select className="input w-auto" value={category} onChange={(e) => setCategory(e.target.value)}>
            {categories.map((c) => <option key={c} value={c}>{c === 'all' ? 'All categories' : c}</option>)}
          </select>
        </div>

        {loading ? (
          <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3">
            {Array.from({ length: 6 }).map((_, i) => (
              <div key={i} className="card p-5">
                <div className="skeleton h-5 w-3/4" />
                <div className="mt-3 skeleton h-3 w-1/2" />
              </div>
            ))}
          </div>
        ) : filtered.length === 0 ? (
          <div className="card p-10 text-center text-sm text-slate-500">No labs match these filters.</div>
        ) : (
          <div className="grid gap-3 md:grid-cols-2 lg:grid-cols-3 stagger-fade">
            {filtered.map((l) => <LabCard key={l.id} lab={l} />)}
          </div>
        )}
      </main>
    </>
  );
}

function LabCard({ lab }: { lab: LabListItem }) {
  const solved = lab.status === 'solved';
  const inProgress = lab.status === 'in_progress';
  return (
    <Link href={`/labs/${lab.id}`}
      className={clsx(
        'card group relative overflow-hidden p-5 transition-all duration-300 hover:border-brand-500/50 hover:shadow-glow hover:-translate-y-0.5',
        solved && 'border-brand-500/30',
      )}>
      {/* Status accent line — top edge */}
      {solved && <div className="pointer-events-none absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-brand-400 to-transparent" />}

      <div className="flex items-start justify-between gap-2">
        <div className={clsx(
          'inline-flex h-10 w-10 items-center justify-center rounded-lg ring-1 transition-all',
          solved      ? 'bg-brand-500/15 text-brand-400 ring-brand-500/40 shadow-glow' :
          inProgress  ? 'bg-blue-500/15 text-blue-400 ring-blue-500/40' :
                        'bg-slate-800 text-slate-500 ring-slate-700 group-hover:bg-slate-700/60'
        )}>
          {solved      ? <CheckCircle2 className="h-5 w-5" /> :
           inProgress  ? <Zap className="h-5 w-5" /> :
                         <FlaskConical className="h-5 w-5" />}
        </div>
        <span className={difficultyClass(lab.difficulty)}>{lab.difficulty}</span>
      </div>

      <h3 className="mt-3 font-display text-base font-semibold text-white transition-colors group-hover:text-brand-300">
        {lab.title}
      </h3>
      <p className="mt-1 font-mono text-[11px] uppercase tracking-wider text-slate-500">{lab.category}</p>

      <div className="mt-4 flex items-center justify-between text-xs">
        <span className={statusClass(lab.status)}>{statusLabel(lab.status)}</span>
        <span className="inline-flex items-center gap-1 font-mono font-semibold text-brand-400">
          <Trophy className="h-3 w-3" />
          {solved && lab.points_awarded > 0
            ? `${lab.points_awarded}/${lab.points}`
            : `${lab.points}`}
          <span className="text-slate-500">pts</span>
        </span>
      </div>
    </Link>
  );
}
