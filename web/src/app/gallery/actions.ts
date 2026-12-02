"use server";

import { refresh } from "next/cache";
import { redirect } from "next/navigation";

import { requireAccount } from "@/lib/auth/session";
import { designsRequest, type Design } from "@/lib/designs/api";
import { failure, text, type FormState } from "@/lib/forms";
import { galleryRequest, type TemplateDetail } from "@/lib/gallery/api";
import { copyDocument, isTemplateId } from "@/lib/gallery/templates";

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
