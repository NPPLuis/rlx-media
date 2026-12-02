// The rules of the gallery pages: which query values they accept, how those map
// to the gallery service's `GET /templates`, and how a template's document is
// shown and copied. No Next.js imports, so the tests can run it with node.

import { normalizeTag } from "../brands/library.ts";
import { readDocument, type DesignNode, type RectNode, type Scene } from "../design/scene.ts";

export const GALLERY_PATH = "/gallery";

export const TEMPLATES_PER_PAGE = 24;

/** The longest search the page passes on; anything longer is cut. */
export const MAX_QUERY_LENGTH = 100;

export type TemplateType = "design";

/** The categories in the order the service lists them. */
export const categories = [
  { value: "post", label: "Posts" },
  { value: "story", label: "Stories" },
  { value: "banner", label: "Banners" },
  { value: "presentation", label: "Presentations" },
  { value: "print", label: "Print" },
  { value: "other", label: "Other" },
] as const;

export type Category = (typeof categories)[number]["value"];

export const categoryNames = Object.fromEntries(categories.map((c) => [c.value, c.label])) as Record<Category, string>;

/** The sorts the gallery service accepts, in the order the page offers them. */
export const templateSorts = [
  { value: "-published_at", label: "Newest first" },
  { value: "-likes", label: "Most liked" },
  { value: "-copies", label: "Most copied" },
  { value: "published_at", label: "Oldest first" },
  { value: "title", label: "Title, A to Z" },
  { value: "-title", label: "Title, Z to A" },
] as const;

export type TemplateSort = (typeof templateSorts)[number]["value"];

export const DEFAULT_SORT: TemplateSort = "-published_at";

export type GalleryQuery = {
  q: string;
  type: TemplateType | "";
  category: Category | "";
  tag: string;
  brand: string;
  author: string;
  sort: TemplateSort;
  page: number;
};

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const isTemplateId = (value: unknown): value is string => typeof value === "string" && UUID.test(value);

export const isCategory = (value: unknown): value is Category => categories.some((c) => c.value === value);

export const isTemplateSort = (value: unknown): value is TemplateSort => templateSorts.some((s) => s.value === value);

/** Reads the page's query, dropping anything the service would refuse. */
export function parseGalleryQuery(params: {
  q?: string;
  type?: string;
  category?: string;
  tag?: string;
  brand?: string;
  author?: string;
  sort?: string;
  page?: string;
}): GalleryQuery {
  const page = Number.parseInt(params.page ?? "", 10);
  return {
    q: (params.q ?? "").trim().slice(0, MAX_QUERY_LENGTH),
    type: params.type === "design" ? "design" : "",
    category: isCategory(params.category) ? params.category : "",
    tag: normalizeTag(params.tag ?? "") ?? "",
    brand: isTemplateId(params.brand) ? params.brand.toLowerCase() : "",
    author: isTemplateId(params.author) ? params.author.toLowerCase() : "",
    sort: isTemplateSort(params.sort) ? params.sort : DEFAULT_SORT,
    page: Number.isFinite(page) && page >= 1 && page <= 10_000 ? page : 1,
  };
}

export const isFiltered = (query: GalleryQuery) =>
  query.q !== "" || query.type !== "" || query.category !== "" || query.tag !== "" || query.brand !== "" || query.author !== "";

/** The gallery service path for one page of templates. */
export function templatesPath(query: GalleryQuery, perPage = TEMPLATES_PER_PAGE) {
  const params = new URLSearchParams();
  for (const key of ["q", "type", "category", "tag", "brand", "author"] as const) {
    if (query[key]) params.set(key, query[key]);
  }
  params.set("sort", query.sort);
  params.set("page", String(query.page));
  params.set("per_page", String(perPage));
  return `/templates?${params}`;
}

/** The gallery page for a query. Defaults are left out, so the plain gallery has no query. */
export function galleryHref(query: Partial<GalleryQuery> = {}) {
  const params = new URLSearchParams();
  for (const key of ["q", "type", "category", "tag", "brand", "author"] as const) {
    const value = query[key];
    if (value) params.set(key, value);
  }
  if (query.sort && query.sort !== DEFAULT_SORT) params.set("sort", query.sort);
  if (query.page && query.page > 1) params.set("page", String(query.page));
  const search = params.toString();
  return search ? `${GALLERY_PATH}?${search}` : GALLERY_PATH;
}

/** The query after one filter changes. Any change starts again at page one. */
export function filterHref(query: GalleryQuery, change: Partial<GalleryQuery>) {
  return galleryHref({ ...query, page: 1, ...change });
}

export const templatePath = (id: string) => `${GALLERY_PATH}/${id}`;

// Documents -----------------------------------------------------------------

/**
 * The color of the box that stands in for an image of the template's brand.
 * The brand's files are private to its members, so the gallery cannot show
 * them and a copy into another brand cannot load them.
 */
export const PLACEHOLDER_FILL = "#a3a3a3";

/** Swaps every image for a gray box of the same size and place. */
export function withoutImages(nodes: DesignNode[]): DesignNode[] {
  return nodes.map((node) => {
    if (node.type !== "image") return node;
    const box: RectNode = {
      id: node.id,
      name: node.name,
      x: node.x,
      y: node.y,
      width: node.width,
      height: node.height,
      rotation: node.rotation,
      opacity: node.opacity,
      visible: node.visible,
      locked: node.locked,
      type: "rect",
      fill: PLACEHOLDER_FILL,
      stroke: null,
      strokeWidth: 0,
      radius: 0,
    };
    return box;
  });
}

/** How many images of the template's brand the document places. */
export function imageCount(document: unknown) {
  return readDocument(document, 1, 1).nodes.filter((node) => node.type === "image").length;
}

/** What the gallery draws: the template with its images as gray boxes. */
export function previewScene(document: unknown, width: number, height: number): Scene {
  const scene = readDocument(document, width, height);
  return { ...scene, nodes: withoutImages(scene.nodes) };
}

/**
 * The document a copy starts from. A copy into the template's own brand keeps
 * its images; a copy into another brand gets gray boxes in their place, since
 * that brand cannot open the other one's files.
 */
export function copyDocument(document: unknown, width: number, height: number, sourceBrandId: string, targetBrandId: string) {
  const scene = readDocument(document, width, height);
  const nodes = sourceBrandId === targetBrandId ? scene.nodes : withoutImages(scene.nodes);
  return { version: 1 as const, background: scene.background, nodes };
}
