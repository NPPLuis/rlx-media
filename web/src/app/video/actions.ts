"use server";

import { redirect } from "next/navigation";

import { requireAccount } from "@/lib/auth/session";
import { failure, text, type FormState } from "@/lib/forms";
import { readMedia, videoRequest, type Media, type Project } from "@/lib/video/api";
import { checkFrame, checkProject, videoFormats } from "@/lib/video/projects";
import { refitTimeline } from "@/lib/video/resize";
import { readTimeline } from "@/lib/video/timeline";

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

/** Copies a project at another format, with its texts refitted, and opens the copy. */
export async function copyProjectAtSize(brandId: string, projectId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const values = { format: text(form, "format"), name: text(form, "name") };
  const format = videoFormats.find((f) => f.id === values.format);
  const name = values.name.trim();
  const fields: Record<string, string> = {};
  if (!format) fields.format = "Choose a format";
  if (!name) fields.name = "Enter a name";
  else if (name.length > 100) fields.name = "Name must be at most 100 characters";
  if (!format || Object.keys(fields).length > 0) return { fields, values };

  const { token } = await requireAccount();
  const source = await videoRequest<Project>(`/projects/${encodeURIComponent(projectId)}`, { token });
  if (!source.ok) return { ...failure(source), values };
  const project = source.data;
  if (project.brand_id !== brandId) return { message: "The video is not in this brand", values };
  if (project.width === format.width && project.height === format.height) {
    return { fields: { format: "The video already has this size" }, values };
  }

  const document = refitTimeline(readTimeline(project.document), project, format);
  const result = await videoRequest<Project>(`/brands/${encodeURIComponent(brandId)}/projects`, {
    method: "POST",
    body: { name, width: format.width, height: format.height, fps: project.fps, document },
    token,
  });
  if (!result.ok) {
    // The copy's clips are checked against the brand's files again, so a file deleted since fails it.
    if (result.status === 422 && Object.keys(result.error.fields ?? {}).some((k) => k.startsWith("document"))) {
      return { message: "The video uses files that are no longer in the brand's library. Remove them in the editor first", values };
    }
    return { ...failure(result, labels), values };
  }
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

/**
 * Brings back a version of the project and opens the editor on it. `seen` is
 * the project version the history page was drawn from, so a save made since
 * is not overwritten unseen.
 */
export async function restoreProjectVersion(brandId: string, projectId: string, versionId: string, seen: number): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await videoRequest<Project>(
    `/projects/${encodeURIComponent(projectId)}/versions/${encodeURIComponent(versionId)}/restore`,
    { method: "POST", body: { version: seen }, token },
  );
  if (!result.ok) {
    if (result.status === 409) return { message: "The video was saved since this page opened. Reload the page to see the newest versions" };
    if (result.error.code === "version_not_found") return { message: "This version is no longer in the history" };
    if (result.status === 403) return { message: "Only the brand's owner and editors restore versions" };
    if (result.status === 404) return { message: "The video no longer exists" };
    // The version's clips are checked against the brand's files again, so a file deleted since refuses it.
    if (result.status === 422 && Object.keys(result.error.fields ?? {}).some((k) => k.startsWith("document"))) {
      return { message: "This version uses files that are no longer in the brand's library, so it cannot be restored" };
    }
    return failure(result);
  }
  redirect(`/video/${brandId}/${projectId}`);
}
