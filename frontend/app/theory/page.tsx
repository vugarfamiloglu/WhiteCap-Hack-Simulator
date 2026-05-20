'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { ArrowRight, BookOpen } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { TheoryItem } from '@/lib/types';

export default function TheoryListPage() {
  const [items, setItems] = useState<TheoryItem[]>([]);
  useEffect(() => {
    api.get<TheoryItem[]>('/api/theory', { auth: false }).then((d) => setItems(d || []));
  }, []);

  return (
    <>
      <Header title="Theory library" />
      <main className="flex-1 space-y-4 p-6">
        <p className="max-w-2xl text-sm text-slate-400 animate-fade-in-fast">
          Standalone explainers for each vulnerability class. Read these whenever — they&apos;re not gated on solving labs.
        </p>
        <div className="grid gap-3 md:grid-cols-2 stagger-fade">
          {items.map((a) => (
            <Link key={a.slug} href={`/theory/${a.slug}`}
              className="card card-hover group relative overflow-hidden p-5">
              <div className="flex items-start gap-3">
                <div className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-brand-500/15 text-brand-400 ring-1 ring-brand-500/30 transition-transform group-hover:scale-110">
                  <BookOpen className="h-5 w-5" />
                </div>
                <div className="min-w-0 flex-1">
                  <h3 className="font-display font-semibold text-white transition-colors group-hover:text-brand-300">
                    {a.title}
                  </h3>
                  <p className="mt-1 text-sm text-slate-400">{a.summary}</p>
                  <div className="mt-3 flex flex-wrap items-center justify-between gap-2">
                    <div className="flex flex-wrap gap-1">
                      {a.tags.map((t) => (
                        <span key={t} className="rounded bg-ink-800 px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider text-slate-400 ring-1 ring-slate-700">
                          {t}
                        </span>
                      ))}
                    </div>
                    <ArrowRight className="h-4 w-4 text-slate-500 transition-all group-hover:translate-x-0.5 group-hover:text-brand-400" />
                  </div>
                </div>
              </div>
            </Link>
          ))}
        </div>
      </main>
    </>
  );
}
