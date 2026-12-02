import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { Template } from "./api.ts";
import {
  LANDING_COUNT,
  categoryLinks,
  liked,
  mostLikedHref,
  mostLikedPath,
  newestHref,
  newestPath,
  uniqueTemplates,
} from "./landing.ts";

const template = (id: string, likes = 0): Template => ({
  id,
  type: "design",
  category: "post",
  title: `Template ${id}`,
  description: "",
  tags: [],
  width: 1080,
  height: 1080,
  likes_count: likes,
  copies_count: 0,
  brand: { id: "b", name: "Northwind Coffee", colors: [] },
  author: { id: "a", name: "Sara Lindqvist", avatar_url: "" },
  liked: false,
  can_edit: false,
  published_at: "2026-11-01T10:00:00Z",
  updated_at: "2026-11-01T10:00:00Z",
});

describe("landing paths", () => {
  it("asks the service for one short row per sort", () => {
    assert.equal(newestPath, `/templates?sort=-published_at&page=1&per_page=${LANDING_COUNT}`);
    assert.equal(mostLikedPath, `/templates?sort=-likes&page=1&per_page=${LANDING_COUNT}`);
  });

  it("links into the gallery with the same sort", () => {
    assert.equal(newestHref, "/gallery");
    assert.equal(mostLikedHref, "/gallery?sort=-likes");
  });
});

describe("liked", () => {
  it("keeps only templates with likes, in order", () => {
    const list = [template("1", 3), template("2", 0), template("3", 1)];
    assert.deepEqual(
      liked(list).map((t) => t.id),
      ["1", "3"],
    );
    assert.deepEqual(liked([template("4")]), []);
  });
});

describe("uniqueTemplates", () => {
  it("drops a template that both rows show", () => {
    const ids = uniqueTemplates([template("1"), template("2")], [template("2"), template("3")]).map((t) => t.id);
    assert.deepEqual(ids, ["1", "2", "3"]);
  });

  it("handles empty rows", () => {
    assert.deepEqual(uniqueTemplates([], []), []);
  });
});

describe("categoryLinks", () => {
  it("lists every category in order with its count and gallery link", () => {
    const links = categoryLinks([
      { name: "story", count: 2 },
      { name: "post", count: 5 },
    ]);
    assert.deepEqual(
      links.map((l) => l.value),
      ["post", "story", "banner", "presentation", "print", "other"],
    );
    assert.deepEqual(links[0], { value: "post", label: "Posts", count: 5, href: "/gallery?category=post" });
    assert.equal(links[1].count, 2);
    assert.equal(links[2].count, 0);
  });

  it("counts every category as empty without data", () => {
    assert.ok(categoryLinks([]).every((l) => l.count === 0));
  });
});
