"use server";

import { refresh } from "next/cache";
import { redirect } from "next/navigation";

import { requireAccount } from "@/lib/auth/session";
import { designsRequest, type Design } from "@/lib/designs/api";
import { failure, text, type FormState } from "@/lib/forms";
import { galleryRequest, type Template, type TemplateDetail } from "@/lib/gallery/api";
import { readTemplateDetails } from "@/lib/gallery/publishing";
import { GALLERY_PATH, copyDocument, isTemplateId, templatePath } from "@/lib/gallery/templates";

const GONE = "This template is no longer in the gallery";

/** Likes the template, or takes the like back. */
export async function setTemplateLike(templateId: string, like: boolean): Promise<FormState> {
  if (!isTemplateId(templateId)) return { message: GONE };
  const { token } = await requireAccount();
  const result = await galleryRequest(`/templates/${templateId}/like`, { method: like ? "PUT" : "DELETE", token });
  if (!result.ok) {
    if (result.error.code === "template_not_found") return { message: GONE };
    return failure(result);
  }
  refresh();
  return { done: Date.now() };
}

/**
 * Copies the template into one of the member's brands as a new design and
 * opens it. The designs service checks that they may add designs to the brand.
 */
export async function copyTemplate(templateId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const brandId = text(form, "brand");
  if (!isTemplateId(templateId)) return { message: GONE };
  if (!isTemplateId(brandId)) return { fields: { brand: "Choose a brand" }, values: { brand: brandId } };

  const { token } = await requireAccount();
  const read = await galleryRequest<TemplateDetail>(`/templates/${templateId}`, { token });
  if (!read.ok) {
    if (read.error.code === "template_not_found") return { message: GONE };
    return failure(read);
  }
  const template = read.data;
  const created = await designsRequest<Design>(`/brands/${encodeURIComponent(brandId)}/designs`, {
    method: "POST",
    body: {
      name: template.title,
      width: template.width,
      height: template.height,
      document: copyDocument(template.document, template.width, template.height, template.brand.id, brandId),
      template_id: template.id,
    },
    token,
  });
  if (!created.ok) {
    const values = { brand: brandId };
    if (created.status === 403 || created.status === 404) {
      return { fields: { brand: "You can no longer add designs to this brand" }, values };
    }
    return { ...failure(created), values };
  }
  redirect(`/design/${brandId}/${created.data.id}`);
}

// Publishing ----------------------------------------------------------------

const detailLabels = { title: "Title", description: "Description", category: "Category", tags: "Tags" };

const DESIGN_GONE = "This design does not exist any more";
const NOT_EDITOR = "Only the brand's owner and editors can publish its designs";
const TOO_LARGE = "The design is too large for the gallery, which takes documents of up to 2 MB";

function detailsInput(form: FormData) {
  return { title: text(form, "title"), description: text(form, "description"), category: text(form, "category"), tags: text(form, "tags") };
}

/** The saved design, read with the member's token, or why it cannot be read. */
async function readDesign(designId: string, token: string): Promise<Design | string> {
  const result = await designsRequest<Design>(`/designs/${encodeURIComponent(designId)}`, { token });
  if (result.ok) return result.data;
  if (result.status === 403 || result.status === 404) return DESIGN_GONE;
  return failure(result).message ?? DESIGN_GONE;
}

/**
 * Publishes the design as it is saved now. The gallery cannot read designs, so
 * the web server reads it and sends its size and document along.
 */
export async function publishDesign(brandId: string, designId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const values = detailsInput(form);
  const read = readTemplateDetails(values);
  if ("fields" in read) return { fields: read.fields, values };
  if (!isTemplateId(designId)) return { message: DESIGN_GONE, values };

  const { token } = await requireAccount();
  const design = await readDesign(designId, token);
  if (typeof design === "string") return { message: design, values };
  if (design.brand_id !== brandId) return { message: DESIGN_GONE, values };

  const result = await galleryRequest<Template>("/templates", {
    method: "POST",
    body: { design_id: design.id, ...read.details, width: design.width, height: design.height, document: design.document },
    token,
  });
  if (!result.ok) {
    if (result.error.code === "already_published") {
      refresh();
      return { message: "This design is already in the gallery", values };
    }
    // The gallery learns about designs from events, so a new one can take a moment to arrive.
    if (result.error.code === "design_not_found") {
      return { message: "The gallery does not know this design yet. Try again in a moment", values };
    }
    if (result.status === 403) return { message: NOT_EDITOR, values };
    if (result.status === 413) return { message: TOO_LARGE, values };
    return { ...failure(result, detailLabels), values };
  }
  redirect(templatePath(result.data.id));
}

/** Changes the title, description, category and tags of a template. */
export async function updateTemplateDetails(templateId: string, _previous: FormState, form: FormData): Promise<FormState> {
  const values = detailsInput(form);
  const read = readTemplateDetails(values);
  if ("fields" in read) return { fields: read.fields, values };
  if (!isTemplateId(templateId)) return { message: GONE, values };

  const { token } = await requireAccount();
  const result = await galleryRequest<Template>(`/templates/${templateId}`, { method: "PATCH", body: read.details, token });
  if (!result.ok) {
    if (result.error.code === "template_not_found") return { message: GONE, values };
    if (result.status === 403) return { message: "You can no longer change this template", values };
    return { ...failure(result, detailLabels), values };
  }
  refresh();
  return { done: Date.now() };
}

/**
 * Replaces the template's size and document with the design as it is saved
 * now. The template is found through the design, so the two always match.
 */
export async function replaceTemplateContent(designId: string): Promise<FormState> {
  if (!isTemplateId(designId)) return { message: DESIGN_GONE };
  const { token } = await requireAccount();
  const found = await galleryRequest<Template>(`/designs/${designId}/template`, { token });
  if (!found.ok) {
    if (found.error.code === "template_not_found") return { message: GONE };
    return failure(found);
  }
  const design = await readDesign(designId, token);
  if (typeof design === "string") return { message: design };

  const result = await galleryRequest<Template>(`/templates/${found.data.id}`, {
    method: "PATCH",
    body: { width: design.width, height: design.height, document: design.document },
    token,
  });
  if (!result.ok) {
    if (result.error.code === "template_not_found") return { message: GONE };
    if (result.status === 403) return { message: "You can no longer change this template" };
    if (result.status === 413) return { message: TOO_LARGE };
    return failure(result);
  }
  refresh();
  return { done: Date.now() };
}

/**
 * Takes the template out of the gallery with its likes. From the template's
 * own page, which no longer exists afterwards, it goes back to the gallery.
 */
export async function unpublishTemplate(templateId: string, from: "gallery" | "design"): Promise<FormState> {
  if (!isTemplateId(templateId)) return { message: GONE };
  const { token } = await requireAccount();
  const result = await galleryRequest(`/templates/${templateId}`, { method: "DELETE", token });
  if (!result.ok && result.error.code !== "template_not_found") {
    if (result.status === 403) return { message: "You can no longer change this template" };
    return failure(result);
  }
  if (from === "gallery") redirect(GALLERY_PATH);
  refresh();
  return { done: Date.now() };
}
