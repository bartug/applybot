"use client";

import { CheckCircle2, FileText, Loader2, Sparkles, Upload, XCircle } from "lucide-react";
import { useRef, useState } from "react";
import { CV, uploadCV, parseCV, ParsedCV } from "@/lib/api";

export function CVUploadCard({ onParsed }: { onParsed?: (cv: CV, parsed: ParsedCV) => void }) {
  const [cv, setCV] = useState<CV | null>(null);
  const [parsed, setParsed] = useState<ParsedCV | null>(null);
  const [uploading, setUploading] = useState(false);
  const [parsing, setParsing] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const fileRef = useRef<HTMLInputElement>(null);
  const [dragOver, setDragOver] = useState(false);

  const handleFile = async (file: File) => {
    setError(null);
    setUploading(true);
    setParsed(null);
    try {
      const newCV = await uploadCV(file);
      setCV(newCV);
      // Eğer zaten parse edilmişse göster
      if (newCV.parse_status === "done" && newCV.parsed_json) {
        setParsed(newCV.parsed_json);
        onParsed?.(newCV, newCV.parsed_json);
      }
    } catch (e) {
      setError(String(e));
    } finally {
      setUploading(false);
    }
  };

  const handleParse = async () => {
    if (!cv) return;
    setError(null);
    setParsing(true);
    try {
      const res = await parseCV(cv.id);
      setParsed(res.parsed);
      setCV({ ...cv, parse_status: "done", parsed_json: res.parsed });
      onParsed?.(cv, res.parsed);
    } catch (e) {
      setError(String(e));
    } finally {
      setParsing(false);
    }
  };

  return (
    <div className="space-y-4">
      {!cv && (
        <div
          onClick={() => fileRef.current?.click()}
          onDragOver={(e) => { e.preventDefault(); setDragOver(true); }}
          onDragLeave={() => setDragOver(false)}
          onDrop={(e) => {
            e.preventDefault();
            setDragOver(false);
            const f = e.dataTransfer.files?.[0];
            if (f) handleFile(f);
          }}
          className={`cursor-pointer p-8 rounded-xl border-2 border-dashed transition ${
            dragOver
              ? "border-accent-500 bg-accent-500/5"
              : "border-ink-800 hover:border-ink-100/30 hover:bg-ink-900/40"
          }`}
        >
          <div className="flex flex-col items-center gap-3 text-center">
            <Upload className="text-ink-100/40" size={32} />
            <div>
              <p className="font-medium">CV'ni buraya bırak veya tıkla</p>
              <p className="text-xs text-ink-100/40 mt-1">PDF, DOCX, TXT, MD — max 10MB</p>
            </div>
          </div>
          <input
            ref={fileRef}
            type="file"
            accept=".pdf,.docx,.txt,.md"
            onChange={(e) => {
              const f = e.target.files?.[0];
              if (f) handleFile(f);
            }}
            className="hidden"
          />
        </div>
      )}

      {uploading && (
        <div className="flex items-center gap-2 text-sm text-ink-100/60">
          <Loader2 className="animate-spin" size={16} /> Yükleniyor…
        </div>
      )}

      {cv && (
        <div className="p-4 rounded-xl border border-ink-800 bg-ink-900/60">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <FileText className="text-accent-400" size={20} />
              <div>
                <p className="font-medium">{cv.file_name}</p>
                <p className="text-xs text-ink-100/40">
                  {(cv.file_size / 1024).toFixed(1)} KB · hash {cv.file_hash.slice(0, 8)}…
                </p>
              </div>
            </div>
            <div className="flex items-center gap-2">
              <StatusBadge status={cv.parse_status} />
              {cv.parse_status !== "done" && (
                <button
                  onClick={handleParse}
                  disabled={parsing}
                  className="px-3 py-1.5 text-xs rounded-lg bg-accent-500 hover:bg-accent-600 text-white inline-flex items-center gap-1.5 disabled:opacity-50"
                >
                  {parsing ? <Loader2 className="animate-spin" size={14} /> : <Sparkles size={14} />}
                  {parsing ? "Claude analiz ediyor…" : "Parse with Claude"}
                </button>
              )}
              <button
                onClick={() => {
                  setCV(null);
                  setParsed(null);
                  setError(null);
                }}
                className="px-2 py-1.5 text-xs rounded-lg border border-ink-800 hover:bg-ink-800"
              >
                Değiştir
              </button>
            </div>
          </div>
          {cv.parse_error && (
            <div className="mt-3 p-2 rounded bg-red-500/10 text-red-400 text-xs">
              Parse hatası: {cv.parse_error}
            </div>
          )}
        </div>
      )}

      {parsed && <ParsedPreview p={parsed} />}

      {error && (
        <div className="p-3 rounded-lg bg-red-500/10 border border-red-500/30 text-red-400 text-sm flex items-start gap-2">
          <XCircle size={16} className="flex-shrink-0 mt-0.5" />
          <span className="break-all">{error}</span>
        </div>
      )}
    </div>
  );
}

function StatusBadge({ status }: { status: CV["parse_status"] }) {
  const map = {
    pending: { c: "bg-yellow-500/10 text-yellow-400 border-yellow-500/30", t: "bekliyor" },
    done:    { c: "bg-green-500/10 text-green-400 border-green-500/30",   t: "parse edildi" },
    failed:  { c: "bg-red-500/10 text-red-400 border-red-500/30",          t: "başarısız" },
  } as const;
  const s = map[status];
  return (
    <span className={`px-2 py-1 text-[10px] uppercase tracking-wider rounded border ${s.c}`}>
      {s.t}
    </span>
  );
}

function ParsedPreview({ p }: { p: ParsedCV }) {
  return (
    <div className="p-4 rounded-xl border border-green-500/20 bg-green-500/5">
      <div className="flex items-center gap-2 mb-3">
        <CheckCircle2 className="text-green-400" size={16} />
        <h3 className="text-sm font-semibold">Claude'un çıkardığı CV</h3>
      </div>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-3 text-sm">
        {p.name && <Field label="Ad" value={p.name} />}
        {p.email && <Field label="Email" value={p.email} />}
        {p.location && <Field label="Lokasyon" value={p.location} />}
        {p.phone && <Field label="Telefon" value={p.phone} />}
      </div>
      {p.summary && (
        <div className="mt-3">
          <Label>Özet</Label>
          <p className="text-sm text-ink-100/80">{p.summary}</p>
        </div>
      )}
      {p.skills && p.skills.length > 0 && (
        <div className="mt-3">
          <Label>Skills ({p.skills.length})</Label>
          <div className="flex flex-wrap gap-1.5 mt-1">
            {p.skills.map((s) => (
              <span key={s} className="px-2 py-0.5 text-xs rounded-md bg-ink-900 border border-ink-800">
                {s}
              </span>
            ))}
          </div>
        </div>
      )}
      {p.experience && p.experience.length > 0 && (
        <div className="mt-3">
          <Label>Deneyim ({p.experience.length})</Label>
          <ul className="text-sm space-y-2 mt-1">
            {p.experience.map((e, i) => (
              <li key={i} className="border-l-2 border-accent-500/40 pl-3">
                <p className="font-medium">
                  {e.role} <span className="text-ink-100/40">— {e.company}</span>
                </p>
                <p className="text-xs text-ink-100/40">
                  {e.start_date} → {e.end_date || "present"}
                  {e.location && ` · ${e.location}`}
                </p>
              </li>
            ))}
          </ul>
        </div>
      )}
      {p.languages && p.languages.length > 0 && (
        <div className="mt-3">
          <Label>Diller</Label>
          <div className="flex flex-wrap gap-1.5 mt-1">
            {p.languages.map((l) => (
              <span key={l.name} className="px-2 py-0.5 text-xs rounded-md bg-ink-900 border border-ink-800">
                {l.name} {l.level && <span className="text-ink-100/40">· {l.level}</span>}
              </span>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function Field({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <Label>{label}</Label>
      <p className="break-all">{value}</p>
    </div>
  );
}

function Label({ children }: { children: React.ReactNode }) {
  return (
    <p className="text-[10px] uppercase tracking-wider text-ink-100/40 mb-1">{children}</p>
  );
}
