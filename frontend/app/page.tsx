"use client";

import { useEffect, useState } from "react";
import { FileText, Briefcase, Send, BarChart3 } from "lucide-react";

type Health = { status: string; service: string; version: string };

export default function Home() {
  const [health, setHealth] = useState<Health | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetch("/api/v1/ping")
      .then((r) => r.json())
      .then(() => fetch("/health"))
      .then((r) => r.json())
      .then(setHealth)
      .catch((e) => setError(String(e)));
  }, []);

  return (
    <main className="min-h-screen p-8">
      <header className="max-w-5xl mx-auto mb-12">
        <h1 className="text-4xl font-bold tracking-tight">
          applybot <span className="text-accent-400">⚡</span>
        </h1>
        <p className="mt-2 text-ink-100/60">
          CV → rol seç → dünya çapında ilan topla → AI ile özel cover letter → onayla → gönder.
        </p>

        <div className="mt-4 text-xs">
          {health && (
            <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-green-500/10 text-green-400 border border-green-500/30">
              ● API {health.service} v{health.version}
            </span>
          )}
          {error && (
            <span className="inline-flex items-center gap-2 px-3 py-1 rounded-full bg-red-500/10 text-red-400 border border-red-500/30">
              ● API bağlantı yok
            </span>
          )}
          {!health && !error && (
            <span className="text-ink-100/40">API'ye bağlanılıyor…</span>
          )}
        </div>
      </header>

      <section className="max-w-5xl mx-auto grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <Card icon={<FileText size={20} />} title="CV + Profil" subtitle="Yükle, rol ve tercihleri seç" status="B2" />
        <Card icon={<Briefcase size={20} />} title="Run" subtitle="İlan topla + Claude eşleştir" status="B3-B4" />
        <Card icon={<Send size={20} />} title="Liste + Preview" subtitle="Cover letter görüntüle, gönder" status="B5-B6" />
        <Card icon={<BarChart3 size={20} />} title="Rapor" subtitle="Geçmiş + CSV export" status="B7" />
      </section>

      <footer className="max-w-5xl mx-auto mt-16 text-xs text-ink-100/40">
        Faz B-B1 iskeleti. Sıradaki adımlar yukarıdaki kartlarda işaretli.
      </footer>
    </main>
  );
}

function Card({
  icon,
  title,
  subtitle,
  status,
}: {
  icon: React.ReactNode;
  title: string;
  subtitle: string;
  status: string;
}) {
  return (
    <div className="p-5 rounded-xl border border-ink-800 bg-ink-900/60 hover:bg-ink-900 transition">
      <div className="flex items-center justify-between">
        <div className="p-2 rounded-lg bg-accent-500/10 text-accent-400">{icon}</div>
        <span className="text-[10px] font-medium uppercase tracking-wider text-ink-100/40">{status}</span>
      </div>
      <h3 className="mt-4 font-semibold">{title}</h3>
      <p className="text-sm text-ink-100/50">{subtitle}</p>
    </div>
  );
}
