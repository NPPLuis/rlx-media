import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { checkFrame, checkProject, formatFor, videoFormats } from "./projects.ts";

describe("checkProject", () => {
  const ok = { name: " Autumn reel ", width: "1080", height: "1920", fps: "30" };
  const cases: [string, Partial<typeof ok>, Record<string, string> | null][] = [
    ["valid, trimmed", {}, null],
    ["blank name", { name: "  " }, { name: "Enter a name" }],
    ["long name", { name: "a".repeat(101) }, { name: "Name must be at most 100 characters" }],
    ["odd width", { width: "1081" }, { width: "Width must be an even whole number from 16 to 4096" }],
    ["too small", { height: "14" }, { height: "Height must be an even whole number from 16 to 4096" }],
    ["too big", { height: "4098" }, { height: "Height must be an even whole number from 16 to 4096" }],
    ["not a number", { width: "wide" }, { width: "Width must be an even whole number from 16 to 4096" }],
    ["fraction", { width: "100.5" }, { width: "Width must be an even whole number from 16 to 4096" }],
    ["unknown fps", { fps: "29.97" }, { fps: "Choose a frame rate" }],
  ];
  for (const [name, change, want] of cases) {
    it(name, () => {
      const r = checkProject({ ...ok, ...change });
      if (want === null) assert.deepEqual(r, { values: { name: "Autumn reel", width: 1080, height: 1920, fps: 30 } });
      else assert.deepEqual("fields" in r ? r.fields : null, want);
    });
  }

  it("offers only sizes the service accepts", () => {
    for (const f of videoFormats) assert.ok("values" in checkProject({ name: "x", width: String(f.width), height: String(f.height), fps: "25" }), f.id);
  });
});

describe("checkFrame", () => {
  it("accepts a frame without a name", () => {
    assert.deepEqual(checkFrame({ width: " 1280 ", height: "720", fps: "25" }), { values: { width: 1280, height: 720, fps: 25 } });
  });
  it("names every bad field", () => {
    const r = checkFrame({ width: "17", height: "", fps: "0" });
    assert.deepEqual(Object.keys("fields" in r ? r.fields : {}).sort(), ["fps", "height", "width"]);
  });
});

describe("formatFor", () => {
  const cases: [number, number, string][] = [
    [1080, 1920, "vertical"],
    [1920, 1080, "hd"],
    [1080, 1080, "square"],
    [1000, 1000, "custom"],
  ];
  for (const [w, h, want] of cases) it(`${w} × ${h}`, () => assert.equal(formatFor(w, h), want));
});
