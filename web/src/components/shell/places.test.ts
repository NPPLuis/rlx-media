import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { appsOf, brandIn, isAt, sameFor, sectionsOf, type NavBrand } from "./places.ts";

const brand = (id: string, settings = true): NavBrand => ({ id, name: id, has_logo: false, updated_at: "", settings });

describe("places", () => {
  it("knows which brand a page belongs to", () => {
    assert.equal(brandIn("/dashboard/brands/a1/files"), "a1");
    assert.equal(brandIn("/loyalty/a1/customers/K7MP3XQA"), "a1");
    assert.equal(brandIn("/ai/a1"), "a1");
    for (const path of ["/dashboard", "/dashboard/account", "/dashboard/brands", "/gallery/a1", "/u/a1"]) assert.equal(brandIn(path), undefined, path);
  });

  it("marks one place at a time", () => {
    const places = [...sectionsOf("a1", true), ...appsOf("a1")];
    const at = (path: string) => places.filter((place) => isAt(path, place)).map((place) => place.id);
    assert.deepEqual(at("/dashboard/brands/a1"), ["overview"]);
    assert.deepEqual(at("/dashboard/brands/a1/files"), ["files"]);
    assert.deepEqual(at("/loyalty/a1/team"), ["loyalty"]);
    assert.deepEqual(at("/loyalty/a10"), []);
  });

  it("does not take the account for the brands", () => {
    const brands = { id: "brands", href: "/dashboard", label: "Brands" };
    assert.ok(isAt("/dashboard", brands));
    assert.ok(!isAt("/dashboard/account", brands));
  });

  it("leaves out settings for those who may not open them", () => {
    assert.ok(!sectionsOf("a1", false).some((place) => place.id === "settings"));
  });

  it("opens the same place for another brand", () => {
    assert.equal(sameFor("/dashboard/brands/a1/people", brand("b2")), "/dashboard/brands/b2/people");
    assert.equal(sameFor("/loyalty/a1/customers/K7MP3XQA", brand("b2")), "/loyalty/b2");
    assert.equal(sameFor("/dashboard/brands/a1/settings", brand("b2", false)), "/dashboard/brands/b2");
    assert.equal(sameFor("/dashboard", brand("b2")), "/dashboard/brands/b2");
  });
});
