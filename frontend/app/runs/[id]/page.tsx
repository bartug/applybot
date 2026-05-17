"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { useParams } from "next/navigation";
import {
  ArrowLeft,
  Building2,
  ExternalLink,
  Globe,
  Loader2,
  MapPin,
  RefreshCw,
} from "lucide-react";

import { Job, Run, getRun, listRunJobs } from "@/lib/api";

export default function RunDetailPage() {
  const params = useParams<{ id: string }>();
  const id = parseInt(params.id, 10);

  const [run, setRun] = useState<Run | null>(null);
  const [jobs, setJobs] = useState<Job[]>([]);
  const [loading, setLoading] = useState(true);
  const [selected, setSelected] = useState<Job | null>(null);
  const [filter, setFilter] = useState("");
  const [remoteOnly, setRemoteOnly] = useState(false);
  const [minScore, setMinScore] = useState(0);

  const load = async () => {
    try {
      const [r, j] = await Promise.all([
        getRun(id),
        listRunJobs(id, { limit: 500, sort: "score" }),
      ]);
      setRun(r);
      setJobs(j.items);
      if (!selected && j.items[0]) setSelected(j.items[0]);
    } catch (e) {
      console.error(e);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    const t = setInterval(() => {
      if (run?.status === "fetching" || run?.status === "matching" || run?.status === "pending") {
        load();
      }
    }, 4000);
    return () => clearInterval(t);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [id, run?.status]);

  const filtered = useMemo(() => {
    let out = jobs;
    if (remoteOnly) out = out.filter((j) => j.remote);
    if (minScore > 0) out = out.filter((j) => (j.pre_score ?? 0) >= minScore);
    if (filter.trim()) {
      const q = filter.toLowerCase();
      out = out.filter(
        (j) =>
          j.title.toLowerCase().includes(q) ||
          (j.company || "").toLowerCase().includes(q) ||
          (j.location || "").toLowerCase().includes(q)
      );
    }
    return out;
  }, [jobs, filter, remoteOnly, minScore]);

  return (
    <main className="min-h-screen p-4 lg:p-6">
      <header className="max-w-7xl mx-auto mb-4">
        <Link
          href="/runs"
          className="inline-flex items-center gap-1.5 text-sm text-ink-100/60 hover:text-ink-100 mb-2"
        >
          <ArrowLeft size={14} /> Aramalar
        </Link>
        <div className="flex items-end justify-between flex-wrap gap-3">
          <div>
            <h1 className="text-2xl font-bold tracking-tight">
              Run #{id} <span className="text-accent-400">/</span>
            </h1>
            {run && (
              <p className="text-xs text-ink-100/50 mt-1">
                {run.sources.join(", ")} · {run.jobs_fetched} ilan ·{" "}
                {new Date(run.created_at).toLocaleString("tr-TR")}
              </p>
            )}
          </div>
          <div className="flex items-center gap-2">
            {run && <RunStatus status={run.status} />}
            <button
              onClick={load}
              className="p-1.5 rounded-lg border border-ink-800 hover:bg-ink-800 text-ink-100/60"
              title="Refresh"
            >
              <RefreshCw size={14} />
            </button>
          </div>
        </div>
      </header>

      {/* Filtreler */}
      <section className="max-w-7xl mx-auto mb-3 flex flex-wrap items-center gap-2">
        <input
          type="text"
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
          placeholder="Title / company / location ara…"
          className="flex-1 min-w-[200px] px-3 py-1.5 text-sm rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
        />
        <label className="inline-flex items-center gap-1.5 text-xs text-ink-100/60">
          <input
            type="checkbox"
            checked={remoteOnly}
            onChange={(e) => setRemoteOnly(e.target.checked)}
            className="accent-accent-500"
          />
          remote
        </label>
        <label className="inline-flex items-center gap-1.5 text-xs text-ink-100/60">
          min score
          <input
            type="number"
            value={minScore}
            onChange={(e) => setMinScore(parseInt(e.target.value, 10) || 0)}
            className="w-14 px-2 py-1 rounded border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
            min={0}
            max={100}
          />
        </label>
        <span className="text-xs text-ink-100/40">
          {filtered.length} / {jobs.length}
        </span>
      </section>

      {loading ? (
        <div className="max-w-7xl mx-auto flex items-center gap-2 text-ink-100/60 text-sm">
          <Loader2 className="animate-spin" size={16} /> Yükleniyor…
        </div>
      ) : (
        <div className="max-w-7xl mx-auto grid grid-cols-1 lg:grid-cols-5 gap-4">
          {/* Sol: liste */}
          <div className="lg:col-span-2 space-y-1.5 max-h-[calc(100vh-200px)] overflow-y-auto pr-1">
            {filtered.map((j) => (
              <JobRow
                key={j.id}
                job={j}
                active={selected?.id === j.id}
                onClick={() => setSelected(j)}
              />
            ))}
            {filtered.length === 0 && (
              <div className="p-4 text-sm text-ink-100/40 text-center">
                Filtreyle eşleşen ilan yok.
              </div>
            )}
          </div>

          {/* Sağ: detay */}
          <div className="lg:col-span-3">
            {selected ? (
              <JobDetail job={selected} />
            ) : (
              <div className="p-8 rounded-xl border border-dashed border-ink-800 text-center text-ink-100/40">
                Soldan bir ilan seç.
              </div>
            )}
          </div>
        </div>
      )}
    </main>
  );
}

function JobRow({
  job,
  active,
  onClick,
}: {
  job: Job;
  active: boolean;
  onClick: () => void;
}) {
  const score = job.pre_score ?? 0;
  return (
    <button
      onClick={onClick}
      className={`w-full text-left p-3 rounded-lg border transition ${
        active
          ? "border-accent-500/50 bg-accent-500/5"
          : "border-ink-800 bg-ink-900/40 hover:bg-ink-900"
      }`}
    >
      <div className="flex items-center justify-between gap-2">
        <p className="font-medium text-sm line-clamp-1">{job.title}</p>
        <ScoreBadge score={score} />
      </div>
      <div className="flex items-center gap-2 text-xs text-ink-100/50 mt-1">
        {job.company && (
          <span className="inline-flex items-center gap-1 line-clamp-1 max-w-[150px]">
            <Building2 size={11} /> {job.company}
          </span>
        )}
        {job.location && (
          <span className="inline-flex items-center gap-1 line-clamp-1 max-w-[150px]">
            <MapPin size={11} /> {job.location}
          </span>
        )}
      </div>
      <div className="flex items-center gap-1 mt-1.5 flex-wrap">
        <span className="px-1.5 py-0.5 text-[10px] uppercase tracking-wider rounded bg-ink-800 text-ink-100/60">
          {job.source}
        </span>
        {job.remote && (
          <span className="px-1.5 py-0.5 text-[10px] uppercase tracking-wider rounded bg-green-500/15 text-green-400">
            remote
          </span>
        )}
        {job.language && job.language !== "en" && (
          <span className="px-1.5 py-0.5 text-[10px] uppercase tracking-wider rounded bg-blue-500/15 text-blue-400">
            {job.language}
          </span>
        )}
      </div>
    </button>
  );
}

function ScoreBadge({ score }: { score: number }) {
  const color =
    score >= 70 ? "bg-green-500/15 text-green-400" :
    score >= 40 ? "bg-yellow-500/15 text-yellow-400" :
                  "bg-ink-800 text-ink-100/40";
  return (
    <span className={`px-1.5 py-0.5 text-xs font-mono rounded ${color}`}>
      {score}
    </span>
  );
}

function JobDetail({ job }: { job: Job }) {
  return (
    <div className="p-5 rounded-xl border border-ink-800 bg-ink-900/40 space-y-3 max-h-[calc(100vh-200px)] overflow-y-auto">
      <div>
        <h2 className="text-xl font-bold">{job.title}</h2>
        <div className="flex items-center gap-3 mt-1 text-sm text-ink-100/60">
          {job.company && (
            <span className="inline-flex items-center gap-1">
              <Building2 size={13} /> {job.company}
            </span>
          )}
          {job.location && (
            <span className="inline-flex items-center gap-1">
              <MapPin size={13} /> {job.location}
            </span>
          )}
          {job.language && (
            <span className="inline-flex items-center gap-1">
              <Globe size={13} /> {job.language}
            </span>
          )}
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <span className="px-2 py-0.5 text-[10px] uppercase tracking-wider rounded bg-ink-800">
          {job.source}
        </span>
        {job.remote && (
          <span className="px-2 py-0.5 text-[10px] uppercase tracking-wider rounded bg-green-500/15 text-green-400">
            remote
          </span>
        )}
        {typeof job.pre_score === "number" && (
          <span className="px-2 py-0.5 text-xs rounded bg-accent-500/15 text-accent-400">
            pre-score {job.pre_score}/100
          </span>
        )}
        {job.url && (
          <a
            href={job.url}
            target="_blank"
            rel="noreferrer"
            className="ml-auto text-xs text-accent-400 hover:underline inline-flex items-center gap-1"
          >
            İlanı aç <ExternalLink size={12} />
          </a>
        )}
      </div>

      {job.keywords && job.keywords.length > 0 && (
        <div>
          <p className="text-[10px] uppercase tracking-wider text-ink-100/40 mb-1">
            Eşleşen anahtar kelimeler
          </p>
          <div className="flex flex-wrap gap-1">
            {job.keywords.map((k) => (
              <span
                key={k}
                className="px-2 py-0.5 text-xs rounded-md bg-green-500/10 text-green-400 border border-green-500/20"
              >
                {k}
              </span>
            ))}
          </div>
        </div>
      )}

      {job.salary && (
        <div>
          <p className="text-[10px] uppercase tracking-wider text-ink-100/40 mb-1">
            Maaş
          </p>
          <p className="text-sm">
            {job.salary.min ? `${job.salary.min}` : "?"} – {job.salary.max ? `${job.salary.max}` : "?"}{" "}
            {job.salary.currency || ""} {job.salary.period && `/${job.salary.period}`}
          </p>
        </div>
      )}

      {job.description && (
        <div>
          <p className="text-[10px] uppercase tracking-wider text-ink-100/40 mb-1">
            Açıklama
          </p>
          <p className="text-sm text-ink-100/80 whitespace-pre-line line-clamp-[40]">
            {job.description}
          </p>
        </div>
      )}

      <div className="pt-4 border-t border-ink-800 text-xs text-ink-100/40">
        <p>
          B5'te Claude bu ilan için cover letter + uyarlanmış CV üretecek.
          <br />
          B6'da "Gönder" / "Hepsini Gönder" butonları olacak.
        </p>
      </div>
    </div>
  );
}

function RunStatus({ status }: { status: Run["status"] }) {
  const map = {
    pending:  { c: "bg-yellow-500/10 text-yellow-400 border-yellow-500/30", t: "bekliyor" },
    fetching: { c: "bg-blue-500/10 text-blue-400 border-blue-500/30",       t: "toplanıyor…" },
    matching: { c: "bg-purple-500/10 text-purple-400 border-purple-500/30", t: "eşleşiyor…" },
    done:     { c: "bg-green-500/10 text-green-400 border-green-500/30",    t: "tamamlandı" },
    failed:   { c: "bg-red-500/10 text-red-400 border-red-500/30",          t: "başarısız" },
  } as const;
  const s = map[status] || map.pending;
  return (
    <span className={`px-2 py-1 text-[10px] uppercase tracking-wider rounded border ${s.c}`}>
      {s.t}
    </span>
  );
}
