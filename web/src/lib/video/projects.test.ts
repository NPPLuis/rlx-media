import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { checkProject, videoFormats } from "./projects.ts";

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
