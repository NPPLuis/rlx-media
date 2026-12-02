"use server";

import { refresh } from "next/cache";

import { requireAccount } from "@/lib/auth/session";
import { brandsFile, brandsRequest, formatBytes, type Resource } from "@/lib/brands/api";
import { failure, sentence, UNREACHABLE, type FormState } from "@/lib/forms";
import type { Result } from "@/lib/http";
import { videoFile, videoRequest, VIDEO_SERVICE_URL, type ExportDetail } from "@/lib/video/api";
import { exportFileName, MAX_SAVE_BYTES } from "@/lib/video/exports";

// The video service cannot read the brands service's files, so the web server
// carries them: the sources of an export from brands to video, and the
// rendered video back to the brand's files.

const exportPath = (id: string) => `/exports/${encodeURIComponent(id)}`;

const messages: Record<string, string> = {
  version_conflict: "The video changed while it was being exported. Try again",
  export_in_progress: "An export of this video is still running. Wait for it to finish or cancel it",
  export_not_found: "This export does not exist any more",
  export_not_waiting: "This export is not waiting for files any more",
  export_not_done: "This export has not finished yet",
  project_not_found: "This video does not exist any more",
  forbidden: "Only the brand's owner and editors can export its videos",
};

function exportFailure(result: Extract<Result<unknown>, { ok: false }>): string {
  const known = messages[result.error.code];
  if (known) return known;
  if (result.status === 422) {
    const detail = result.error.fields ? Object.values(result.error.fields)[0] : undefined;
    return detail ? `The video cannot be exported as it is: ${detail}` : sentence(result.error.message);
  }
  return failure(result).message ?? UNREACHABLE;
}

export type StartResult = { ok: true; id: string } | { ok: false; message: string };

/**
 * Starts an export of the saved project and hands over every file it uses.
 * `version` is the one the editor saved last, so what is exported is what the
 * editor shows. When a file cannot be handed over, the export is deleted.
 */
export async function startExport(brandId: string, projectId: string, version: number): Promise<StartResult> {
  if (!Number.isInteger(version) || version < 1) return { ok: false, message: messages.version_conflict };
  const { token } = await requireAccount();
  const created = await videoRequest<ExportDetail>(`/projects/${encodeURIComponent(projectId)}/exports`, {
    method: "POST",
    body: { version },
    token,
  });
  if (!created.ok) return { ok: false, message: exportFailure(created) };
  const exp = created.data;
  if (exp.brand_id !== brandId) return { ok: false, message: messages.project_not_found };

  for (const source of exp.sources) {
    if (source.received) continue;
    const problem = await handOver(brandId, exp.id, source.resource_id, token);
    if (problem) {
      await videoRequest(exportPath(exp.id), { method: "DELETE", token });
      return { ok: false, message: problem };
    }
  }
  return { ok: true, id: exp.id };
}

/** Streams one file from the brands service into the export. Returns the problem, if any. */
async function handOver(brandId: string, exportId: string, resourceId: string, token: string): Promise<string | undefined> {
  const file = await brandsFile(`/brands/${encodeURIComponent(brandId)}/resources/${encodeURIComponent(resourceId)}/file`, token);
  if (!file) return UNREACHABLE;
  if (!file.ok || !file.body) {
    return file.status === 404 ? "A file the video uses was deleted from the brand. Remove its clips and try again" : UNREACHABLE;
  }
  let response: Response;
  try {
    response = await fetch(`${VIDEO_SERVICE_URL}${exportPath(exportId)}/sources/${encodeURIComponent(resourceId)}`, {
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
  const payload = (await response.json().catch(() => null)) as { error?: { code: string; message: string } } | null;
  if (response.status === 422) return "A file the video uses changed in the brand. Try again";
  const code = payload?.error?.code;
  return (code && messages[code]) || UNREACHABLE;
}

/**
 * Saves a finished export to the brand's files: reads the video from the
 * video service, uploads it to the brands service and records the new file on
 * the export. When someone else saved it first, the extra copy is deleted.
 */
export async function saveExport(brandId: string, exportId: string): Promise<FormState> {
  const { token } = await requireAccount();
  const read = await videoRequest<ExportDetail>(exportPath(exportId), { token });
  if (!read.ok) return { message: exportFailure(read) };
  const exp = read.data;
  if (exp.brand_id !== brandId) return { message: messages.export_not_found };
  if (exp.resource_id) {
    refresh();
    return { message: "This export is already in the brand's files" };
  }
  if (exp.status !== "done") return { message: messages.export_not_done };
  if (exp.size_bytes !== null && exp.size_bytes > MAX_SAVE_BYTES) {
    return { message: `The video is larger than the ${formatBytes(MAX_SAVE_BYTES)} the brand's files take. Download it instead` };
  }

  const file = await videoFile(`${exportPath(exp.id)}/file`, token);
  if (!file || !file.ok) return { message: file?.status === 409 ? messages.export_not_done : UNREACHABLE };
  // The brands service takes multipart uploads, so the video is read whole (at most 100 MB).
  const video = await file.blob().catch(() => null);
  if (!video) return { message: UNREACHABLE };

  const body = new FormData();
  body.set("file", new Blob([video], { type: "video/mp4" }), exportFileName(exp.name));
  const uploaded = await brandsRequest<Resource>(`/brands/${encodeURIComponent(brandId)}/resources`, { method: "POST", body, token });
  if (!uploaded.ok) {
    if (uploaded.status === 403) return { message: "Only the brand's owner and editors can add files to it" };
    if (uploaded.status === 413) return { message: `The video is larger than the ${formatBytes(MAX_SAVE_BYTES)} the brand's files take. Download it instead` };
    return failure(uploaded);
  }

  const recorded = await videoRequest(`${exportPath(exp.id)}/resource`, { method: "PUT", body: { resource_id: uploaded.data.id }, token });
  if (!recorded.ok) {
    // The file is only useful together with the record; without it, it would be a stray copy.
    await brandsRequest(`/brands/${encodeURIComponent(brandId)}/resources/${encodeURIComponent(uploaded.data.id)}`, { method: "DELETE", token });
    refresh();
    if (recorded.error.code === "already_saved") return { message: "This export is already in the brand's files" };
    return { message: exportFailure(recorded) };
  }
  refresh();
  return { done: Date.now() };
}

/** Deletes an export, which stops it when it is still rendering. */
export async function deleteExport(exportId: string): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await videoRequest(exportPath(exportId), { method: "DELETE", token });
  if (!result.ok && result.status !== 404) return { message: exportFailure(result) };
  refresh();
  return { done: Date.now() };
}
