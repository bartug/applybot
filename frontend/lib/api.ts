// API client — proxies through Next.js rewrites
// frontend/next.config.ts: /api/* → backend /api/*

const BASE = "";

export type CV = {
  id: number;
  file_name: string;
  file_path: string;
  file_hash: string;
  file_size: number;
  mime_type?: string;
  parsed_json?: ParsedCV;
  parse_status: "pending" | "done" | "failed";
  parse_error?: string;
  created_at: string;
  updated_at: string;
};

export type ParsedCV = {
  name?: string;
  email?: string;
  phone?: string;
  location?: string;
  summary?: string;
  skills?: string[];
  experience?: Array<{
    company: string;
    role: string;
    start_date?: string;
    end_date?: string;
    location?: string;
    description?: string;
    highlights?: string[];
  }>;
  education?: Array<{
    school: string;
    degree?: string;
    field?: string;
    start_date?: string;
    end_date?: string;
  }>;
  languages?: Array<{ name: string; level?: string }>;
  links?: Array<{ type: string; url: string }>;
};

export type Profile = {
  id?: number;
  cv_id?: number | null;
  name: string;
  category: string;
  target_roles: string[];
  locations: string[];
  languages: string[];
  salary_min?: number | null;
  salary_max?: number | null;
  must_have_skills: string[];
  nice_to_have: string[];
  immigration_friendly: boolean;
  contact_email?: string;
  cover_letter_lang: string;
  is_active?: boolean;
};

async function req<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(BASE + path, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...(init?.headers || {}),
    },
  });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(`${res.status} ${res.statusText}: ${text}`);
  }
  return res.json();
}

// ── CV ───────────────────────────────────────────────────────

export async function uploadCV(file: File): Promise<CV> {
  const fd = new FormData();
  fd.append("file", file);
  const res = await fetch(BASE + "/api/v1/cv", { method: "POST", body: fd });
  if (!res.ok) {
    const text = await res.text();
    throw new Error(`${res.status}: ${text}`);
  }
  return res.json();
}

export async function listCV(): Promise<{ items: CV[]; count: number }> {
  return req("/api/v1/cv");
}

export async function getCV(id: number): Promise<CV> {
  return req(`/api/v1/cv/${id}`);
}

export async function parseCV(id: number): Promise<{ id: number; parsed: ParsedCV }> {
  return req(`/api/v1/cv/${id}/parse`, { method: "POST" });
}

export async function deleteCV(id: number): Promise<void> {
  const res = await fetch(BASE + `/api/v1/cv/${id}`, { method: "DELETE" });
  if (!res.ok) throw new Error(`${res.status}`);
}

// ── Profile ──────────────────────────────────────────────────

export async function listCategories(): Promise<Record<string, string>> {
  return req("/api/v1/profile/categories");
}

export async function listProfiles(): Promise<{ items: Profile[]; count: number }> {
  return req("/api/v1/profile");
}

export async function createProfile(p: Profile): Promise<Profile> {
  return req("/api/v1/profile", { method: "POST", body: JSON.stringify(p) });
}

export async function updateProfile(id: number, p: Profile): Promise<Profile> {
  return req(`/api/v1/profile/${id}`, { method: "PUT", body: JSON.stringify(p) });
}

export async function deleteProfile(id: number): Promise<void> {
  const res = await fetch(BASE + `/api/v1/profile/${id}`, { method: "DELETE" });
  if (!res.ok) throw new Error(`${res.status}`);
}

// ── Runs ─────────────────────────────────────────────────────

export type Run = {
  id: number;
  profile_id: number;
  sources: string[];
  status: "pending" | "fetching" | "matching" | "done" | "failed";
  jobs_fetched: number;
  jobs_matched: number;
  error_message?: string;
  started_at?: string;
  completed_at?: string;
  created_at: string;
  updated_at: string;
};

export type Job = {
  id: number;
  run_id: number;
  source: string;
  external_id: string;
  title: string;
  company?: string;
  location?: string;
  remote: boolean;
  salary?: { min?: number; max?: number; currency?: string; period?: string };
  language?: string;
  description?: string;
  url?: string;
  contact_email?: string;
  posted_at?: string;
  keywords?: string[];
  pre_score?: number;
  created_at: string;
};

export type SourceInfo = { name: string; configured: boolean };

export async function listSources(): Promise<SourceInfo[]> {
  return req("/api/v1/runs/sources");
}

export async function startRun(profileId: number, sources: string[]): Promise<Run> {
  return req("/api/v1/runs", {
    method: "POST",
    body: JSON.stringify({ profile_id: profileId, sources }),
  });
}

export async function listRuns(): Promise<{ items: Run[]; count: number }> {
  return req("/api/v1/runs");
}

export async function getRun(id: number): Promise<Run> {
  return req(`/api/v1/runs/${id}`);
}

export async function listRunJobs(
  runId: number,
  opts: { limit?: number; offset?: number; sort?: "score" | "newest" } = {}
): Promise<{ items: Job[]; count: number; total: number; limit: number; offset: number }> {
  const params = new URLSearchParams();
  if (opts.limit) params.set("limit", String(opts.limit));
  if (opts.offset) params.set("offset", String(opts.offset));
  if (opts.sort === "score") params.set("sort", "score");
  const qs = params.toString();
  return req(`/api/v1/runs/${runId}/jobs${qs ? "?" + qs : ""}`);
}
