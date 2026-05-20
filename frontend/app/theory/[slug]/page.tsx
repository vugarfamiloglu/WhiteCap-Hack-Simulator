'use client';

import { useEffect, useState } from 'react';
import { useParams } from 'next/navigation';
import Link from 'next/link';
import ReactMarkdown from 'react-markdown';
import { ChevronLeft } from 'lucide-react';
import Header from '@/components/Header';
import { api } from '@/lib/api';
import type { TheoryArticle } from '@/lib/types';

export default function TheoryArticlePage() {
  const params = useParams<{ slug: string }>();
  const [article, setArticle] = useState<TheoryArticle | null>(null);
  useEffect(() => {
    api.get<TheoryArticle>(`/api/theory/${params.slug}`, { auth: false }).then(setArticle);
  }, [params.slug]);

  if (!article) {
    return (
      <>
        <Header title="Theory" />
        <main className="p-6 text-sm text-slate-500">Loading...</main>
      </>
    );
  }

  return (
    <>
      <Header title={article.title} />
      <main className="flex-1 space-y-4 p-6">
        <Link href="/theory" className="inline-flex items-center gap-1 text-sm text-slate-500 hover:text-slate-300">
          <ChevronLeft className="h-4 w-4" /> All articles
        </Link>
        <article className="card prose prose-slate max-w-none p-8 dark:prose-invert">
          <ReactMarkdown>{article.content}</ReactMarkdown>
        </article>
      </main>
    </>
  );
}
