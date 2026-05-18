"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import {
  ArrowLeft,
  Building2,
  CheckCircle2,
  ExternalLink,
  Linkedin,
  Loader2,
  Mail,
  Save,
  Send,
  Sparkles,
  XCircle,
} from "lucide-react";

import {
  Company,
  Outreach,
  generateOutreach,
  getCompany,
  getCompanyOutreach,
  patchCompany,
  updateOutreach,
} from "@/lib/api";

export default function CompanyDetailPage() {
  const params = useParams<{ id: string }>();
  const id = parseInt(params.id, 10);

  const [company, setCompany] = useState<Company | null>(null);
  const [outreach, setOutreach] = useState<Outreach | null>(null);
  const [loading, setLoading] = useState(true);
  const [generating, setGenerating] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const load = async () => {
    try {
      const [c, o] = await Promise.all([getCompany(id), getCompanyOutreach(id)]);
      setCompany(c);
      setOutreach(o);
    } catch (e) {
      console.error(e);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    load();
  }, [id]);

  const handleGenerate = async () => {
    setError(null);
    setGenerating(true);
    try {
      const o = await generateOutreach(id);
      setOutreach(o);
    } catch (e) {
      setError(String(e));
    } finally {
      setGenerating(false);
    }
  };

  const handleSaveCompany = async (patch: Partial<Company>) => {
    if (!company) return;
    setSaving(true);
    try {
      const c = await patchCompany(id, patch);
      setCompany(c);
    } catch (e) {
      setError(String(e));
    } finally {
      setSaving(false);
    }
  };

  const handleSaveOutreach = async () => {
    if (!outreach) return;
    setSaving(true);
    try {
      const o = await updateOutreach(outreach.id, {
        subject: outreach.subject,
        cover_letter: outreach.cover_letter,
      });
      setOutreach(o);
    } catch (e) {
      setError(String(e));
    } finally {
      setSaving(false);
    }
  };

  const handleMarkSent = async () => {
    if (!outreach || !company) return;
    setSaving(true);
    try {
      const email = outreach.sent_to_email || company.contact_email || "";
      const o = await updateOutreach(outreach.id, {
        status: "sent",
        sent_to_email: email,
      });
      setOutreach(o);
      await handleSaveCompany({ status: "contacted" });
    } catch (e) {
      setError(String(e));
    } finally {
      setSaving(false);
    }
  };

  const mailtoLink = () => {
    if (!outreach || !company) return "#";
    const to = company.contact_email || "";
    const subj = encodeURIComponent(outreach.subject || "");
    const body = encodeURIComponent(outreach.cover_letter || "");
    return `mailto:${to}?subject=${subj}&body=${body}`;
  };

  if (loading) {
    return (
      <main className="min-h-screen p-6">
        <div className="flex items-center gap-2 text-ink-100/60">
          <Loader2 className="animate-spin" size={16} /> Yükleniyor…
        </div>
      </main>
    );
  }

  if (!company) {
    return (
      <main className="min-h-screen p-6">
        <p>Şirket bulunamadı.</p>
        <Link href="/companies" className="text-accent-400 underline">
          ← Şirketler
        </Link>
      </main>
    );
  }

  return (
    <main className="min-h-screen p-6">
      <header className="max-w-6xl mx-auto mb-5">
        <Link
          href="/companies"
          className="inline-flex items-center gap-1.5 text-sm text-ink-100/60 hover:text-ink-100 mb-3"
        >
          <ArrowLeft size={14} /> Şirketler
        </Link>
        <div className="flex items-start justify-between flex-wrap gap-3">
          <div>
            <div className="flex items-center gap-3">
              <h1 className="text-3xl font-bold tracking-tight">{company.name}</h1>
              <StatusBadge status={company.status} />
            </div>
            <p className="text-sm text-ink-100/50 mt-1">
              {company.country}
              {company.city && ` · ${company.city}`}
              {company.sector && ` · ${company.sector}`}
              {company.size_estimate && ` · ${company.size_estimate}`}
              {typeof company.relevance_score === "number" && (
                <span className="ml-2 text-accent-400">
                  · score {company.relevance_score}/100
                </span>
              )}
            </p>
          </div>
        </div>
      </header>

      <div className="max-w-6xl mx-auto grid grid-cols-1 lg:grid-cols-5 gap-5">
        {/* Sol: şirket bilgileri */}
        <section className="lg:col-span-2 space-y-3">
          <div className="p-5 rounded-xl border border-ink-800 bg-ink-900/40 space-y-3">
            {company.description && (
              <Field label="Hakkında">
                <p className="text-sm">{company.description}</p>
              </Field>
            )}

            <Field label="Website / Domain">
              <div className="flex items-center gap-2">
                <input
                  type="text"
                  value={company.domain || ""}
                  onChange={(e) => setCompany({ ...company, domain: e.target.value })}
                  className="flex-1 px-2 py-1 text-sm rounded border border-ink-800 bg-ink-900/60"
                />
                {company.website && (
                  <a
                    href={company.website}
                    target="_blank"
                    rel="noreferrer"
                    className="text-accent-400 hover:underline"
                  >
                    <ExternalLink size={14} />
                  </a>
                )}
              </div>
            </Field>

            <Field label="Contact Email">
              <div className="flex items-center gap-2">
                <Mail size={14} className="text-ink-100/40" />
                <input
                  type="email"
                  value={company.contact_email || ""}
                  onChange={(e) => setCompany({ ...company, contact_email: e.target.value })}
                  className="flex-1 px-2 py-1 text-sm rounded border border-ink-800 bg-ink-900/60"
                  placeholder="careers@company.com"
                />
              </div>
            </Field>

            <Field label="LinkedIn">
              <div className="flex items-center gap-2">
                <Linkedin size={14} className="text-ink-100/40" />
                <input
                  type="url"
                  value={company.linkedin_url || ""}
                  onChange={(e) => setCompany({ ...company, linkedin_url: e.target.value })}
                  className="flex-1 px-2 py-1 text-sm rounded border border-ink-800 bg-ink-900/60"
                  placeholder="https://linkedin.com/company/…"
                />
                {company.linkedin_url && (
                  <a
                    href={company.linkedin_url}
                    target="_blank"
                    rel="noreferrer"
                    className="text-accent-400 hover:underline"
                  >
                    <ExternalLink size={14} />
                  </a>
                )}
              </div>
            </Field>

            <Field label="Careers URL">
              <div className="flex items-center gap-2">
                <Building2 size={14} className="text-ink-100/40" />
                <input
                  type="url"
                  value={company.careers_url || ""}
                  onChange={(e) => setCompany({ ...company, careers_url: e.target.value })}
                  className="flex-1 px-2 py-1 text-sm rounded border border-ink-800 bg-ink-900/60"
                />
                {company.careers_url && (
                  <a
                    href={company.careers_url}
                    target="_blank"
                    rel="noreferrer"
                    className="text-accent-400 hover:underline"
                  >
                    <ExternalLink size={14} />
                  </a>
                )}
              </div>
            </Field>

            <Field label="Notlar (sana özel)">
              <textarea
                value={company.notes || ""}
                onChange={(e) => setCompany({ ...company, notes: e.target.value })}
                className="w-full px-2 py-1 text-sm rounded border border-ink-800 bg-ink-900/60 min-h-[60px]"
              />
            </Field>

            <div className="flex items-center gap-2 pt-2 border-t border-ink-800">
              <button
                onClick={() =>
                  handleSaveCompany({
                    contact_email: company.contact_email,
                    linkedin_url: company.linkedin_url,
                    careers_url: company.careers_url,
                    notes: company.notes,
                  })
                }
                disabled={saving}
                className="px-3 py-1.5 text-xs rounded bg-ink-800 hover:bg-ink-700 disabled:opacity-50 inline-flex items-center gap-1"
              >
                <Save size={12} /> Kaydet
              </button>
              <select
                value={company.status}
                onChange={(e) => handleSaveCompany({ status: e.target.value as Company["status"] })}
                className="px-2 py-1 text-xs rounded bg-ink-900/60 border border-ink-800"
              >
                <option value="discovered">Keşfedildi</option>
                <option value="approved">Onaylı</option>
                <option value="contacted">Gönderildi</option>
                <option value="rejected">Reddedildi</option>
              </select>
            </div>
          </div>
        </section>

        {/* Sağ: outreach */}
        <section className="lg:col-span-3">
          <div className="p-5 rounded-xl border border-ink-800 bg-ink-900/40 space-y-3">
            <div className="flex items-center justify-between">
              <h2 className="text-sm font-semibold uppercase tracking-wider text-ink-100/80">
                Cold Outreach Mektubu
              </h2>
              <button
                onClick={handleGenerate}
                disabled={generating}
                className="px-3 py-1.5 text-xs rounded-lg bg-accent-500 hover:bg-accent-600 text-white inline-flex items-center gap-1.5 disabled:opacity-50"
              >
                {generating ? (
                  <Loader2 className="animate-spin" size={12} />
                ) : (
                  <Sparkles size={12} />
                )}
                {outreach ? "Yeniden Üret" : "Claude ile Üret"}
              </button>
            </div>

            {!outreach && (
              <div className="p-6 rounded-lg border border-dashed border-ink-800 text-center text-sm text-ink-100/40">
                Henüz mektup üretilmedi.
                <br />
                "Claude ile Üret" butonuna bas — şirkete uygun cold outreach mektubu yazsın.
              </div>
            )}

            {outreach && (
              <>
                <Field label="Konu">
                  <input
                    type="text"
                    value={outreach.subject || ""}
                    onChange={(e) => setOutreach({ ...outreach, subject: e.target.value })}
                    className="w-full px-3 py-2 text-sm rounded border border-ink-800 bg-ink-900/60"
                  />
                </Field>

                <Field label="Mesaj (Markdown)">
                  <textarea
                    value={outreach.cover_letter || ""}
                    onChange={(e) =>
                      setOutreach({ ...outreach, cover_letter: e.target.value })
                    }
                    className="w-full px-3 py-2 text-sm rounded border border-ink-800 bg-ink-900/60 min-h-[300px] font-mono"
                  />
                </Field>

                <div className="flex items-center gap-2 pt-2 border-t border-ink-800 flex-wrap">
                  <button
                    onClick={handleSaveOutreach}
                    disabled={saving}
                    className="px-3 py-1.5 text-xs rounded bg-ink-800 hover:bg-ink-700 disabled:opacity-50 inline-flex items-center gap-1"
                  >
                    <Save size={12} /> Düzenlemeyi Kaydet
                  </button>
                  <a
                    href={mailtoLink()}
                    onClick={() => setTimeout(handleMarkSent, 1000)}
                    className="px-3 py-1.5 text-xs rounded bg-accent-500 hover:bg-accent-600 text-white inline-flex items-center gap-1"
                  >
                    <Send size={12} /> Email Aç & Gönder (mailto)
                  </a>
                  <button
                    onClick={handleMarkSent}
                    disabled={saving}
                    className="px-3 py-1.5 text-xs rounded border border-ink-800 hover:bg-ink-800 inline-flex items-center gap-1"
                  >
                    <CheckCircle2 size={12} /> Manuel "Gönderildi" işaretle
                  </button>
                  <span className="ml-auto text-xs text-ink-100/40">
                    Status: <strong className="text-ink-100/80">{outreach.status}</strong>
                    {outreach.sent_at && (
                      <> · {new Date(outreach.sent_at).toLocaleString("tr-TR")}</>
                    )}
                  </span>
                </div>
              </>
            )}
          </div>

          {error && (
            <div className="mt-3 p-3 rounded-lg bg-red-500/10 border border-red-500/30 text-red-400 text-sm flex items-start gap-2">
              <XCircle size={16} className="shrink-0 mt-0.5" />
              <div className="break-all">{error}</div>
            </div>
          )}
        </section>
      </div>
    </main>
  );
}

function Field({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div className="space-y-1">
      <label className="text-[10px] uppercase tracking-wider text-ink-100/40">{label}</label>
      {children}
    </div>
  );
}

function StatusBadge({ status }: { status: Company["status"] }) {
  const map: Record<Company["status"], { c: string; t: string }> = {
    discovered: { c: "bg-blue-500/10 text-blue-400 border-blue-500/30", t: "keşfedildi" },
    approved: { c: "bg-purple-500/10 text-purple-400 border-purple-500/30", t: "onaylı" },
    contacted: { c: "bg-green-500/10 text-green-400 border-green-500/30", t: "gönderildi" },
    rejected: { c: "bg-ink-800 text-ink-100/40 border-ink-700", t: "reddedildi" },
  };
  const s = map[status] || map.discovered;
  return (
    <span className={`px-2 py-1 text-[10px] uppercase tracking-wider rounded border ${s.c}`}>
      {s.t}
    </span>
  );
}
