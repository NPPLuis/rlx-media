import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { STAMP_CONTRAST, TEXT_CONTRAST, checkContrast } from "./contrast.ts";
import { behindLogo, looks, readableOn } from "./looks.ts";

const colors = (...hex: string[]) => hex.map((h, i) => ({ name: `Color ${i + 1}`, hex: h }));

describe("looks", () => {
  it("starts with the brand's own colors", () => {
    const [first, second, ...rest] = looks(colors("#3b2417", "#F3D9A4", "#c2456b"));
    assert.deepEqual([first.name, first.colors.background, first.colors.stamp], ["Color 1", "#3b2417", "#f3d9a4"]);
    assert.deepEqual([second.name, second.colors.background, second.colors.stamp], ["Color 2", "#f3d9a4", "#3b2417"]);
    assert.deepEqual(rest.map((l) => l.id), ["dark", "light"]);
  });

  it("gives a brand without colors a dark and a light look", () => {
    assert.deepEqual(looks([]).map((l) => [l.id, l.colors.background, l.colors.stamp]), [["dark", "#111111", "#ffffff"], ["light", "#ffffff", "#111111"]]);
  });

  it("does not offer the same card color twice", () => {
    assert.deepEqual(looks(colors("#ffffff", "#FFFFFF", "#111111")).map((l) => l.colors.background), ["#ffffff", "#111111"]);
  });

  it("is readable for any brand", () => {
    // Every pair of colors on a coarse grid of the whole space.
    const steps = ["00", "55", "aa", "ff"];
    const grid = steps.flatMap((r) => steps.flatMap((g) => steps.map((b) => `#${r}${g}${b}`)));
    for (const a of grid) {
      for (const b of grid) {
        for (const { colors: c } of looks(colors(a, b))) {
          assert.ok(checkContrast(c.text, TEXT_CONTRAST, c.background).enough, `text ${c.text} on ${c.background}`);
          assert.ok(checkContrast(c.label, TEXT_CONTRAST, c.background).enough, `label ${c.label} on ${c.background}`);
          assert.ok(checkContrast(c.stamp, STAMP_CONTRAST, c.background).enough, `stamp ${c.stamp} on ${c.background}`);
        }
      }
    }
  });
});

describe("looks with a logo on the stamps", () => {
  it("leaves the logo visible", () => {
    // The brand's second color would hide a cream logo, so the third one is the stamp.
    const cream = Array<string>(10).fill("#f5e6c8");
    const [first] = looks(colors("#1a1a1a", "#f3d9a4", "#c2456b"), cream);
    assert.equal(first.colors.stamp, "#c2456b");
  });
});

describe("behindLogo", () => {
  const card = looks(colors("#3b2417", "#f3d9a4"))[0].colors;
  const logo = (color: string, n = 10) => Array<string>(n).fill(color);
  const gray = { ...card, background: "#777777", stamp: "#2e2e2e" };
  const cases: { name: string; logo: string[]; on?: typeof card; want: string }[] = [
    { name: "nothing extra when the logo shows on the card", logo: logo("#ffffff"), want: "#3b2417" },
    { name: "the stamp color for a logo as dark as the card", logo: logo("#3b2417"), want: "#f3d9a4" },
    { name: "white for a dark logo that shows on neither", logo: logo("#595959"), on: gray, want: "#ffffff" },
    { name: "black for a light one", logo: logo("#a9a9a9"), on: { ...gray, stamp: "#d2d2d2" }, want: "#111111" },
    { name: "the best there is for a logo both black and white", logo: [...logo("#000000", 6), ...logo("#ffffff", 5)], want: "#f3d9a4" },
  ];
  for (const { name, logo: seen, on = card, want } of cases) it(`is ${name}`, () => assert.equal(behindLogo(seen, on), want));
});

describe("readableOn", () => {
  it("is white on dark and black on light", () => {
    assert.deepEqual(["#000000", "#3b2417", "#f3d9a4", "#ffffff"].map(readableOn), ["#ffffff", "#ffffff", "#111111", "#111111"]);
  });
});
