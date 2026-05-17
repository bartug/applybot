"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ArrowLeft, Briefcase, Loader2, Plus } from "lucide-react";

import { Run, listRuns } from "@/lib/api";

export default function RunsListPage() {
  const [runs, setRuns] = useState<Run[]>([]);
  const [loading, setLoading] = useState(true);

  const load = async () => {
    try {
      const r = await listRuns();
      setRuns(r.items);
    } catch (e) {
      console.error(e);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
    const t = setInterval(load, 5000); // active run varsa refresh et
    return () => clearInterval(t);
  }, []);

  return (
    <main className="min-h-screen p-8">
      <header className="max-w-5xl mx-auto mb-8">
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 text-sm text-ink-100/60 hover:text-ink-100 mb-4"
        >
          <ArrowLeft size={14} /> Dashboard
        </Link>
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold tracking-tight">
              Aramalar <span className="text-accent-400">/</span>
            </h1>
            <p className="text-sm text-ink-100/50 mt-1">
              Profilini job source'larında tara, sonuçları gör.
            </p>
          </div>
          <Link
            href="/runs/new"
            className="inline-flex items-center gap-2 px-4 py-2 rounded-lg bg-accent-500 hover:bg-accent-600 text-white"
          >
            <Plus size={16} /> Yeni Arama
          </Link>
        </div>
      </header>

      <section className="max-w-5xl mx-auto">
        {loading ? (
          <div className="flex items-center gap-2 text-ink-100/60 text-sm">
            <Loader2 className="animate-spin" size={16} /> Yükleniyor…
          </div>
        ) : runs.length === 0 ? (
          <div className="p-8 rounded-xl border border-dashed border-ink-800 text-center">
            <Briefcase className="mx-auto text-ink-100/30 mb-3" size={32} />
            <p className="text-ink-100/60">Henüz arama yok.</p>
            <Link
              href="/runs/new"
              className="inline-block mt-3 text-accent-400 hover:underline text-sm"
            >
              İlk aramayı başlat →
            </Link>
          </div>
        ) : (
          <div className="space-y-2">
            {runs.map((r) => (
              <Link
                key={r.id}
                href={`/runs/${r.id}`}
                className="block p-4 rounded-xl border border-ink-800 bg-ink-900/40 hover:bg-ink-900/70 transition"
              >
                <div className="flex items-center justify-between">
                  <div>
                    <p className="font-medium">Run #{r.id}</p>
                    <p className="text-xs text-ink-100/40 mt-0.5">
                      Profile {r.profile_id} · {r.sources.join(", ")} ·{" "}
                      {new Date(r.created_at).toLocaleString("tr-TR")}
                    </p>
                  </div>
                  <div className="flex items-center gap-4">
                    <RunStatus status={r.status} />
                    <div className="text-right">
                      <p className="text-xl font-bold text-accent-400">
                        {r.jobs_fetched}
                      </p>
                      <p className="text-[10px] uppercase tracking-wider text-ink-100/40">
                        ilan
                      </p>
                    </div>
                  </div>
                </div>
                {r.error_message && (
                  <p className="text-xs text-red-400 mt-2">{r.error_message}</p>
                )}
              </Link>
            ))}
          </div>
        )}
      </section>
    </main>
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
