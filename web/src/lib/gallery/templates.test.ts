import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { DesignNode } from "../design/scene.ts";

import {
  DEFAULT_SORT,
  GALLERY_PATH,
  MAX_QUERY_LENGTH,
  PLACEHOLDER_FILL,
  TEMPLATES_PER_PAGE,
  copyDocument,
  filterHref,
  galleryHref,
  imageCount,
  isFiltered,
  isTemplateId,
  parseGalleryQuery,
  previewScene,
  templatesPath,
  withoutImages,
  type GalleryQuery,
} from "./templates.ts";

const BRAND = "0193a000-0000-7000-8000-000000000001";
const OTHER = "0193a000-0000-7000-8000-000000000002";
const AUTHOR = "0193a000-0000-7000-8000-00000000000a";

const base = { rotation: 0, opacity: 1, visible: true, locked: false };
const rect: DesignNode = { ...base, id: "r", name: "Rectangle 1", type: "rect", x: 0, y: 0, width: 10, height: 10, fill: "#ff0000", stroke: null, strokeWidth: 0, radius: 2 };
const image: DesignNode = { ...base, id: "i", name: "Pattern", type: "image", x: 5, y: 6, width: 70, height: 80, rotation: 15, opacity: 0.5, brandId: BRAND, resourceId: OTHER };
const document = { version: 1, background: "#112233", nodes: [rect, image, { id: "broken" }] };

const empty: GalleryQuery = { q: "", type: "", category: "", tag: "", brand: "", author: "", sort: DEFAULT_SORT, page: 1 };

describe("parseGalleryQuery", () => {
  const cases: { name: string; input: Parameters<typeof parseGalleryQuery>[0]; want: Partial<GalleryQuery> }[] = [
    { name: "nothing", input: {}, want: {} },
    {
      name: "every value",
      input: { q: "  autumn ", type: "design", category: "story", tag: " Autumn  Roast ", brand: BRAND.toUpperCase(), author: AUTHOR, sort: "-likes", page: "3" },
      want: { q: "autumn", type: "design", category: "story", tag: "autumn roast", brand: BRAND, author: AUTHOR, sort: "-likes", page: 3 },
    },
    {
      name: "values the service refuses",
      input: { type: "video", category: "poster", tag: "#hash", brand: "abc", author: "1; drop", sort: "likes; drop", page: "-2" },
      want: {},
    },
    { name: "page out of range", input: { page: "10001" }, want: {} },
    { name: "page not a number", input: { page: "two" }, want: {} },
    { name: "long search is cut", input: { q: "x".repeat(150) }, want: { q: "x".repeat(MAX_QUERY_LENGTH) } },
  ];
  for (const c of cases) {
    it(c.name, () => assert.deepEqual(parseGalleryQuery(c.input), { ...empty, ...c.want }));
  }
});

describe("templatesPath", () => {
  it("passes defaults and the page size", () => {
    assert.equal(templatesPath(empty), `/templates?sort=-published_at&page=1&per_page=${TEMPLATES_PER_PAGE}`);
  });
  it("passes every filter, encoded", () => {
    const path = templatesPath({ ...empty, q: "a&b", category: "post", tag: "autumn roast", brand: BRAND, author: AUTHOR, sort: "title", page: 2 }, 8);
    const params = new URL(path, "http://x").searchParams;
    assert.equal(params.get("q"), "a&b");
    assert.equal(params.get("category"), "post");
    assert.equal(params.get("tag"), "autumn roast");
    assert.equal(params.get("brand"), BRAND);
    assert.equal(params.get("author"), AUTHOR);
    assert.equal(params.get("sort"), "title");
    assert.equal(params.get("page"), "2");
    assert.equal(params.get("per_page"), "8");
    assert.equal(params.has("type"), false);
  });
});

describe("galleryHref", () => {
  it("leaves defaults out", () => {
    assert.equal(galleryHref(), GALLERY_PATH);
    assert.equal(galleryHref(empty), GALLERY_PATH);
  });
  it("keeps what is set", () => {
    assert.equal(galleryHref({ ...empty, tag: "autumn roast", sort: "-likes", page: 2 }), "/gallery?tag=autumn+roast&sort=-likes&page=2");
  });
  it("starts again at page one when a filter changes", () => {
    assert.equal(filterHref({ ...empty, category: "post", page: 4 }, { sort: "title" }), "/gallery?category=post&sort=title");
  });
});

describe("isFiltered", () => {
  it("is false for a sort or a page", () => assert.equal(isFiltered({ ...empty, sort: "title", page: 2 }), false));
  it("is true for any filter", () => {
    for (const change of [{ q: "x" }, { category: "post" as const }, { tag: "x" }, { brand: BRAND }, { author: AUTHOR }, { type: "design" as const }]) {
      assert.equal(isFiltered({ ...empty, ...change }), true);
    }
  });
});

describe("isTemplateId", () => {
  it("accepts a UUID only", () => {
    assert.equal(isTemplateId(BRAND), true);
    assert.equal(isTemplateId("x"), false);
    assert.equal(isTemplateId(undefined), false);
  });
});

describe("documents", () => {
  it("swaps images for gray boxes in the same place", () => {
    const [kept, box] = withoutImages([rect, image]);
    assert.equal(kept, rect);
    assert.deepEqual(box, {
      ...base,
      id: "i",
      name: "Pattern",
      type: "rect",
      x: 5,
      y: 6,
      width: 70,
      height: 80,
      rotation: 15,
      opacity: 0.5,
      fill: PLACEHOLDER_FILL,
      stroke: null,
      strokeWidth: 0,
      radius: 0,
    });
  });

  it("counts images and drops nodes it does not understand", () => {
    assert.equal(imageCount(document), 1);
    assert.equal(imageCount(null), 0);
    const scene = previewScene(document, 1080, 1350);
    assert.deepEqual(
      { width: scene.width, height: scene.height, background: scene.background, types: scene.nodes.map((n) => n.type) },
      { width: 1080, height: 1350, background: "#112233", types: ["rect", "rect"] },
    );
  });

  it("keeps images in a copy into the same brand", () => {
    const copy = copyDocument(document, 100, 100, BRAND, BRAND);
    assert.deepEqual(copy, { version: 1, background: "#112233", nodes: [rect, image] });
  });

  it("replaces images in a copy into another brand", () => {
    const copy = copyDocument(document, 100, 100, BRAND, OTHER);
    assert.deepEqual(copy.nodes.map((n) => n.type), ["rect", "rect"]);
    assert.equal(JSON.stringify(copy).includes(OTHER), false);
  });

  it("starts an unreadable document as an empty white one", () => {
    assert.deepEqual(copyDocument("nope", 10, 10, BRAND, OTHER), { version: 1, background: "#ffffff", nodes: [] });
  });
});
