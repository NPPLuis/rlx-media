"use server";

import { refresh } from "next/cache";

import { aiFile, aiRequest, AI_SERVICE_URL, type Capabilities, type Job, type JobKind } from "@/lib/ai/api";
import { checkJob, kindNames, kinds, MAX_SAVE_BYTES, resultFileName } from "@/lib/ai/jobs";
import { readImages, readSources } from "@/lib/ai/sources";
import { requireAccount } from "@/lib/auth/session";
import { brandsFile, brandsRequest, formatBytes, type Resource } from "@/lib/brands/api";
import { failure, sentence, text, UNREACHABLE, type FormState } from "@/lib/forms";
import type { Result } from "@/lib/http";

// The AI service cannot read the brands service's files, so the web server
// carries them: the file a subtitle job transcribes from brands to AI, and
// the image a cutout job removes the background of, and every finished result
// back to the brand's files.

const jobPath = (id: string) => `/jobs/${encodeURIComponent(id)}`;

const messages: Record<string, string> = {
  not_configured: "This kind of generation is not configured on this server",
  job_not_found: "This job does not exist any more",
  job_not_done: "This job has not finished yet",
  job_not_waiting: "This job is not waiting for its file any more",
  brand_not_found: "This brand does not exist any more",
  forbidden: "Only the brand's owner and editors can generate for it",
};

const labels: Record<string, string> = {
  prompt: "The prompt",
  size: "The size",
  orientation: "The orientation",
  seconds: "The length",
  voice: "The voice",
  format: "The format",
  language: "The language",
  source: "The file",
};

function jobFailure(result: Extract<Result<unknown>, { ok: false }>): string {
  return messages[result.error.code] ?? failure(result).message ?? UNREACHABLE;
}

/**
 * Starts a generation job from one of the Generate page's forms. A subtitle or
 * cutout job also gets its file, streamed from the brand; when that fails, the
 * job is deleted again.
 */
export async function startJob(brandId: string, kind: JobKind, _prev: FormState, form: FormData): Promise<FormState> {
  if (!kinds.includes(kind)) return { message: "Pick what to generate" };
  const values: Record<string, string> = {};
  for (const key of ["prompt", "size", "orientation", "seconds", "voice", "format", "language", "source"]) {
    values[key] = text(form, key);
  }

  const { token } = await requireAccount();
  let voices: string[] = [];
  if (kind === "voice") {
    const caps = await aiRequest<Capabilities>("/capabilities", { token });
    if (!caps.ok) return { message: UNREACHABLE, values };
    voices = caps.data.kinds.find((k) => k.kind === "voice")?.voices ?? [];
  }
  const checked = checkJob(kind, values, voices);
  if (!checked.ok) return { fields: checked.fields, values };
  const body: Record<string, unknown> = { ...checked.request.body };

  let source: Resource | undefined;
  if (kind === "subtitles") {
    const sources = await readSources(brandId, token);
    if (!sources) return { message: UNREACHABLE, values };
    source = sources.find((r) => r.id === checked.request.sourceId);
    if (!source) return { fields: { source: "This file is not in the brand any more, or it has no sound" }, values };
    body.source = { resource_id: source.id, name: source.name, size_bytes: source.size_bytes };
  }
  if (kind === "cutout") {
    const images = await readImages(brandId, token);
    if (!images) return { message: UNREACHABLE, values };
    source = images.find((r) => r.id === checked.request.sourceId);
    if (!source) return { fields: { source: "This image is not in the brand any more, or it cannot be cut out" }, values };
    body.source = { resource_id: source.id, name: source.name, size_bytes: source.size_bytes };
  }

  const created = await aiRequest<Job>(`/brands/${encodeURIComponent(brandId)}/jobs`, { method: "POST", body, token });
  if (!created.ok) {
    if (created.status === 422 && created.error.fields) return { ...failure(created, labels), values };
    return { message: jobFailure(created), values };
  }

  if (source) {
    const problem = await handOver(brandId, created.data.id, source.id, token);
    if (problem) {
      await aiRequest(jobPath(created.data.id), { method: "DELETE", token });
      refresh();
      return { message: problem, values };
    }
  }
  refresh();
  return { done: Date.now() };
}

/** Streams the file a subtitle or cutout job works on from the brands service to the AI service. Returns the problem, if any. */
async function handOver(brandId: string, jobId: string, resourceId: string, token: string): Promise<string | undefined> {
  const file = await brandsFile(`/brands/${encodeURIComponent(brandId)}/resources/${encodeURIComponent(resourceId)}/file`, token);
  if (!file) return UNREACHABLE;
  if (!file.ok || !file.body) return file.status === 404 ? "The file was deleted from the brand. Pick another one" : UNREACHABLE;
  let response: Response;
  try {
    response = await fetch(`${AI_SERVICE_URL}${jobPath(jobId)}/source`, {
      method: "PUT",
      cache: "no-store",
      headers: { Authorization: `Bearer ${token}`, "Content-Type": "application/octet-stream" },
      body: file.body,
      // Node's fetch sends a stream only in half-duplex mode.
      duplex: "half",
    } as RequestInit & { duplex: "half" });
  } catch {
    return UNREACHABLE;
  }
  if (response.ok) return undefined;
  if (response.status === 422) return "The file changed in the brand while it was handed over. Try again";
  const payload = (await response.json().catch(() => null)) as { error?: { code: string } } | null;
  const code = payload?.error?.code;
  return (code && messages[code]) || UNREACHABLE;
}

/**
 * Saves a finished result to the brand's files: reads it from the AI service,
 * uploads it to the brands service and records the new file on the job. When
 * someone else saved it first, the extra copy is deleted.
 */
export async function saveJob(brandId: string, jobId: string): Promise<FormState> {
  const { token } = await requireAccount();
  const read = await aiRequest<Job>(jobPath(jobId), { token });
  if (!read.ok) return { message: jobFailure(read) };
  const job = read.data;
  if (job.brand_id !== brandId) return { message: messages.job_not_found };
  if (job.resource_id) {
    refresh();
    return { message: "This result is already in the brand's files" };
  }
  if (job.status !== "done") return { message: messages.job_not_done };
  const tooLarge = `The result is larger than the ${formatBytes(MAX_SAVE_BYTES)} the brand's files take. Download it instead`;
  if (job.size_bytes !== null && job.size_bytes > MAX_SAVE_BYTES) return { message: tooLarge };

  const file = await aiFile(`${jobPath(job.id)}/file`, token);
  if (!file || !file.ok) return { message: file?.status === 409 ? messages.job_not_done : UNREACHABLE };
  // The brands service takes multipart uploads, so the result is read whole (at most 100 MB).
  const blob = await file.blob().catch(() => null);
  if (!blob) return { message: UNREACHABLE };

  const body = new FormData();
  body.set("file", new Blob([blob], { type: job.content_type ?? "application/octet-stream" }), resultFileName(job));
  const uploaded = await brandsRequest<Resource>(`/brands/${encodeURIComponent(brandId)}/resources`, { method: "POST", body, token });
  if (!uploaded.ok) {
    if (uploaded.status === 403) return { message: "Only the brand's owner and editors can add files to it" };
    if (uploaded.status === 413) return { message: tooLarge };
    if (uploaded.status === 422) {
      const detail = uploaded.error.fields ? Object.values(uploaded.error.fields)[0] : undefined;
      return { message: `The brand's files did not take the ${kindNames[job.kind].toLowerCase()}${detail ? `: ${detail}` : ""}` };
    }
    return failure(uploaded);
  }

  const recorded = await aiRequest(`${jobPath(job.id)}/resource`, { method: "PUT", body: { resource_id: uploaded.data.id }, token });
  if (!recorded.ok) {
    // The file is only useful together with the record; without it, it would be a stray copy.
    await brandsRequest(`/brands/${encodeURIComponent(brandId)}/resources/${encodeURIComponent(uploaded.data.id)}`, { method: "DELETE", token });
    refresh();
    if (recorded.error.code === "already_saved") return { message: "This result is already in the brand's files" };
    return { message: jobFailure(recorded) };
  }
  refresh();
  return { done: Date.now() };
}

/** Deletes a job and its result. A job still running is abandoned. */
export async function deleteJob(jobId: string): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await aiRequest(jobPath(jobId), { method: "DELETE", token });
  if (!result.ok && result.status !== 404) return { message: sentence(jobFailure(result)) };
  refresh();
  return { done: Date.now() };
}
