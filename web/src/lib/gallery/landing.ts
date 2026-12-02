// What the landing page shows of the gallery: the newest templates, the most
// liked ones and the categories. No Next.js imports, so the tests can run it
// with node.

import type { CategoryCount, Template } from "./api.ts";
import { DEFAULT_SORT, categories, galleryHref, templatesPath, type Category, type GalleryQuery } from "./templates.ts";

/** How many templates each row of the landing page shows. */
export const LANDING_COUNT = 4;

const everything: GalleryQuery = { q: "", type: "", category: "", tag: "", brand: "", author: "", sort: DEFAULT_SORT, page: 1 };

export const newestPath = templatesPath({ ...everything, sort: "-published_at" }, LANDING_COUNT);

export const mostLikedPath = templatesPath({ ...everything, sort: "-likes" }, LANDING_COUNT);

export const newestHref = galleryHref({ sort: "-published_at" });

export const mostLikedHref = galleryHref({ sort: "-likes" });

/**
 * The most liked row keeps only templates that someone liked. Without likes
 * the order is just the publication date, which the newest row already shows.
 */
export const liked = (templates: Template[]) => templates.filter((t) => t.likes_count > 0);

/** Every template once, in the order first seen, so each preview is read once. */
export function uniqueTemplates(...lists: Template[][]): Template[] {
  const seen = new Set<string>();
  return lists.flat().filter((t) => !seen.has(t.id) && seen.add(t.id));
}

export type CategoryLink = { value: Category; label: string; count: number; href: string };

/**
 * Every category in the gallery's order with its number of templates. A
 * category the service left out counts as empty.
 */
export function categoryLinks(counts: CategoryCount[]): CategoryLink[] {
  return categories.map(({ value, label }) => ({
    value,
    label,
    count: counts.find((c) => c.name === value)?.count ?? 0,
    href: galleryHref({ category: value }),
  }));
}
