'use client';

import Link from 'next/link';
import { useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { ArrowRight, BookOpen, FlaskConical, Lightbulb, ShieldCheck, Target, Trophy } from 'lucide-react';
import Logo from '@/components/Logo';
import MatrixBackground from '@/components/MatrixBackground';
import { getToken } from '@/lib/auth';

export default function Landing() {
  const router = useRouter();
  useEffect(() => { if (getToken()) router.replace('/dashboard'); }, [router]);

  return (
    <main className="relative min-h-screen overflow-hidden">
      <MatrixBackground density={16} intensity={0.18} />

      <header className="relative z-10 container mx-auto flex items-center justify-between px-6 py-6 animate-fade-in-fast">
        <Link href="/" className="flex items-center gap-2 font-display text-xl font-bold">
          <Logo size={32} animated />
          <span>WhiteCap</span>
        </Link>
        <nav className="flex items-center gap-3">
          <Link href="/login" className="btn-ghost">Sign in</Link>
          <Link href="/register" className="btn-primary">
            Get started <ArrowRight className="h-3.5 w-3.5" />
          </Link>
        </nav>
      </header>

      <section className="relative z-10 container mx-auto px-6 pt-16 pb-24 text-center">
        <div className="mx-auto mb-8 inline-flex items-center gap-2 rounded-full border border-brand-500/30 bg-brand-500/10 px-3 py-1 text-xs font-medium text-brand-300 animate-fade-in">
          <span className="relative flex h-2 w-2">
            <span className="absolute inline-flex h-full w-full animate-ping rounded-full bg-brand-400 opacity-75" />
            <span className="relative inline-flex h-2 w-2 rounded-full bg-brand-500" />
          </span>
          25 hands-on labs · self-hosted · MIT
        </div>

        <h1 className="mx-auto max-w-4xl font-display text-5xl font-extrabold leading-tight tracking-tight text-white md:text-7xl animate-fade-in">
          Learn to break things so you can{' '}
          <span className="bg-gradient-to-r from-brand-300 to-emerald-200 bg-clip-text text-transparent glow-text">
            build them properly
          </span>
        </h1>

        <p className="mx-auto mt-6 max-w-2xl text-lg text-slate-300 animate-fade-in" style={{ animationDelay: '120ms' }}>
          WhiteCap is a hands-on ethical-hacking simulator. Drop in real payloads against simulated
          vulnerable scenarios — SQL injection, XSS, IDOR, SSRF, JWT bypasses, XXE, and more — with
          hints when you're stuck and write-ups when you solve.
        </p>

        <div className="mx-auto mt-10 max-w-2xl text-left animate-fade-in" style={{ animationDelay: '240ms' }}>
          <div className="terminal shadow-glow-lg">
            <div className="mb-2 flex items-center gap-1.5 border-b border-slate-800 pb-2">
              <span className="h-2.5 w-2.5 rounded-full bg-red-500/70" />
              <span className="h-2.5 w-2.5 rounded-full bg-amber-500/70" />
              <span className="h-2.5 w-2.5 rounded-full bg-emerald-500/70" />
              <span className="ml-2 font-mono text-xs text-slate-500">~/whitecap/labs/sqli-login-bypass</span>
            </div>
            <p className="terminal-prompt">
              <span className="text-slate-200">submit</span> --payload{' '}
              <span className="text-amber-300">&quot;admin&apos; OR &apos;1&apos;=&apos;1&apos;--&quot;</span>
            </p>
            <p className="mt-1 text-emerald-200">
              ✓ The injected condition is always true and the comment swallows the password check. You&apos;re now &quot;admin&quot;.
            </p>
            <p className="mt-1 text-brand-400">
              +50 points awarded<span className="cursor"></span>
            </p>
          </div>
        </div>

        <div className="mt-10 flex items-center justify-center gap-3 animate-fade-in" style={{ animationDelay: '360ms' }}>
          <Link href="/register" className="btn-primary text-base">
            Start training <ArrowRight className="h-4 w-4" />
          </Link>
          <a href="#how" className="btn-outline text-base">How it works</a>
        </div>

        <p className="mt-6 text-xs text-slate-500 animate-fade-in" style={{ animationDelay: '480ms' }}>
          Self-hosted. No real systems involved. Use what you learn ethically.
        </p>
      </section>

      <section id="how" className="relative z-10 container mx-auto grid gap-6 px-6 pb-24 md:grid-cols-3 stagger-fade">
        <Feature icon={<FlaskConical className="h-6 w-6" />} title="25 hands-on labs"
          desc="OWASP Top 10 plus the classics. Each lab is a scenario, a payload form, and a validator that explains why your input worked." />
        <Feature icon={<Target className="h-6 w-6" />} title="Three difficulty tiers"
          desc="Start with the Open Redirect warm-up. Work up to blind SQLi, SSRF, HTTP smuggling, and DOM XSS via postMessage." />
        <Feature icon={<Lightbulb className="h-6 w-6" />} title="Hints with cost"
          desc="Stuck? Reveal a hint — it costs 25% of the lab's points. You're never blocked, but you're rewarded for trying first." />
        <Feature icon={<BookOpen className="h-6 w-6" />} title="Theory library"
          desc="Plain-English explainers for every vulnerability class. Read before, during, or after the labs." />
        <Feature icon={<Trophy className="h-6 w-6" />} title="Leaderboard & badges"
          desc="Earn achievements (First Blood, OWASP sweep, Hint-free run). Climb the global ranking." />
        <Feature icon={<ShieldCheck className="h-6 w-6" />} title="Pure simulation"
          desc="Validators run in pure Go — no actual exploits, no external network. Perfect for classrooms and CI." />
      </section>

      <footer className="relative z-10 border-t border-slate-800 py-8 text-center text-sm text-slate-500">
        <Logo size={20} className="mx-auto mb-3" />
        WhiteCap · MIT license · Go + Next.js
      </footer>
    </main>
  );
}

function Feature({ icon, title, desc }: { icon: React.ReactNode; title: string; desc: string }) {
  return (
    <div className="card card-hover p-6">
      <div className="mb-3 inline-flex h-12 w-12 items-center justify-center rounded-xl bg-gradient-to-br from-brand-500/20 to-brand-700/10 text-brand-400 ring-1 ring-brand-500/30">
        {icon}
      </div>
      <h3 className="font-display text-lg font-semibold text-white">{title}</h3>
      <p className="mt-2 text-sm text-slate-400">{desc}</p>
    </div>
  );
}
