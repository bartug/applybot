"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { ArrowLeft, Loader2, Sparkles, XCircle } from "lucide-react";

import {
  Profile,
  listCountries,
  listProfiles,
  listSectors,
  startDiscovery,
} from "@/lib/api";

export default function NewDiscoveryPage() {
  const router = useRouter();
  const [profiles, setProfiles] = useState<Profile[]>([]);
  const [profileId, setProfileId] = useState<number | null>(null);
  const [sectors, setSectors] = useState<Record<string, string>>({});
  const [countries, setCountries] = useState<Record<string, string>>({});
  const [selectedSectors, setSelectedSectors] = useState<Set<string>>(new Set());
  const [selectedCountries, setSelectedCountries] = useState<Set<string>>(new Set());
  const [targetCount, setTargetCount] = useState(30);
  const [starting, setStarting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    listProfiles().then((r) => {
      setProfiles(r.items);
      if (r.items[0]?.id) setProfileId(r.items[0].id);
    });
    listSectors().then(setSectors);
    listCountries().then(setCountries);
  }, []);

  const toggleSector = (key: string) => {
    const next = new Set(selectedSectors);
    if (next.has(key)) next.delete(key);
    else next.add(key);
    setSelectedSectors(next);
  };

  const toggleCountry = (key: string) => {
    const next = new Set(selectedCountries);
    if (next.has(key)) next.delete(key);
    else next.add(key);
    setSelectedCountries(next);
  };

  const handleStart = async () => {
    if (!profileId) {
      setError("Profil seç");
      return;
    }
    if (selectedCountries.size === 0) {
      setError("En az 1 ülke seç");
      return;
    }
    if (selectedSectors.size === 0) {
      setError("En az 1 sektör seç");
      return;
    }
    setStarting(true);
    setError(null);
    try {
      // Send full country names (not codes) so Claude prompt is clean
      const countryNames = Array.from(selectedCountries).map((k) => countries[k] || k);
      const sectorLabels = Array.from(selectedSectors).map((k) => sectors[k] || k);
      const d = await startDiscovery({
        profile_id: profileId,
        countries: countryNames,
        sectors: sectorLabels,
        target_count: targetCount,
      });
      // Redirect to companies list (discovery runs async)
      router.push("/companies?d=" + d.id);
    } catch (e) {
      setError(String(e));
      setStarting(false);
    }
  };

  return (
    <main className="min-h-screen p-6">
      <header className="max-w-3xl mx-auto mb-6">
        <Link
          href="/companies"
          className="inline-flex items-center gap-1.5 text-sm text-ink-100/60 hover:text-ink-100 mb-3"
        >
          <ArrowLeft size={14} /> Şirketler
        </Link>
        <h1 className="text-3xl font-bold tracking-tight">
          Yeni Şirket Keşfi <span className="text-accent-400">/</span>
        </h1>
        <p className="text-sm text-ink-100/50 mt-1">
          Ülke + sektör seç. Claude profiline uygun şirketleri çıkaracak (email + LinkedIn ile).
        </p>
      </header>

      <section className="max-w-3xl mx-auto space-y-5">
        {/* Profile */}
        <Card title="1. Profil">
          {profiles.length === 0 ? (
            <div className="p-4 rounded-lg bg-yellow-500/10 border border-yellow-500/30 text-yellow-400 text-sm">
              Profil yok.{" "}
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
                  {p.name} — {p.category}
                </option>
              ))}
            </select>
          )}
        </Card>

        {/* Countries */}
        <Card title={`2. Ülkeler (${selectedCountries.size})`}>
          <div className="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-1.5">
            {Object.entries(countries).map(([code, label]) => (
              <Chip
                key={code}
                active={selectedCountries.has(code)}
                onClick={() => toggleCountry(code)}
              >
                {label}
              </Chip>
            ))}
          </div>
        </Card>

        {/* Sectors */}
        <Card title={`3. Sektörler (${selectedSectors.size})`}>
          <div className="grid grid-cols-2 sm:grid-cols-3 gap-1.5">
            {Object.entries(sectors).map(([code, label]) => (
              <Chip
                key={code}
                active={selectedSectors.has(code)}
                onClick={() => toggleSector(code)}
              >
                {label}
              </Chip>
            ))}
          </div>
        </Card>

        {/* Target count */}
        <Card title="4. Hedef şirket sayısı">
          <div className="flex items-center gap-3">
            <input
              type="range"
              min={10}
              max={80}
              step={5}
              value={targetCount}
              onChange={(e) => setTargetCount(parseInt(e.target.value, 10))}
              className="flex-1 accent-accent-500"
            />
            <span className="font-mono text-lg w-12 text-center">{targetCount}</span>
          </div>
          <p className="text-xs text-ink-100/40 mt-1">
            Claude {targetCount} şirket bulmaya çalışacak (batch'ler halinde). Ne kadar çok = ne kadar uzun.
            ~{Math.ceil(targetCount / 30)} Claude çağrısı, her biri ~30-60s.
          </p>
        </Card>

        {/* Action */}
        <div className="flex items-center gap-3">
          <button
            onClick={handleStart}
            disabled={
              starting ||
              profiles.length === 0 ||
              !profileId ||
              selectedCountries.size === 0 ||
              selectedSectors.size === 0
            }
            className="px-5 py-2.5 rounded-lg bg-accent-500 hover:bg-accent-600 text-white font-medium inline-flex items-center gap-2 disabled:opacity-50"
          >
            {starting ? (
              <Loader2 className="animate-spin" size={16} />
            ) : (
              <Sparkles size={16} />
            )}
            {starting ? "Başlatılıyor…" : "Keşfi Başlat"}
          </button>
          {error && (
            <div className="flex items-center gap-2 text-sm text-red-400">
              <XCircle size={16} /> {error}
            </div>
          )}
        </div>

        <div className="text-xs text-ink-100/40 leading-relaxed">
          <strong>Akış:</strong> Claude profilini ve seçtiğin ülke/sektör'leri okur, {targetCount}{" "}
          gerçek şirket önerir. Her biri için: tahmini email, LinkedIn URL, relevance skoru.
          Discovery arka planda çalışır — şirketler listesinde belirmeye başladıklarını göreceksin.
        </div>
      </section>
    </main>
  );
}

function Card({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div className="p-5 rounded-xl border border-ink-800 bg-ink-900/40">
      <h2 className="text-sm font-semibold mb-3 uppercase tracking-wider text-ink-100/80">
        {title}
      </h2>
      {children}
    </div>
  );
}

function Chip({
  active,
  onClick,
  children,
}: {
  active: boolean;
  onClick: () => void;
  children: React.ReactNode;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={`px-3 py-1.5 text-sm rounded-lg border transition text-left ${
        active
          ? "border-accent-500 bg-accent-500/10 text-accent-400"
          : "border-ink-800 bg-ink-900/60 hover:border-ink-100/30 text-ink-100/80"
      }`}
    >
      {children}
    </button>
  );
}
