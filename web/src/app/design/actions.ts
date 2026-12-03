"use server";

import { redirect } from "next/navigation";

import { requireAccount } from "@/lib/auth/session";
import { brandsRequest, type Resource } from "@/lib/brands/api";
import { MAX_ARTBOARD, designsRequest, type Design } from "@/lib/designs/api";
import { formats } from "@/lib/design/formats";
import { refitScene } from "@/lib/design/resize";
import { readDocument, toDocument } from "@/lib/design/scene";
import { failure, text, type FormState } from "@/lib/forms";
import type { Page } from "@/lib/http";

const labels = { name: "Name", width: "Width", height: "Height" };

function size(value: string) {
  const n = Number(value);
  return Number.isInteger(n) && n >= 1 && n <= MAX_ARTBOARD ? n : null;
}

export async function createDesign(brandId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const name = text(form, "name").trim();
  const width = size(text(form, "width"));
  const height = size(text(form, "height"));
  const values = { name, width: text(form, "width"), height: text(form, "height") };

  const fields: Record<string, string> = {};
  if (!name) fields.name = "Enter a name";
  else if (name.length > 100) fields.name = "Name must be at most 100 characters";
  if (!width) fields.width = `Width must be a whole number from 1 to ${MAX_ARTBOARD}`;
  if (!height) fields.height = `Height must be a whole number from 1 to ${MAX_ARTBOARD}`;
  if (Object.keys(fields).length > 0) return { fields, values };

  const { token } = await requireAccount();
  const result = await designsRequest<Design>(`/brands/${encodeURIComponent(brandId)}/designs`, {
    method: "POST",
    body: { name, width, height, document: { version: 1, background: "#ffffff", nodes: [] } },
    token,
  });
  if (!result.ok) return { ...failure(result, labels), values };
  redirect(`/design/${brandId}/${result.data.id}`);
}

/** Copies a design at another format, with its layers refitted, and opens the copy. */
export async function copyDesignAtSize(brandId: string, designId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const values = { format: text(form, "format"), name: text(form, "name") };
  const format = formats.find((f) => f.id === values.format);
  const name = values.name.trim();
  const fields: Record<string, string> = {};
  if (!format) fields.format = "Choose a format";
  if (!name) fields.name = "Enter a name";
  else if (name.length > 100) fields.name = "Name must be at most 100 characters";
  if (!format || Object.keys(fields).length > 0) return { fields, values };

  const { token } = await requireAccount();
  const source = await designsRequest<Design>(`/designs/${encodeURIComponent(designId)}`, { token });
  if (!source.ok) return { ...failure(source), values };
  const design = source.data;
  if (design.brand_id !== brandId) return { message: "The design is not in this brand", values };
  if (design.width === format.width && design.height === format.height) {
    return { fields: { format: "The design already has this size" }, values };
  }

  const scene = refitScene(readDocument(design.document, design.width, design.height), format.width, format.height);
  const result = await designsRequest<Design>(`/brands/${encodeURIComponent(brandId)}/designs`, {
    method: "POST",
    body: { name, width: scene.width, height: scene.height, document: toDocument(scene) },
    token,
  });
  if (!result.ok) return { ...failure(result, labels), values };
  redirect(`/design/${brandId}/${result.data.id}`);
}

export type SaveResult =
  | { ok: true; version: number }
  | { ok: false; reason: "conflict" | "forbidden" | "invalid" | "unreachable"; message: string };

/** Saves the editor's state. `version` is the one the editor last loaded or saved. */
export async function saveDesign(
  designId: string,
  version: number,
  change: { name?: string; width?: number; height?: number; document?: Record<string, unknown> },
): Promise<SaveResult> {
  const { token } = await requireAccount();
  const result = await designsRequest<Design>(`/designs/${encodeURIComponent(designId)}`, {
    method: "PATCH",
    body: { version, ...change },
    token,
  });
  if (result.ok) return { ok: true, version: result.data.version };
  if (result.status === 409) {
    return { ok: false, reason: "conflict", message: "Someone else changed this design. Reload to see their version" };
  }
  if (result.status === 403 || result.status === 404) {
    return { ok: false, reason: "forbidden", message: "You can no longer change this design" };
  }
  if (result.status === 422) return { ok: false, reason: "invalid", message: "The design could not be saved as it is" };
  return { ok: false, reason: "unreachable", message: "Not saved. We could not reach the server, retrying" };
}

export async function deleteDesign(brandId: string, designId: string): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await designsRequest(`/designs/${encodeURIComponent(designId)}`, { method: "DELETE", token });
  if (!result.ok && result.status !== 404) return failure(result);
  redirect(`/design/${brandId}`);
}

export type BrandImage = { id: string; name: string; contentType: string };

/** The brand's image files, for the image picker. */
export async function listBrandImages(brandId: string): Promise<BrandImage[] | null> {
  const { token } = await requireAccount();
  const images: BrandImage[] = [];
  for (let page = 1; page <= 10; page++) {
    const result = await brandsRequest<Page<Resource>>(
      `/brands/${encodeURIComponent(brandId)}/resources?sort=-created_at&page=${page}&per_page=100`,
      { token },
    );
    if (!result.ok) return null;
    for (const r of result.data.data) {
      if (r.content_type.startsWith("image/")) images.push({ id: r.id, name: r.name, contentType: r.content_type });
    }
    if (page * 100 >= result.data.meta.total) break;
  }
  return images;
}

/**
 * Brings back a version of the design and opens the editor on it. `seen` is
 * the design version the history page was drawn from, so a save made since
 * is not overwritten unseen.
 */
export async function restoreDesignVersion(brandId: string, designId: string, versionId: string, seen: number): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await designsRequest<Design>(
    `/designs/${encodeURIComponent(designId)}/versions/${encodeURIComponent(versionId)}/restore`,
    { method: "POST", body: { version: seen }, token },
  );
  if (!result.ok) {
    if (result.status === 409) return { message: "The design was saved since this page opened. Reload the page to see the newest versions" };
    if (result.error.code === "version_not_found") return { message: "This version is no longer in the history" };
    if (result.status === 403) return { message: "Only the brand's owner and editors restore versions" };
    if (result.status === 404) return { message: "The design no longer exists" };
    return failure(result);
  }
  redirect(`/design/${brandId}/${designId}`);
}
