import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { MAX_DESCRIPTION, MAX_TEMPLATE_TAGS, MAX_TITLE, formatTags, parseTags, readTemplateDetails, suggestCategory } from "./publishing.ts";

describe("parseTags", () => {
  const cases: { name: string; raw: string; want: { tags: string[] } | "error" }[] = [
    { name: "empty", raw: "", want: { tags: [] } },
    { name: "only commas and spaces", raw: " , ,", want: { tags: [] } },
    { name: "normalizes", raw: "Autumn,  Cold   Brew ", want: { tags: ["autumn", "cold brew"] } },
    { name: "drops duplicates", raw: "coffee, COFFEE, coffee ", want: { tags: ["coffee"] } },
    { name: "letters of any script", raw: "café, ünïcode_1", want: { tags: ["café", "ünïcode_1"] } },
    { name: "starts with a hyphen", raw: "-sale", want: "error" },
    { name: "punctuation", raw: "50% off", want: "error" },
    { name: "too long", raw: "a".repeat(41), want: "error" },
    { name: "forty characters", raw: "a".repeat(40), want: { tags: ["a".repeat(40)] } },
    { name: "ten tags", raw: Array.from({ length: 10 }, (_, i) => `t${i}`).join(","), want: { tags: Array.from({ length: 10 }, (_, i) => `t${i}`) } },
    { name: "eleven tags", raw: Array.from({ length: 11 }, (_, i) => `t${i}`).join(","), want: "error" },
  ];
  for (const c of cases) {
    it(c.name, () => {
      const got = parseTags(c.raw);
      if (c.want === "error") assert.ok("error" in got);
      else assert.deepEqual(got, c.want);
    });
  }

  it("names the bad tag", () => {
    const got = parseTags("good, b@d");
    assert.ok("error" in got && got.error.includes('"b@d"'));
  });

  it("allows at most the service's number of tags", () => {
    assert.equal(MAX_TEMPLATE_TAGS, 10);
  });
});

describe("formatTags", () => {
  it("joins with a comma and a space, and reads back the same", () => {
    const line = formatTags(["autumn", "cold brew"]);
    assert.equal(line, "autumn, cold brew");
    assert.deepEqual(parseTags(line), { tags: ["autumn", "cold brew"] });
  });
});

describe("readTemplateDetails", () => {
  const valid = { title: "  Autumn roast post ", description: " A square post. ", category: "post", tags: "autumn, coffee" };

  it("trims and returns the details", () => {
    assert.deepEqual(readTemplateDetails(valid), {
      details: { title: "Autumn roast post", description: "A square post.", category: "post", tags: ["autumn", "coffee"] },
    });
  });

  const cases: { name: string; change: Partial<typeof valid>; field: string }[] = [
    { name: "blank title", change: { title: "   " }, field: "title" },
    { name: "long title", change: { title: "x".repeat(MAX_TITLE + 1) }, field: "title" },
    { name: "long description", change: { description: "x".repeat(MAX_DESCRIPTION + 1) }, field: "description" },
    { name: "unknown category", change: { category: "poster" }, field: "category" },
    { name: "no category", change: { category: "" }, field: "category" },
    { name: "bad tag", change: { tags: "ok, !" }, field: "tags" },
  ];
  for (const c of cases) {
    it(c.name, () => {
      const got = readTemplateDetails({ ...valid, ...c.change });
      assert.ok("fields" in got);
      assert.deepEqual(Object.keys(got.fields), [c.field]);
    });
  }

  it("counts characters, not UTF-16 units", () => {
    assert.ok("details" in readTemplateDetails({ ...valid, title: "☕".repeat(MAX_TITLE) }));
  });

  it("reports every problem at once", () => {
    const got = readTemplateDetails({ title: "", description: "", category: "x", tags: "!" });
    assert.ok("fields" in got);
    assert.deepEqual(Object.keys(got.fields).sort(), ["category", "tags", "title"]);
  });

  it("accepts an empty description and no tags", () => {
    const got = readTemplateDetails({ ...valid, description: "", tags: "" });
    assert.ok("details" in got && got.details.description === "" && got.details.tags.length === 0);
  });
});

describe("suggestCategory", () => {
  const cases: [number, number, string][] = [
    [1080, 1080, "post"],
    [1080, 1350, "post"],
    [1080, 1920, "story"],
    [1920, 1080, "presentation"],
    [2480, 3508, "print"],
    [3508, 2480, "print"],
    [1500, 500, "banner"],
    [1000, 700, "other"],
  ];
  for (const [w, h, want] of cases) {
    it(`${w} × ${h} is ${want}`, () => assert.equal(suggestCategory(w, h), want));
  }
});
