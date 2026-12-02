"use server";

import { redirect } from "next/navigation";

import { requireAccount } from "@/lib/auth/session";
import { failure, text, type FormState } from "@/lib/forms";
import { readMedia, videoRequest, type Media, type Project } from "@/lib/video/api";
import { checkFrame, checkProject } from "@/lib/video/projects";

const labels = { name: "Name", width: "Width", height: "Height", fps: "Frame rate" };

export async function createProject(brandId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const input = { name: text(form, "name"), width: text(form, "width"), height: text(form, "height"), fps: text(form, "fps") };
  const checked = checkProject(input);
  if ("fields" in checked) return { fields: checked.fields, values: input };

  const { token } = await requireAccount();
  const result = await videoRequest<Project>(`/brands/${encodeURIComponent(brandId)}/projects`, {
    method: "POST",
    body: { ...checked.values, document: { tracks: [] } },
    token,
  });
  if (!result.ok) return { ...failure(result, labels), values: input };
  redirect(`/video/${brandId}/${result.data.id}`);
}

export type SaveResult =
  | { ok: true; version: number; duration: number }
  | { ok: false; reason: "conflict" | "forbidden" | "invalid" | "unreachable"; message: string; fields?: Record<string, string> };

/** Saves the editor's state. `version` is the one the editor last loaded or saved. */
export async function saveProject(
  projectId: string,
  version: number,
  change: { name?: string; document?: Record<string, unknown>; width?: number; height?: number; fps?: number },
): Promise<SaveResult> {
  if (change.width !== undefined || change.height !== undefined || change.fps !== undefined) {
    const frame = checkFrame({ width: String(change.width), height: String(change.height), fps: String(change.fps) });
    if ("fields" in frame) return { ok: false, reason: "invalid", message: "The frame could not be saved as it is", fields: frame.fields };
  }
  const { token } = await requireAccount();
  const result = await videoRequest<Project>(`/projects/${encodeURIComponent(projectId)}`, {
    method: "PATCH",
    body: { version, ...change },
    token,
  });
  if (result.ok) return { ok: true, version: result.data.version, duration: result.data.duration };
  if (result.status === 409) {
    return { ok: false, reason: "conflict", message: "Someone else changed this project. Reload to see their version" };
  }
  if (result.status === 403 || result.status === 404) {
    return { ok: false, reason: "forbidden", message: "You can no longer change this project" };
  }
  if (result.status === 422) {
    return { ok: false, reason: "invalid", message: "The timeline could not be saved as it is", fields: result.error.fields };
  }
  return { ok: false, reason: "unreachable", message: "Not saved. We could not reach the server, retrying" };
}

export async function deleteProject(brandId: string, projectId: string): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await videoRequest(`/projects/${encodeURIComponent(projectId)}`, { method: "DELETE", token });
  if (!result.ok && result.status !== 404) return failure(result);
  redirect(`/video/${brandId}`);
}

/** The brand's files a timeline can use, newest first. Null when the service cannot be reached. */
export async function listMedia(brandId: string): Promise<Media[] | null> {
  const { token } = await requireAccount();
  return readMedia(brandId, token);
}
