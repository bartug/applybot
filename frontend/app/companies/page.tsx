"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { ArrowLeft, Building2, ExternalLink, Linkedin, Loader2, Mail, Plus, Sparkles } from "lucide-react";

import {
  Company,
  DiscoveryRun,
  listCompanies,
  listDiscoveries,
} from "@/lib/api";

export default function CompaniesPage() {
  const [discoveries, setDiscoveries] = useState<DiscoveryRun[]>([]);
  const [companies, setCompanies] = useState<Company[]>([]);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState<string>("all");
  const [countryFilter, setCountryFilter] = useState<string>("");

  const load = async () => {
    try {
      const [d, c] = await Promise.all([
        listDiscoveries(),
        listCompanies({ limit: 500 }),
      ]);
      setDiscoveries(d.items);
      setCompanies(c.items);
    } catch (e) {
      console.error(e);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    const t = setInterval(load, 5000);
    return () => clearInterval(t);
  }, []);

  const filtered = useMemo(() => {
    let out = companies;
    if (statusFilter !== "all") out = out.filter((c) => c.status === statusFilter);
    if (countryFilter) {
      out = out.filter((c) => (c.country || "").toLowerCase().includes(countryFilter.toLowerCase()));
    }
    if (filter.trim()) {
      const q = filter.toLowerCase();
      out = out.filter(
        (c) =>
          c.name.toLowerCase().includes(q) ||
          (c.description || "").toLowerCase().includes(q) ||
          (c.sector || "").toLowerCase().includes(q)
      );
    }
    return out;
  }, [companies, filter, statusFilter, countryFilter]);

  const stats = useMemo(() => {
    return {
      total: companies.length,
      discovered: companies.filter((c) => c.status === "discovered").length,
      approved: companies.filter((c) => c.status === "approved").length,
      contacted: companies.filter((c) => c.status === "contacted").length,
    };
  }, [companies]);

  return (
    <main className="min-h-screen p-6">
      <header className="max-w-6xl mx-auto mb-6">
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 text-sm text-ink-100/60 hover:text-ink-100 mb-3"
        >
          <ArrowLeft size={14} /> Dashboard
        </Link>
        <div className="flex items-end justify-between flex-wrap gap-3">
          <div>
            <h1 className="text-3xl font-bold tracking-tight">
              Şirketler <span className="text-accent-400">/</span>
            </h1>
            <p className="text-sm text-ink-100/50 mt-1">
              Ülke + sektör seç, Claude şirketleri çıkarsın, soğuk başvuru gönder.
            </p>
          </div>
          <Link
            href="/companies/new"
            className="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-accent-500 hover:bg-accent-600 text-white"
          >
            <Plus size={16} /> Yeni Keşif
          </Link>
        </div>

        {/* Stats */}
        <div className="grid grid-cols-4 gap-3 mt-5">
          <StatCard label="Toplam" value={stats.total} />
          <StatCard label="Keşfedildi" value={stats.discovered} color="ink" />
          <StatCard label="Onaylı" value={stats.approved} color="green" />
          <StatCard label="Gönderildi" value={stats.contacted} color="accent" />
        </div>
      </header>

      <section className="max-w-6xl mx-auto">
        {/* Recent discoveries */}
        {discoveries.length > 0 && (
          <div className="mb-5">
            <h2 className="text-xs font-semibold uppercase tracking-wider text-ink-100/60 mb-2">
              Son Keşif Çalışmaları
            </h2>
            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-2">
              {discoveries.slice(0, 6).map((d) => (
                <DiscoveryCard key={d.id} d={d} />
              ))}
            </div>
          </div>
        )}

        {/* Filters */}
        <div className="flex flex-wrap items-center gap-2 mb-3">
          <input
            type="text"
            value={filter}
            onChange={(e) => setFilter(e.target.value)}
            placeholder="Şirket / sektör / açıklama ara…"
            className="flex-1 min-w-[200px] px-3 py-1.5 text-sm rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
          />
          <input
            type="text"
            value={countryFilter}
            onChange={(e) => setCountryFilter(e.target.value)}
            placeholder="Ülke…"
            className="w-32 px-3 py-1.5 text-sm rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
          />
          <select
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value)}
            className="px-3 py-1.5 text-sm rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
          >
            <option value="all">Tüm statüler</option>
            <option value="discovered">Keşfedildi</option>
            <option value="approved">Onaylı</option>
            <option value="contacted">Gönderildi</option>
            <option value="rejected">Reddedildi</option>
          </select>
          <span className="text-xs text-ink-100/40">
            {filtered.length} / {companies.length}
          </span>
        </div>

        {loading ? (
          <div className="flex items-center gap-2 text-ink-100/60 text-sm">
            <Loader2 className="animate-spin" size={16} /> Yükleniyor…
          </div>
        ) : filtered.length === 0 ? (
          <div className="p-8 rounded-xl border border-dashed border-ink-800 text-center">
            <Building2 className="mx-auto text-ink-100/30 mb-3" size={32} />
            <p className="text-ink-100/60">
              {companies.length === 0 ? "Henüz şirket yok." : "Filtreyle eşleşen şirket yok."}
            </p>
            {companies.length === 0 && (
              <Link
                href="/companies/new"
                className="inline-block mt-3 text-accent-400 hover:underline text-sm"
              >
                İlk keşfi başlat →
              </Link>
            )}
          </div>
        ) : (
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {filtered.map((c) => (
              <CompanyCard key={c.id} c={c} />
            ))}
          </div>
        )}
      </section>
    </main>
  );
}

function StatCard({ label, value, color = "ink" }: { label: string; value: number; color?: string }) {
  const colors: Record<string, string> = {
    ink: "text-ink-100/60",
    green: "text-green-400",
    accent: "text-accent-400",
  };
  return (
    <div className="p-3 rounded-xl border border-ink-800 bg-ink-900/40">
      <p className={`text-2xl font-bold ${colors[color] || colors.ink}`}>{value}</p>
      <p className="text-[10px] uppercase tracking-wider text-ink-100/40">{label}</p>
    </div>
  );
}

function DiscoveryCard({ d }: { d: DiscoveryRun }) {
  const statusColors: Record<string, string> = {
    pending: "text-yellow-400",
    running: "text-blue-400 animate-pulse",
    done: "text-green-400",
    failed: "text-red-400",
  };
  return (
    <div className="p-3 rounded-lg border border-ink-800 bg-ink-900/40 text-xs">
      <div className="flex items-center justify-between">
        <span className="font-medium">Discovery #{d.id}</span>
        <span className={`uppercase tracking-wider text-[10px] ${statusColors[d.status]}`}>
          {d.status}
        </span>
      </div>
      <p className="text-ink-100/40 mt-1">
        {d.countries.join(", ")} · {d.sectors.join(", ")}
      </p>
      <p className="text-ink-100/40">
        {d.companies_found}/{d.target_count} şirket bulundu
      </p>
      {d.error_message && (
        <p className="text-red-400 mt-1 line-clamp-2">{d.error_message}</p>
      )}
    </div>
  );
}

function CompanyCard({ c }: { c: Company }) {
  return (
    <Link
      href={`/companies/${c.id}`}
      className="p-4 rounded-xl border border-ink-800 bg-ink-900/40 hover:bg-ink-900 transition block"
    >
      <div className="flex items-start justify-between gap-2">
        <div className="flex-1 min-w-0">
          <h3 className="font-semibold truncate">{c.name}</h3>
          <p className="text-xs text-ink-100/50 mt-0.5">
            {c.country}
            {c.city && ` · ${c.city}`}
            {c.sector && ` · ${c.sector}`}
            {c.size_estimate && ` · ${c.size_estimate}`}
          </p>
        </div>
        {typeof c.relevance_score === "number" && (
          <ScoreBadge score={c.relevance_score} />
        )}
      </div>
      {c.description && (
        <p className="text-sm text-ink-100/70 mt-2 line-clamp-2">{c.description}</p>
      )}
      <div className="flex items-center gap-2 mt-3 text-[11px]">
        {c.contact_email && (
          <span className="inline-flex items-center gap-1 text-ink-100/50">
            <Mail size={11} /> {c.contact_email}
          </span>
        )}
        {c.linkedin_url && (
          <span className="inline-flex items-center gap-1 text-ink-100/50">
            <Linkedin size={11} /> linkedin
          </span>
        )}
        {c.website && (
          <span className="inline-flex items-center gap-1 text-accent-400 ml-auto">
            <ExternalLink size={11} />
          </span>
        )}
      </div>
    </Link>
  );
}

function ScoreBadge({ score }: { score: number }) {
  const color =
    score >= 70 ? "bg-green-500/15 text-green-400" :
    score >= 40 ? "bg-yellow-500/15 text-yellow-400" :
                  "bg-ink-800 text-ink-100/40";
  return (
    <span className={`px-2 py-0.5 text-xs font-mono rounded shrink-0 ${color}`}>
      {score}
    </span>
  );
}
