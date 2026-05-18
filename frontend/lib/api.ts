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

// ── Companies (B4) ───────────────────────────────────────────

export type Company = {
  id: number;
  profile_id: number;
  discovery_run_id?: number;
  name: string;
  domain?: string;
  website?: string;
  country?: string;
  city?: string;
  sector?: string;
  description?: string;
  size_estimate?: "small" | "medium" | "large" | "enterprise" | string;
  relevance_score?: number;
  contact_email?: string;
  linkedin_url?: string;
  careers_url?: string;
  status: "discovered" | "approved" | "contacted" | "rejected";
  notes?: string;
  created_at: string;
  updated_at: string;
};

export type DiscoveryRun = {
  id: number;
  profile_id: number;
  countries: string[];
  sectors: string[];
  target_count: number;
  companies_found: number;
  status: "pending" | "running" | "done" | "failed";
  error_message?: string;
  started_at?: string;
  completed_at?: string;
  created_at: string;
  updated_at: string;
};

export type Outreach = {
  id: number;
  company_id: number;
  cv_id?: number;
  profile_id: number;
  subject?: string;
  cover_letter?: string;
  cover_letter_lang: string;
  status: "draft" | "approved" | "sent" | "failed" | "responded";
  sent_at?: string;
  sent_to_email?: string;
  response_at?: string;
  edited_by_user: boolean;
  error_message?: string;
  created_at: string;
  updated_at: string;
};

export async function listSectors(): Promise<Record<string, string>> {
  return req("/api/v1/companies/sectors");
}

export async function listCountries(): Promise<Record<string, string>> {
  return req("/api/v1/companies/countries");
}

export async function startDiscovery(params: {
  profile_id: number;
  countries: string[];
  sectors: string[];
  target_count: number;
}): Promise<DiscoveryRun> {
  return req("/api/v1/companies/discover", {
    method: "POST",
    body: JSON.stringify(params),
  });
}

export async function listDiscoveries(): Promise<{ items: DiscoveryRun[]; count: number }> {
  return req("/api/v1/companies/discoveries");
}

export async function getDiscovery(id: number): Promise<DiscoveryRun> {
  return req(`/api/v1/companies/discoveries/${id}`);
}

export async function listCompanies(opts: {
  profile_id?: number;
  discovery_run_id?: number;
  status?: string;
  country?: string;
  min_score?: number;
  limit?: number;
  offset?: number;
} = {}): Promise<{ items: Company[]; count: number }> {
  const params = new URLSearchParams();
  Object.entries(opts).forEach(([k, v]) => {
    if (v !== undefined && v !== "") params.set(k, String(v));
  });
  const qs = params.toString();
  return req(`/api/v1/companies${qs ? "?" + qs : ""}`);
}

export async function getCompany(id: number): Promise<Company> {
  return req(`/api/v1/companies/${id}`);
}

export async function patchCompany(
  id: number,
  patch: Partial<Pick<Company, "contact_email" | "linkedin_url" | "careers_url" | "notes" | "status">>
): Promise<Company> {
  return req(`/api/v1/companies/${id}`, {
    method: "PATCH",
    body: JSON.stringify(patch),
  });
}

export async function deleteCompany(id: number): Promise<void> {
  const res = await fetch(`/api/v1/companies/${id}`, { method: "DELETE" });
  if (!res.ok) throw new Error(`${res.status}`);
}

export async function generateOutreach(companyId: number): Promise<Outreach> {
  return req(`/api/v1/companies/${companyId}/outreach/generate`, { method: "POST" });
}

export async function getCompanyOutreach(companyId: number): Promise<Outreach | null> {
  const res = await fetch(`/api/v1/companies/${companyId}/outreach`);
  if (res.status === 204) return null;
  if (!res.ok) throw new Error(`${res.status}`);
  return res.json();
}

export async function updateOutreach(
  id: number,
  patch: Partial<Pick<Outreach, "subject" | "cover_letter" | "status" | "sent_to_email">>
): Promise<Outreach> {
  return req(`/api/v1/outreach/${id}`, {
    method: "PUT",
    body: JSON.stringify(patch),
  });
}
