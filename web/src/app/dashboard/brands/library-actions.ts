"use server";

import { refresh } from "next/cache";

import { requireAccount } from "@/lib/auth/session";
import { MAX_RESOURCE_BYTES, brandsRequest, formatBytes } from "@/lib/brands/api";
import {
  MAX_TAGS_PER_FILE,
  ROOT,
  checkFileName,
  checkFolderName,
  checkTag,
  isId,
  normalizeTag,
} from "@/lib/brands/library";
import { done, failure, text, type FormState } from "@/lib/forms";
import type { Result } from "@/lib/http";

// The media library's actions: uploads, files and folders. Every input is
// checked here before the service sees it; the service checks it again.

const brandPath = (id: string) => `/brands/${encodeURIComponent(id)}`;
const resourcePath = (id: string, resourceId: string) => `${brandPath(id)}/resources/${encodeURIComponent(resourceId)}`;
const folderPath = (id: string, folderId: string) => `${brandPath(id)}/folders/${encodeURIComponent(folderId)}`;

async function token() {
  return (await requireAccount()).token;
}

/** Messages for the library's conflicts and missing things, which are not field errors from a 422. */
const messages: Record<string, string> = {
  folder_not_found: "That folder no longer exists. Reload the page",
  resource_not_found: "This file no longer exists. Reload the page",
  folder_cycle: "A folder cannot move into itself or a folder inside it",
  folder_not_empty: "Only an empty folder can be deleted. Move or delete what is inside it first",
  too_many_tags: `A file can have at most ${MAX_TAGS_PER_FILE} tags`,
};

function libraryFailure(result: Extract<Result<unknown>, { ok: false }>, labels: Record<string, string> = {}): FormState {
  const message = messages[result.error.code];
  if (message) return { message };
  if (result.error.code === "folder_exists") return { fields: { name: "There is already a folder with this name here" } };
  return failure(result, labels);
}

/** The folder a move form chose: null for the top of the library, undefined when the value is not valid. */
function destination(form: FormData) {
  const value = text(form, "folder");
  if (value === ROOT) return null;
  return isId(value) ? value : undefined;
}

export async function uploadResource(id: string, folderId: string | null, _previous: FormState, form: FormData): Promise<FormState> {
  const value = form.get("file");
  const upload = value instanceof File && value.size > 0 ? value : null;
  if (!upload) return { fields: { file: "Choose a file" } };
  if (upload.size > MAX_RESOURCE_BYTES) {
    return { fields: { file: `Files can be at most ${formatBytes(MAX_RESOURCE_BYTES)}` } };
  }
  if (folderId !== null && !isId(folderId)) return { message: messages.folder_not_found };

  const body = new FormData();
  body.set("file", upload, upload.name);
  const query = folderId ? `?folder_id=${encodeURIComponent(folderId)}` : "";
  const result = await brandsRequest(`${brandPath(id)}/resources${query}`, { method: "POST", body, token: await token() });
  if (!result.ok) {
    if (result.status === 413) return { fields: { file: `Files can be at most ${formatBytes(MAX_RESOURCE_BYTES)}` } };
    return libraryFailure(result, { file: "File" });
  }
  refresh();
  return done();
}

export async function deleteResource(id: string, resourceId: string): Promise<FormState> {
  const result = await brandsRequest(resourcePath(id, resourceId), { method: "DELETE", token: await token() });
  if (!result.ok && result.status !== 404) return failure(result);
  refresh();
  return done();
}

export async function renameResource(id: string, resourceId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const name = text(form, "name").trim();
  const problem = checkFileName(name);
  if (problem) return { fields: { name: problem }, values: { name } };

  const result = await brandsRequest(resourcePath(id, resourceId), { method: "PATCH", body: { name }, token: await token() });
  if (!result.ok) return { ...libraryFailure(result, { name: "Name" }), values: { name } };
  refresh();
  return done();
}

export async function moveResource(id: string, resourceId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const folder = destination(form);
  if (folder === undefined) return { fields: { folder: "Choose a folder" } };

  const result = await brandsRequest(resourcePath(id, resourceId), {
    method: "PATCH",
    body: { folder_id: folder },
    token: await token(),
  });
  if (!result.ok) return libraryFailure(result, { folder_id: "Folder" });
  refresh();
  return done();
}

export async function addTag(id: string, resourceId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const raw = text(form, "tag");
  const problem = checkTag(raw);
  const tag = normalizeTag(raw);
  if (problem || !tag) return { fields: { tag: problem ?? "Enter a tag" }, values: { tag: raw } };

  const result = await brandsRequest(`${resourcePath(id, resourceId)}/tags`, {
    method: "POST",
    body: { name: tag },
    token: await token(),
  });
  if (!result.ok) {
    const state = libraryFailure(result, { name: "Tag" });
    return { ...state, fields: state.fields?.name ? { tag: state.fields.name } : undefined, values: { tag: raw } };
  }
  refresh();
  return done();
}

export async function removeTag(id: string, resourceId: string, tag: string): Promise<FormState> {
  const normalized = normalizeTag(tag);
  if (!normalized) return { message: "This is not a valid tag" };
  const result = await brandsRequest(`${resourcePath(id, resourceId)}/tags/${encodeURIComponent(normalized)}`, {
    method: "DELETE",
    token: await token(),
  });
  // A tag someone else removed a moment ago is already gone, which is what was asked.
  if (!result.ok && result.error.code !== "tag_not_found") return libraryFailure(result);
  refresh();
  return done();
}

export async function createFolder(id: string, parentId: string | null, _previous: FormState, form: FormData): Promise<FormState> {
  const name = text(form, "name").trim();
  const problem = checkFolderName(name);
  if (problem) return { fields: { name: problem }, values: { name } };
  if (parentId !== null && !isId(parentId)) return { message: messages.folder_not_found, values: { name } };

  const result = await brandsRequest(`${brandPath(id)}/folders`, {
    method: "POST",
    body: { name, parent_id: parentId },
    token: await token(),
  });
  if (!result.ok) return { ...libraryFailure(result, { name: "Name" }), values: { name } };
  refresh();
  return done();
}

export async function renameFolder(id: string, folderId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const name = text(form, "name").trim();
  const problem = checkFolderName(name);
  if (problem) return { fields: { name: problem }, values: { name } };

  const result = await brandsRequest(folderPath(id, folderId), { method: "PATCH", body: { name }, token: await token() });
  if (!result.ok) return { ...libraryFailure(result, { name: "Name" }), values: { name } };
  refresh();
  return done();
}

export async function moveFolder(id: string, folderId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const parent = destination(form);
  if (parent === undefined) return { fields: { folder: "Choose a folder" } };
  if (parent === folderId) return { message: messages.folder_cycle };

  const result = await brandsRequest(folderPath(id, folderId), {
    method: "PATCH",
    body: { parent_id: parent },
    token: await token(),
  });
  if (!result.ok) {
    // A name taken in the destination is about the move, not a name field.
    if (result.error.code === "folder_exists") return { message: "The destination already has a folder with this name" };
    return libraryFailure(result, { parent_id: "Folder" });
  }
  refresh();
  return done();
}

export async function deleteFolder(id: string, folderId: string): Promise<FormState> {
  const result = await brandsRequest(folderPath(id, folderId), { method: "DELETE", token: await token() });
  if (!result.ok && result.error.code !== "folder_not_found") return libraryFailure(result);
  refresh();
  return done();
}
