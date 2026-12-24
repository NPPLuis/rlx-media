"use server";

import { refresh } from "next/cache";
import { redirect } from "next/navigation";

import { requireAccount } from "@/lib/auth/session";
import { designsRequest, type Design, type DesignSummary } from "@/lib/designs/api";
import { done, failure, sentence, type FormState } from "@/lib/forms";
import type { Page, Result } from "@/lib/http";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { checkCard, pictureKinds, type Card, type PictureKind } from "@/lib/loyalty/card";
import { editorField, toSettings, type Program, type ProgramStatus } from "@/lib/loyalty/program";

const programPath = (brandId: string) => `/brands/${encodeURIComponent(brandId)}/program`;

const CHANGED = "Someone else changed the card in the meantime. Reload the page to get their changes, then make yours again";

/** What a save did. A part of it may be saved when the rest was not. */
export type SaveResult = FormState & {
  /** The version the card has now, 0 while there is none. */
  version: number;
  /** Whether the card itself was saved, without its pictures. */
  card: boolean;
  /** The pictures that were saved. */
  pictures: PictureKind[];
};

/**
 * Saves a card with the pictures that changed since `version`, each under its
 * kind: a PNG, or empty text for one taken away.
 */
export async function saveCard(brandId: string, version: number, card: Card, pictures: FormData): Promise<SaveResult> {
  const nothing = { version, card: false, pictures: [] };
  const { token } = await requireAccount();
  const path = programPath(brandId);
  const current = await loyaltyRequest<Program>(path, { token });
  if (!current.ok && current.error.code !== "program_not_found") return { ...nothing, ...failure(current) };
  const stored = current.ok ? current.data : null;
  if ((stored?.version ?? 0) !== version) return { ...nothing, message: CHANGED };

  const has = (kind: PictureKind) => (pictures.has(kind) ? pictures.get(kind) instanceof File : (stored?.images[kind] ?? false));
  const fields = checkCard(card, { logo: has("logo"), stamp: has("stamp"), empty: has("empty"), background: has("background") });
  if (Object.keys(fields).length > 0) return { ...nothing, fields };

  // The card first: its version says whether someone else was faster, before
  // anything is changed. Until its new pictures follow it is drawn without them.
  const saved = await loyaltyRequest<Program>(path, { method: "PUT", body: toSettings(card, version, stored), token });
  if (!saved.ok) return { ...nothing, ...refused(saved) };
  const result: SaveResult = { version: saved.data.version, card: true, pictures: [] };
  for (const kind of pictureKinds) {
    const picture = pictures.get(kind);
    if (picture === null) continue;
    const query = new URLSearchParams({ version: String(result.version) });
    let body: FormData | undefined;
    if (picture instanceof File) {
      body = new FormData();
      body.set("file", picture, `${kind}.png`);
      if (kind === "background" && card.design) {
        query.set("design_id", card.design.id);
        query.set("design_version", String(card.design.version));
      }
    }
    const put = await loyaltyRequest<Program>(`${path}/images/${kind}?${query}`, { method: body ? "PUT" : "DELETE", body, token });
    if (!put.ok) return { ...result, message: put.error.code === "version_conflict" ? CHANGED : "The card was saved, but not all of its pictures. Save again to finish" };
    result.version = put.data.version;
    result.pictures.push(kind);
  }
  return { ...result, ...done() };
}

/** Why the service did not take a card, at the editor's fields. */
function refused(result: Extract<Result<Program>, { ok: false }>): FormState {
  if (result.error.code === "version_conflict") return { message: CHANGED };
  if (result.status !== 422 || !result.error.fields) return failure(result);
  return { fields: Object.fromEntries(Object.entries(result.error.fields).map(([field, problem]) => [editorField(field), sentence(problem)])) };
}

/** Makes a card available, pauses it or takes it up again. */
export async function setStatus(brandId: string, version: number, status: ProgramStatus): Promise<FormState> {
  const { token } = await requireAccount();
  const path = programPath(brandId);
  const current = await loyaltyRequest<Program>(path, { token });
  if (!current.ok) return failure(current);
  if (current.data.version !== version) return { message: CHANGED };
  const { name, display_name, reward, stamps_required, daily_limit, timezone, locale, style, texts } = current.data;
  const saved = await loyaltyRequest<Program>(path, {
    method: "PUT",
    body: { version, status, name, display_name, reward, stamps_required, daily_limit, timezone, locale, style, texts },
    token,
  });
  if (!saved.ok) return saved.error.code === "version_conflict" ? { message: CHANGED } : failure(saved);
  refresh();
  return done();
}

/** Deletes the brand's card with those of its customers. The page then offers to make another. */
export async function deleteProgram(brandId: string, version: number): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await loyaltyRequest(`${programPath(brandId)}?version=${version}`, { method: "DELETE", token });
  // One that is gone already is what was asked for.
  if (!result.ok && result.error.code !== "program_not_found") return result.error.code === "version_conflict" ? { message: CHANGED } : failure(result);
  refresh();
  return done();
}

/** Deletes a customer's card and goes back to the list. */
export async function deleteCard(brandId: string, code: string): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await loyaltyRequest(`/brands/${encodeURIComponent(brandId)}/cards/${encodeURIComponent(code)}`, { method: "DELETE", token });
  if (!result.ok && result.status !== 404) return failure(result);
  redirect(`/loyalty/${brandId}/customers`);
}

/** The brand's designs, for the background of its card. Null when they could not be read. */
export async function listDesigns(brandId: string): Promise<DesignSummary[] | null> {
  const { token } = await requireAccount();
  const result = await designsRequest<Page<DesignSummary>>(
    `/brands/${encodeURIComponent(brandId)}/designs?sort=-updated_at&per_page=100`,
    { token },
  );
  return result.ok ? result.data.data : null;
}

/** One design of the brand with its document, to draw it. Null when it cannot be opened. */
export async function openDesign(brandId: string, designId: string): Promise<Design | null> {
  const { token } = await requireAccount();
  const result = await designsRequest<Design>(`/designs/${encodeURIComponent(designId)}`, { token });
  return result.ok && result.data.brand_id === brandId ? result.data : null;
}
