"use client";

import { useRouter } from "next/navigation";
import Link from "next/link";
import { useEffect, useState } from "react";
import { ArrowLeft, CheckCircle2, Loader2, Sparkles, XCircle } from "lucide-react";

import {
  Profile,
  SourceInfo,
  listProfiles,
  listSources,
  startRun,
} from "@/lib/api";

export default function NewRunPage() {
  const router = useRouter();
  const [profiles, setProfiles] = useState<Profile[]>([]);
  const [sources, setSources] = useState<SourceInfo[]>([]);
  const [profileId, setProfileId] = useState<number | null>(null);
  const [selected, setSelected] = useState<Set<string>>(new Set());
  const [starting, setStarting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    listProfiles().then((r) => {
      setProfiles(r.items);
      if (r.items[0]?.id) setProfileId(r.items[0].id);
    });
    listSources().then((s) => {
      setSources(s);
      // Auto-select all configured sources by default
      setSelected(new Set(s.filter((x) => x.configured).map((x) => x.name)));
    });
  }, []);

  const toggle = (name: string) => {
    const next = new Set(selected);
    if (next.has(name)) next.delete(name);
    else next.add(name);
    setSelected(next);
  };

  const handleStart = async () => {
    if (!profileId) {
      setError("Önce bir profil seç");
      return;
    }
    if (selected.size === 0) {
      setError("En az bir kaynak seç");
      return;
    }
    setStarting(true);
    setError(null);
    try {
      const run = await startRun(profileId, Array.from(selected));
      router.push(`/runs/${run.id}`);
    } catch (e) {
      setError(String(e));
      setStarting(false);
    }
  };

  const noProfile = profiles.length === 0;

  return (
    <main className="min-h-screen p-8">
      <header className="max-w-3xl mx-auto mb-8">
        <Link
          href="/runs"
          className="inline-flex items-center gap-1.5 text-sm text-ink-100/60 hover:text-ink-100 mb-4"
        >
          <ArrowLeft size={14} /> Arama listesi
        </Link>
        <h1 className="text-3xl font-bold tracking-tight">
          Yeni Arama <span className="text-accent-400">/</span>
        </h1>
        <p className="text-sm text-ink-100/50 mt-1">
          Profil + kaynakları seç, dünya çapında iş ilanlarını toplayalım.
        </p>
      </header>

      <section className="max-w-3xl mx-auto space-y-6">
        {/* Profile select */}
        <div className="p-5 rounded-xl border border-ink-800 bg-ink-900/40">
          <h2 className="text-sm font-semibold mb-3 uppercase tracking-wider text-ink-100/80">
            1. Profil
          </h2>
          {noProfile ? (
            <div className="p-4 rounded-lg bg-yellow-500/10 border border-yellow-500/30 text-yellow-400 text-sm">
              Henüz profil yok.{" "}
              <Link href="/profile" className="underline">
                Önce bir profil oluştur →
              </Link>
            </div>
          ) : (
            <select
              value={profileId ?? ""}
              onChange={(e) => setProfileId(parseInt(e.target.value, 10))}
              className="w-full px-3 py-2 rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
            >
              {profiles.map((p) => (
                <option key={p.id} value={p.id}>
                  {p.name} — {p.category} ({p.target_roles.join(", ").slice(0, 60)})
                </option>
              ))}
            </select>
          )}
        </div>

        {/* Sources */}
        <div className="p-5 rounded-xl border border-ink-800 bg-ink-900/40">
          <h2 className="text-sm font-semibold mb-3 uppercase tracking-wider text-ink-100/80">
            2. Job Source'ları
          </h2>
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-2">
            {sources.map((s) => (
              <SourceCheckbox
                key={s.name}
                name={s.name}
                configured={s.configured}
                checked={selected.has(s.name)}
                onChange={() => toggle(s.name)}
              />
            ))}
          </div>
          <p className="text-xs text-ink-100/40 mt-3">
            <strong>configured</strong> olmayan source'lar için .env'de API key gerekli. Adzuna
            App ID + Key gerektirir; diğerleri public.
          </p>
        </div>

        {/* Action */}
        <div className="flex items-center gap-3">
          <button
            onClick={handleStart}
            disabled={starting || noProfile || !profileId || selected.size === 0}
            className="px-5 py-2.5 rounded-lg bg-accent-500 hover:bg-accent-600 text-white font-medium inline-flex items-center gap-2 disabled:opacity-50"
          >
            {starting ? (
              <Loader2 className="animate-spin" size={16} />
            ) : (
              <Sparkles size={16} />
            )}
            {starting ? "Başlatılıyor…" : "Aramayı Başlat"}
          </button>
          {error && (
            <div className="flex items-center gap-2 text-sm text-red-400">
              <XCircle size={16} /> {error}
            </div>
          )}
        </div>
      </section>
    </main>
  );
}

function SourceCheckbox({
  name,
  configured,
  checked,
  onChange,
}: {
  name: string;
  configured: boolean;
  checked: boolean;
  onChange: () => void;
}) {
  return (
    <label
      className={`flex items-center gap-3 p-3 rounded-lg border cursor-pointer transition ${
        checked
          ? "border-accent-500/40 bg-accent-500/5"
          : "border-ink-800 bg-ink-900/60 hover:border-ink-100/30"
      } ${!configured ? "opacity-60" : ""}`}
    >
      <input
        type="checkbox"
        checked={checked}
        onChange={onChange}
        disabled={!configured}
        className="accent-accent-500"
      />
      <div className="flex-1">
        <p className="font-medium text-sm">{labelFor(name)}</p>
        <p className="text-xs text-ink-100/40">{descFor(name)}</p>
      </div>
      {configured ? (
        <CheckCircle2 className="text-green-400" size={14} />
      ) : (
        <span className="text-[10px] uppercase tracking-wider text-yellow-400">
          key gerekli
        </span>
      )}
    </label>
  );
}

function labelFor(name: string) {
  switch (name) {
    case "remotive": return "Remotive";
    case "wwr": return "We Work Remotely";
    case "themuse": return "The Muse";
    case "adzuna": return "Adzuna";
    case "jsearch": return "JSearch (RapidAPI)";
    default: return name;
  }
}

function descFor(name: string) {
  switch (name) {
    case "remotive": return "Remote-only, software-dev kategorisi";
    case "wwr": return "Remote, 6 kategori RSS (programming, backend, ...)";
    case "themuse": return "Public API, software engineering";
    case "adzuna": return "16 ülke, REST API (free tier)";
    case "jsearch": return "LinkedIn/Indeed aggregator (RapidAPI)";
    default: return "";
  }
}
