import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { STAMP_CONTRAST, TEXT_CONTRAST, checkContrast, pixelColors, visiblePart } from "./contrast.ts";

const many = (color: string, n: number) => Array<string>(n).fill(color);

describe("checkContrast", () => {
  // Known WCAG figures: #767676 is the lightest gray that passes for text on white.
  const ratios: [string, string, number, number, boolean][] = [
    ["#000000", "#ffffff", TEXT_CONTRAST, 21, true],
    ["#ffffff", "#ffffff", TEXT_CONTRAST, 1, false],
    ["#767676", "#ffffff", TEXT_CONTRAST, 4.5, true],
    ["#777777", "#ffffff", TEXT_CONTRAST, 4.4, false],
    ["#777777", "#ffffff", STAMP_CONTRAST, 4.4, true],
  ];
  for (const [color, on, least, ratio, enough] of ratios) {
    it(`gives ${ratio} to 1 for ${color} on ${on}, ${enough ? "enough" : "not enough"} for ${least}`, () => {
      const check = checkContrast(color, least, on);
      assert.deepEqual([check.ratio, check.enough], [ratio, enough]);
      if (enough) assert.equal(check.suggestion, null);
    });
  }

  const suggestions: { name: string; color: string; on: string; least: number; want: string }[] = [
    { name: "darkens gray text on white to the known limit", color: "#808080", on: "#ffffff", least: TEXT_CONTRAST, want: "#767676" },
    { name: "lightens dark stamps on black", color: "#333333", on: "#000000", least: STAMP_CONTRAST, want: "#5a5a5a" },
    { name: "goes darker when that is the shorter way", color: "#707070", on: "#808080", least: STAMP_CONTRAST, want: "#373737" },
    { name: "goes past the surface when its own side has no room", color: "#404040", on: "#454545", least: STAMP_CONTRAST, want: "#909090" },
  ];
  for (const { name, color, on, least, want } of suggestions) {
    it(name, () => assert.equal(checkContrast(color, least, on).suggestion, want));
  }

  it("suggests a color that passes and keeps the hue, for any pair", () => {
    const palette = ["#f97316", "#1d4ed8", "#16a34a", "#facc15", "#be123c", "#7c3aed", "#f3d9a4", "#3b2417", "#ffffff", "#000000"];
    for (const color of palette) {
      for (const on of palette) {
        for (const least of [TEXT_CONTRAST, STAMP_CONTRAST]) {
          const { enough, suggestion } = checkContrast(color, least, on);
          if (enough) continue;
          assert.ok(suggestion, `${color} on ${on}: nothing suggested`);
          assert.equal(checkContrast(suggestion, least, on).enough, true, `${suggestion} for ${color} on ${on}`);
          // The strongest channel of a color stays its strongest.
          const rgb = (hex: string) => [1, 3, 5].map((i) => Number.parseInt(hex.slice(i, i + 2), 16));
          const top = rgb(color).indexOf(Math.max(...rgb(color)));
          assert.equal(rgb(suggestion)[top], Math.max(...rgb(suggestion)), `${suggestion} for ${color} on ${on}`);
        }
      }
    }
  });

  it("lets a tenth of a picture be too close, and no more", () => {
    assert.equal(checkContrast("#ffffff", STAMP_CONTRAST, [...many("#102030", 90), ...many("#ffffff", 10)]).enough, true);
    assert.equal(checkContrast("#ffffff", STAMP_CONTRAST, [...many("#102030", 89), ...many("#ffffff", 11)]).enough, false);
  });

  it("finds the shade between when a picture is half black and half white", () => {
    const { suggestion } = checkContrast("#ffffff", STAMP_CONTRAST, ["#000000", "#ffffff"]);
    assert.equal(suggestion, "#949494");
  });

  it("suggests nothing when a picture has every lightness", () => {
    assert.deepEqual(checkContrast("#ffffff", STAMP_CONTRAST, ["#000000", "#767676", "#ffffff"]), { ratio: 1, enough: false, suggestion: null });
  });
});

describe("checkContrast with more than one surface", () => {
  it("has to stand out from each of them", () => {
    const logo = many("#3b2417", 20);
    assert.equal(checkContrast("#f3d9a4", STAMP_CONTRAST, "#3b2417", logo).enough, true);
    // White on black, but the logo on it is white too.
    const check = checkContrast("#ffffff", STAMP_CONTRAST, "#000000", many("#ffffff", 20));
    assert.deepEqual([check.enough, check.ratio, check.suggestion], [false, 1, "#949494"]);
  });

  it("asks nothing for a picture that hides what is behind it", () => {
    assert.deepEqual(checkContrast("#ffffff", STAMP_CONTRAST, "#000000", []), { ratio: 21, enough: true, suggestion: null });
  });
});

describe("visiblePart", () => {
  it("is the share that stands out", () => {
    assert.equal(visiblePart([...many("#000000", 3), ...many("#ffffff", 1)], "#ffffff"), 0.75);
  });
});

describe("pixelColors", () => {
  it("reads the colors that can be seen", () => {
    assert.deepEqual(pixelColors(new Uint8ClampedArray([255, 0, 10, 255, 1, 2, 3, 128, 9, 9, 9, 127])), ["#ff000a", "#010203"]);
  });
});
