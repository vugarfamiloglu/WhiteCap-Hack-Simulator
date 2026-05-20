'use client';

import { useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { ArrowRight, Mail, KeyRound } from 'lucide-react';
import Logo from '@/components/Logo';
import MatrixBackground from '@/components/MatrixBackground';
import { api } from '@/lib/api';
import { setStoredUser, setToken } from '@/lib/auth';
import { useUser } from '@/lib/user-context';

export default function LoginPage() {
  const router = useRouter();
  const { refresh } = useUser();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  async function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null); setLoading(true);
    try {
      const res = await api.post('/api/auth/login', { email, password }, { auth: false });
      setToken(res.token);
      setStoredUser(res.user);
      await refresh();
      router.replace('/dashboard');
    } catch (err: any) { setError(err.message); }
    finally { setLoading(false); }
  }

  return (
    <main className="relative flex min-h-screen items-center justify-center overflow-hidden px-4">
      <MatrixBackground density={14} intensity={0.15} />

      <div className="relative z-10 w-full max-w-md animate-fade-in">
        <Link href="/" className="mb-6 flex items-center justify-center gap-2 font-display text-2xl font-bold text-white">
          <Logo size={36} animated />
          <span>WhiteCap</span>
        </Link>

        <form onSubmit={onSubmit} className="card-elevated card space-y-4 p-7 shadow-glow-lg">
          <div className="text-center">
            <h1 className="font-display text-2xl font-semibold">Sign in</h1>
            <p className="mt-1 text-sm text-slate-400">Welcome back, hacker.</p>
          </div>

          {error && (
            <div className="rounded-lg border border-red-500/40 bg-red-500/10 px-3 py-2 text-sm text-red-300 animate-shake">
              {error}
            </div>
          )}

          <div>
            <label className="label">Email</label>
            <div className="relative">
              <Mail className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-500" />
              <input type="email" required className="input pl-9" value={email}
                onChange={(e) => setEmail(e.target.value)} placeholder="you@example.com" />
            </div>
          </div>

          <div>
            <label className="label">Password</label>
            <div className="relative">
              <KeyRound className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-slate-500" />
              <input type="password" required className="input pl-9" value={password}
                onChange={(e) => setPassword(e.target.value)} placeholder="••••••" />
            </div>
          </div>

          <button disabled={loading} className="btn-primary w-full text-base">
            {loading ? 'Signing in...' : (<>Sign in <ArrowRight className="h-4 w-4" /></>)}
          </button>

          <p className="text-center text-sm text-slate-500">
            New here? <Link href="/register" className="text-brand-400 hover:text-brand-300 hover:underline">Create account</Link>
          </p>
        </form>
      </div>
    </main>
  );
}
