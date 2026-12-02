// Client for the gallery service. Used only on the web server. Reading the
// gallery needs no token, so pages that visitors see call it without one.

import { serviceRequest, type RequestOptions, type Result } from "@/lib/http";

import type { Category, TemplateType } from "./templates";

export const GALLERY_SERVICE_URL = process.env.GALLERY_SERVICE_URL ?? "http://localhost:8084";

export type Template = {
  id: string;
  type: TemplateType;
  category: Category;
  title: string;
  description: string;
  /** Lowercase. */
  tags: string[];
  width: number;
  height: number;
  likes_count: number;
  copies_count: number;
  /** The name can be empty for a moment after the brand is created. */
  brand: { id: string; name: string; colors: { name: string; hex: string }[] };
  author: { id: string; name: string; avatar_url: string };
  liked: boolean;
  can_edit: boolean;
  /** Only for those who may change the template, while the design exists. */
  design_id?: string;
  published_at: string;
  updated_at: string;
};

export type TemplateDetail = Template & { document: Record<string, unknown> };

export type CategoryCount = { name: Category; count: number };

export type TagCount = { name: string; count: number };

export async function galleryRequest<T>(path: string, options?: RequestOptions): Promise<Result<T>> {
  return serviceRequest<T>(GALLERY_SERVICE_URL, "gallery", path, options);
}

/**
 * A read of the public gallery as the signed-in member, so `liked` and
 * `can_edit` describe them. The service refuses a token it no longer accepts
 * even on public routes; the page then shows what a visitor sees.
 */
export async function galleryRead<T>(path: string, token: string | undefined): Promise<Result<T>> {
  const result = await galleryRequest<T>(path, { token });
  if (!result.ok && result.status === 401 && token) return galleryRequest<T>(path);
  return result;
}
