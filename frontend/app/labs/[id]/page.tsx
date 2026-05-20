'use client';

import { useEffect, useState } from 'react';
import { useParams } from 'next/navigation';
import Link from 'next/link';
import ReactMarkdown from 'react-markdown';
import { BookOpen, CheckCircle2, ChevronLeft, FlaskConical, Lightbulb, Send, Sparkles, Terminal, Trophy, XCircle, Zap } from 'lucide-react';
import clsx from 'clsx';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import { useUser } from '@/lib/user-context';
import type { LabDetail, SubmitResult } from '@/lib/types';
import { difficultyClass, statusClass, statusLabel } from '@/lib/format';

type Tab = 'briefing' | 'lab' | 'hints' | 'writeup';

export default function LabDetailPage() {
  const params = useParams<{ id: string }>();
  const { refresh: refreshUser } = useUser();
  const [lab, setLab] = useState<LabDetail | null>(null);
  const [tab, setTab] = useState<Tab>('briefing');
  const [payload, setPayload] = useState('');
  const [submitting, setSubmitting] = useState(false);
  const [result, setResult] = useState<SubmitResult | null>(null);
  const [shake, setShake] = useState(false);

  async function load() {
    const d = await api.get<LabDetail>(`/api/labs/${params.id}`);
    setLab(d);
    if (d.status === 'solved' && tab === 'briefing') setTab('writeup');
  }

  useEffect(() => { load().catch(() => {}); }, [params.id]);

  async function submit() {
    if (!payload.trim()) return;
    setSubmitting(true);
    setResult(null);
    try {
      const r = await api.post<SubmitResult>(`/api/labs/${params.id}/submit`, { payload });
      setResult(r);
      if (r.success) {
        await load();
        // Refresh the header points pill so the user sees the count climb.
        await refreshUser();
        if (r.first_solve) setTab('writeup');
      } else {
        // Fail feedback — gentle shake.
        setShake(true);
        setTimeout(() => setShake(false), 500);
      }
    } finally {
      setSubmitting(false);
    }
  }

  async function revealHint() {
    const r = await api.post<{ hint: string; hints_used: number; no_more?: boolean }>(`/api/labs/${params.id}/hint`);
    if (r.no_more) return;
    await load();
  }

  if (!lab) {
    return (
      <>
        <Header title="Lab" />
        <main className="flex-1 p-6">
          <div className="card p-8">
            <div className="skeleton h-6 w-1/2" />
            <div className="mt-4 skeleton h-4 w-3/4" />
            <div className="mt-2 skeleton h-4 w-1/2" />
          </div>
        </main>
      </>
    );
  }

  return (
    <>
      <Header title={lab.title}>
        <span className={difficultyClass(lab.difficulty)}>{lab.difficulty}</span>
        <span className={statusClass(lab.status)}>{statusLabel(lab.status)}</span>
        <span className="badge bg-brand-500/15 text-brand-300 ring-1 ring-brand-500/40">
          <Trophy className="mr-1 h-3 w-3" /> {lab.points} pts
        </span>
      </Header>

      <main className="flex-1 space-y-4 p-6 animate-fade-in-fast">
        <Link href="/labs" className="inline-flex items-center gap-1 text-sm text-slate-500 transition-colors hover:text-brand-400">
          <ChevronLeft className="h-4 w-4" /> All labs
        </Link>

        <div className="card overflow-hidden">
          {/* Tab strip */}
          <div className="flex border-b border-slate-800 bg-ink-800/50">
            <TabButton active={tab === 'briefing'} onClick={() => setTab('briefing')}
              icon={<BookOpen className="h-4 w-4" />} label="Briefing" />
            <TabButton active={tab === 'lab'} onClick={() => setTab('lab')}
              icon={<FlaskConical className="h-4 w-4" />} label="Lab" />
            <TabButton active={tab === 'hints'} onClick={() => setTab('hints')}
              icon={<Lightbulb className="h-4 w-4" />}
              label={`Hints${lab.hints_used > 0 ? ` (${lab.hints_used})` : ''}`} />
            <TabButton active={tab === 'writeup'} onClick={() => setTab('writeup')}
              disabled={!lab.writeup_visible}
              icon={<CheckCircle2 className="h-4 w-4" />}
              label={lab.writeup_visible ? 'Write-up' : 'Write-up (locked)'} />
          </div>

          {tab === 'briefing' && (
            <div className="prose prose-invert prose-terminal max-w-none p-6 animate-fade-in">
              <ReactMarkdown>{lab.briefing}</ReactMarkdown>
              <h3 className="!font-display flex items-center gap-2 !text-base !text-brand-300">
                <Terminal className="h-4 w-4" /> Target system
              </h3>
              <ReactMarkdown>{lab.scenario}</ReactMarkdown>
            </div>
          )}

          {tab === 'lab' && (
            <div className="space-y-4 p-6 animate-fade-in">
              <div className={clsx(shake && 'animate-shake')}>
                <label className="label flex items-center gap-2">
                  <Terminal className="h-3 w-3" /> {lab.input_label || 'Your payload'}
                </label>
                <textarea
                  className="input-mono min-h-[140px] resize-y bg-black/60"
                  value={payload}
                  placeholder={lab.input_hint || 'Type your payload here...'}
                  onChange={(e) => setPayload(e.target.value)}
                  onKeyDown={(e) => { if (e.key === 'Enter' && (e.metaKey || e.ctrlKey)) submit(); }}
                  disabled={submitting}
                />
                {lab.input_hint && <p className="mt-1.5 text-xs text-slate-500">{lab.input_hint}</p>}
              </div>
              <div className="flex items-center gap-3">
                <button onClick={submit} disabled={submitting || !payload.trim()} className="btn-primary">
                  <Send className="h-4 w-4" /> {submitting ? 'Validating...' : 'Submit payload'}
                </button>
                <span className="hidden font-mono text-[11px] text-slate-500 md:inline">
                  ⌘/Ctrl + Enter to submit
                </span>
                {lab.status === 'solved' && (
                  <span className="ml-auto text-xs text-emerald-400">
                    ✓ Already solved — extra attempts don&apos;t award more points.
                  </span>
                )}
              </div>

              {result && (
                <div className={clsx(
                  'rounded-lg border p-4 animate-pop',
                  result.success
                    ? 'border-emerald-500/40 bg-emerald-500/10 shadow-glow'
                    : 'border-amber-500/40 bg-amber-500/10'
                )}>
                  <div className="flex items-start gap-3">
                    {result.success
                      ? <CheckCircle2 className="mt-0.5 h-5 w-5 text-emerald-400 drop-shadow-[0_0_6px_rgba(16,185,129,0.7)]" />
                      : <XCircle className="mt-0.5 h-5 w-5 text-amber-400" />}
                    <div className="flex-1 text-sm">
                      <p className={result.success ? 'text-emerald-200' : 'text-amber-200'}>{result.feedback}</p>
                      {result.first_solve && (
                        <p className="mt-2 inline-flex items-center gap-1.5 font-display font-semibold text-emerald-300">
                          <Sparkles className="h-4 w-4 animate-glow-pulse" />
                          First solve! +{result.points_awarded} points awarded.
                        </p>
                      )}
                    </div>
                  </div>
                </div>
              )}
            </div>
          )}

          {tab === 'hints' && (
            <div className="space-y-3 p-6 animate-fade-in">
              <div className="rounded-lg border border-amber-500/30 bg-amber-500/5 p-3 text-sm text-amber-200">
                <p>
                  Revealing a hint costs <strong>25% of the lab&apos;s points</strong> from your potential reward.
                  Used so far: <strong>{lab.hints_used}</strong>.
                </p>
              </div>
              {lab.hints_revealed.length > 0 && (
                <ol className="space-y-2">
                  {lab.hints_revealed.map((h, i) => (
                    <li key={i} className="rounded-lg border border-amber-500/30 bg-amber-500/5 p-3 text-sm animate-fade-in">
                      <span className="mr-2 inline-flex h-5 w-5 items-center justify-center rounded-full bg-amber-500/20 font-mono text-[10px] font-bold text-amber-300">
                        {i + 1}
                      </span>
                      {h}
                    </li>
                  ))}
                </ol>
              )}
              {lab.status !== 'solved' && (
                <button onClick={revealHint} className="btn-outline">
                  <Lightbulb className="h-4 w-4" /> Reveal next hint
                </button>
              )}
            </div>
          )}

          {tab === 'writeup' && (
            <div className="prose prose-invert prose-terminal max-w-none p-6 animate-fade-in">
              {lab.writeup_visible ? (
                <ReactMarkdown>{lab.writeup}</ReactMarkdown>
              ) : (
                <p className="text-sm text-slate-500">
                  The write-up unlocks once you solve the lab. Switch to the <strong>Lab</strong> tab and submit a payload.
                </p>
              )}
            </div>
          )}
        </div>
      </main>
    </>
  );
}

function TabButton({
  active, onClick, icon, label, disabled,
}: {
  active: boolean; onClick: () => void; icon: React.ReactNode; label: string; disabled?: boolean;
}) {
  return (
    <button onClick={onClick} disabled={disabled}
      className={clsx(
        'tab-underline flex flex-1 items-center justify-center gap-2 px-4 py-3.5 text-sm font-medium transition-all',
        active
          ? 'active text-brand-300 bg-brand-500/5'
          : 'text-slate-500 hover:bg-slate-800/40 hover:text-slate-200',
        disabled && 'cursor-not-allowed opacity-40 hover:bg-transparent hover:text-slate-500'
      )}>
      {icon} {label}
    </button>
  );
}
