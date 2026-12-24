// Where the navigation leads, worked out from the address of the page. No
// React imports, so `node --test` runs it.

import { apps } from "../../lib/apps.ts";

/** A brand as the navigation shows it. */
export type NavBrand = {
  id: string;
  name: string;
  has_logo: boolean;
  updated_at: string;
  /** Whether the account may open its settings. */
  settings: boolean;
};

export type Place = { id: string; href: string; label: string };

const brandPath = (id: string) => `/dashboard/brands/${id}`;

/** The parts of one brand. */
export function sectionsOf(brandId: string, settings: boolean): Place[] {
  const base = brandPath(brandId);
  return [
    { id: "overview", href: base, label: "Overview" },
    { id: "description", href: `${base}/description`, label: "Description" },
    { id: "files", href: `${base}/files`, label: "Files" },
    { id: "people", href: `${base}/people`, label: "People" },
    ...(settings ? [{ id: "settings", href: `${base}/settings`, label: "Settings" }] : []),
  ];
}

/** The apps a brand opens in. */
export const appsOf = (brandId: string): Place[] => apps.map((app) => ({ id: app.id, href: app.href(brandId), label: app.name }));

const inBrand = new RegExp(`^/(?:dashboard/brands|${apps.map((app) => app.id).join("|")})/([^/]+)`);

/** The brand a page belongs to, or undefined for one that belongs to none. */
export const brandIn = (path: string): string | undefined => inBrand.exec(path)?.[1];

/** Places that other places lie under by their address: they are only their own page. */
const onlyItself = new Set(["overview", "brands"]);

/** Whether a page is this place or lies under it. */
export const isAt = (path: string, place: Place): boolean => path === place.href || (!onlyItself.has(place.id) && path.startsWith(`${place.href}/`));

/** The same section or app for another brand. A page deeper inside belongs to the first brand, so it leads to its app. */
export function sameFor(path: string, brand: NavBrand): string {
  const from = brandIn(path);
  if (!from) return brandPath(brand.id);
  const here = [...sectionsOf(from, true), ...appsOf(from)].find((place) => isAt(path, place));
  const there = [...sectionsOf(brand.id, brand.settings), ...appsOf(brand.id)].find((place) => place.id === here?.id);
  return there?.href ?? brandPath(brand.id);
}
