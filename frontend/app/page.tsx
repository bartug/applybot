"use client";

import { useEffect, useState } from "react";
import Link from "next/link";
import { BarChart3, Briefcase, Building2, FileText, Send } from "lucide-react";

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

      <section className="max-w-6xl mx-auto grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-4">
        <CardLink
          href="/profile"
          icon={<FileText size={20} />}
          title="CV + Profil"
          subtitle="Yükle, rol ve tercihleri seç"
          status="B2"
          ready
        />
        <CardLink
          href="/runs"
          icon={<Briefcase size={20} />}
          title="İlan Arama"
          subtitle="Job source'larından topla"
          status="B3"
          ready
        />
        <CardLink
          href="/companies"
          icon={<Building2 size={20} />}
          title="Şirket Outreach"
          subtitle="Ülke/sektör seç → Claude şirketleri çıkarsın"
          status="B4"
          ready
        />
        <Card
          icon={<Send size={20} />}
          title="Liste + Send All"
          subtitle="Cover letter + toplu gönder"
          status="B5-B6"
        />
        <Card
          icon={<BarChart3 size={20} />}
          title="Rapor"
          subtitle="Geçmiş + CSV export"
          status="B7"
        />
      </section>

      <footer className="max-w-6xl mx-auto mt-16 text-xs text-ink-100/40 space-y-1">
        <p>
          <strong>B2:</strong>{" "}
          <Link href="/profile" className="underline text-accent-400">/profile</Link> —
          CV + profil formu
        </p>
        <p>
          <strong>B3:</strong>{" "}
          <Link href="/runs" className="underline text-accent-400">/runs</Link> —
          Public job source'ları (Remotive, WWR, TheMuse, Adzuna)
        </p>
        <p>
          <strong>B4:</strong>{" "}
          <Link href="/companies" className="underline text-accent-400">/companies</Link> —
          Şirket discovery + cold outreach (Claude'la)
        </p>
        <p>B5-B7 sıradaki: Job match'lerine cover letter + toplu gönder + rapor</p>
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
    <div className="p-5 rounded-xl border border-ink-800 bg-ink-900/40">
      <div className="flex items-center justify-between">
        <div className="p-2 rounded-lg bg-ink-800/60 text-ink-100/40">{icon}</div>
        <span className="text-[10px] font-medium uppercase tracking-wider text-ink-100/40">
          {status}
        </span>
      </div>
      <h3 className="mt-4 font-semibold text-ink-100/60">{title}</h3>
      <p className="text-sm text-ink-100/40">{subtitle}</p>
    </div>
  );
}

function CardLink(props: Parameters<typeof Card>[0] & { href: string; ready?: boolean }) {
  const { href, ready, icon, title, subtitle, status } = props;
  return (
    <Link
      href={href}
      className={`p-5 rounded-xl border transition block ${
        ready
          ? "border-accent-500/40 bg-accent-500/5 hover:bg-accent-500/10"
          : "border-ink-800 bg-ink-900/60 hover:bg-ink-900"
      }`}
    >
      <div className="flex items-center justify-between">
        <div
          className={`p-2 rounded-lg ${
            ready ? "bg-accent-500/15 text-accent-400" : "bg-ink-800/60 text-ink-100/40"
          }`}
        >
          {icon}
        </div>
        <span
          className={`text-[10px] font-medium uppercase tracking-wider ${
            ready ? "text-accent-400" : "text-ink-100/40"
          }`}
        >
          {status} {ready && "· READY"}
        </span>
      </div>
      <h3 className="mt-4 font-semibold">{title}</h3>
      <p className="text-sm text-ink-100/50">{subtitle}</p>
    </Link>
  );
}
