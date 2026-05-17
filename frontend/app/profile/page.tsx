"use client";

import { ArrowLeft, Loader2, Save } from "lucide-react";
import Link from "next/link";
import { useEffect, useState } from "react";

import { CVUploadCard } from "@/components/CVUploadCard";
import { TagInput } from "@/components/TagInput";
import {
  CV,
  ParsedCV,
  Profile,
  createProfile,
  listCategories,
  listProfiles,
  updateProfile,
} from "@/lib/api";

const blankProfile: Profile = {
  name: "",
  category: "dev",
  target_roles: [],
  locations: [],
  languages: [],
  must_have_skills: [],
  nice_to_have: [],
  immigration_friendly: false,
  cover_letter_lang: "en",
  contact_email: "",
};

export default function ProfilePage() {
  const [categories, setCategories] = useState<Record<string, string>>({});
  const [cv, setCV] = useState<CV | null>(null);
  const [profile, setProfile] = useState<Profile>(blankProfile);
  const [saving, setSaving] = useState(false);
  const [saved, setSaved] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // İlk yüklemede kategorileri + ilk profili (varsa) çek
  useEffect(() => {
    listCategories().then(setCategories).catch(() => {});
    listProfiles()
      .then((r) => {
        if (r.items?.[0]) setProfile(r.items[0]);
      })
      .catch(() => {});
  }, []);

  const onParsed = (uploadedCV: CV, p: ParsedCV) => {
    setCV(uploadedCV);
    setProfile((prev) => ({
      ...prev,
      cv_id: uploadedCV.id,
      // Auto-fill from parsed CV (sadece boşları doldur)
      name: prev.name || p.name || "",
      contact_email: prev.contact_email || p.email || "",
      must_have_skills:
        prev.must_have_skills.length > 0 ? prev.must_have_skills : (p.skills?.slice(0, 8) || []),
      languages:
        prev.languages.length > 0
          ? prev.languages
          : (p.languages?.map((l) => l.name).slice(0, 4) || []),
    }));
  };

  const handleSave = async () => {
    setSaving(true);
    setSaved(false);
    setError(null);
    try {
      let res: Profile;
      if (profile.id) {
        res = await updateProfile(profile.id, profile);
      } else {
        res = await createProfile(profile);
      }
      setProfile(res);
      setSaved(true);
      setTimeout(() => setSaved(false), 3000);
    } catch (e) {
      setError(String(e));
    } finally {
      setSaving(false);
    }
  };

  return (
    <main className="min-h-screen p-8">
      <header className="max-w-5xl mx-auto mb-8">
        <Link
          href="/"
          className="inline-flex items-center gap-1.5 text-sm text-ink-100/60 hover:text-ink-100 mb-4"
        >
          <ArrowLeft size={14} /> Dashboard
        </Link>
        <h1 className="text-3xl font-bold tracking-tight">
          CV + Profil <span className="text-accent-400">/</span>
        </h1>
        <p className="text-sm text-ink-100/50 mt-1">
          1) CV'ni yükle, Claude analiz etsin → 2) Aşağıdaki formla tercihlerini doldur → 3) Kaydet.
        </p>
      </header>

      <div className="max-w-5xl mx-auto grid grid-cols-1 lg:grid-cols-5 gap-6">
        <section className="lg:col-span-2 space-y-4">
          <h2 className="text-sm font-semibold text-ink-100/80 uppercase tracking-wider">
            1. CV
          </h2>
          <CVUploadCard onParsed={onParsed} />
        </section>

        <section className="lg:col-span-3 space-y-4">
          <h2 className="text-sm font-semibold text-ink-100/80 uppercase tracking-wider">
            2. Tercihler
          </h2>

          <div className="space-y-4 p-5 rounded-xl border border-ink-800 bg-ink-900/40">
            <FormRow label="Ad Soyad" required>
              <input
                type="text"
                value={profile.name}
                onChange={(e) => setProfile({ ...profile, name: e.target.value })}
                className="w-full px-3 py-2 rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
                placeholder="Bartuğ Sevindik"
              />
            </FormRow>

            <FormRow label="Email">
              <input
                type="email"
                value={profile.contact_email || ""}
                onChange={(e) => setProfile({ ...profile, contact_email: e.target.value })}
                className="w-full px-3 py-2 rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
                placeholder="you@example.com"
              />
            </FormRow>

            <FormRow label="Kategori" required>
              <select
                value={profile.category}
                onChange={(e) => setProfile({ ...profile, category: e.target.value })}
                className="w-full px-3 py-2 rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
              >
                {Object.entries(categories).map(([code, label]) => (
                  <option key={code} value={code}>
                    {label}
                  </option>
                ))}
              </select>
            </FormRow>

            <FormRow label="Hedef roller (Enter / virgül)" required>
              <TagInput
                value={profile.target_roles}
                onChange={(v) => setProfile({ ...profile, target_roles: v })}
                placeholder="Full Stack Developer, Backend Engineer, Go Developer"
              />
            </FormRow>

            <FormRow label="Lokasyonlar (remote, country, city)">
              <TagInput
                value={profile.locations}
                onChange={(v) => setProfile({ ...profile, locations: v })}
                placeholder="remote, europe, germany, netherlands"
              />
            </FormRow>

            <FormRow label="Diller">
              <TagInput
                value={profile.languages}
                onChange={(v) => setProfile({ ...profile, languages: v })}
                placeholder="English, Turkish"
              />
            </FormRow>

            <div className="grid grid-cols-2 gap-3">
              <FormRow label="Min Maaş (yıllık, opsiyonel)">
                <input
                  type="number"
                  value={profile.salary_min ?? ""}
                  onChange={(e) =>
                    setProfile({
                      ...profile,
                      salary_min: e.target.value ? parseInt(e.target.value, 10) : null,
                    })
                  }
                  className="w-full px-3 py-2 rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
                  placeholder="60000"
                />
              </FormRow>
              <FormRow label="Max Maaş">
                <input
                  type="number"
                  value={profile.salary_max ?? ""}
                  onChange={(e) =>
                    setProfile({
                      ...profile,
                      salary_max: e.target.value ? parseInt(e.target.value, 10) : null,
                    })
                  }
                  className="w-full px-3 py-2 rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
                  placeholder="120000"
                />
              </FormRow>
            </div>

            <FormRow label="Must-have skills">
              <TagInput
                value={profile.must_have_skills}
                onChange={(v) => setProfile({ ...profile, must_have_skills: v })}
                placeholder="Go, Java, React, Spring Boot"
              />
            </FormRow>

            <FormRow label="Nice-to-have">
              <TagInput
                value={profile.nice_to_have}
                onChange={(v) => setProfile({ ...profile, nice_to_have: v })}
                placeholder="Kubernetes, TypeScript, GraphQL"
              />
            </FormRow>

            <FormRow label="Cover letter dili">
              <select
                value={profile.cover_letter_lang}
                onChange={(e) =>
                  setProfile({ ...profile, cover_letter_lang: e.target.value })
                }
                className="w-full px-3 py-2 rounded-lg border border-ink-800 bg-ink-900/60 outline-none focus:border-accent-500"
              >
                <option value="en">English</option>
                <option value="tr">Türkçe</option>
                <option value="de">Deutsch</option>
                <option value="nl">Nederlands</option>
                <option value="fr">Français</option>
              </select>
            </FormRow>

            <label className="flex items-center gap-2 text-sm">
              <input
                type="checkbox"
                checked={profile.immigration_friendly}
                onChange={(e) =>
                  setProfile({ ...profile, immigration_friendly: e.target.checked })
                }
                className="accent-accent-500"
              />
              Sadece <strong>visa sponsorship / immigration friendly</strong> ilanlar göster (Avrupa göçü için)
            </label>

            <div className="pt-3 border-t border-ink-800 flex items-center gap-3">
              <button
                onClick={handleSave}
                disabled={saving}
                className="px-4 py-2 rounded-lg bg-accent-500 hover:bg-accent-600 text-white inline-flex items-center gap-2 disabled:opacity-50"
              >
                {saving ? <Loader2 className="animate-spin" size={16} /> : <Save size={16} />}
                {profile.id ? "Güncelle" : "Kaydet"}
              </button>
              {saved && (
                <span className="text-sm text-green-400">✓ Kaydedildi (id={profile.id})</span>
              )}
              {error && <span className="text-sm text-red-400">{error}</span>}
            </div>
          </div>

          {profile.id && (
            <p className="text-xs text-ink-100/40">
              Sıradaki: <Link href="/runs/new" className="underline">B3 — yeni run başlat</Link> (ilan toplama + Claude eşleştirme)
            </p>
          )}
        </section>
      </div>
    </main>
  );
}

function FormRow({
  label,
  children,
  required,
}: {
  label: string;
  children: React.ReactNode;
  required?: boolean;
}) {
  return (
    <div className="space-y-1">
      <label className="text-xs text-ink-100/60 inline-flex items-center gap-1">
        {label}
        {required && <span className="text-red-400">*</span>}
      </label>
      {children}
    </div>
  );
}
