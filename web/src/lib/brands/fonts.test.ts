import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { checkFonts, fontFamilies, fontKey, guessFont, isFontFile, type FontEntry } from "./fonts.ts";

describe("guessFont", () => {
  const cases: [string, string, number][] = [
    ["Inter-Regular.woff2", "Inter", 400],
    ["Inter-Bold.ttf", "Inter", 700],
    ["PlayfairDisplay-SemiBold.ttf", "Playfair Display", 600],
    ["Lora-VariableFont_wght.ttf", "Lora", 0],
    ["InterVariable.woff2", "Inter", 0],
    ["Source Sans 3 Extra Light.otf", "Source Sans", 200],
    ["Montserrat-BlackItalic.otf", "Montserrat", 900],
    ["Brand_Sans_Medium.woff", "Brand Sans", 500],
    ["Geist.woff2", "Geist", 400],
    ["Bold.ttf", "Bold", 400],
  ];
  for (const [file, name, weight] of cases) {
    it(`reads ${file}`, () => assert.deepEqual(guessFont(file), { name, weight }));
  }
});

describe("fontFamilies", () => {
  it("groups files by name, ignoring case, and sorts the weights", () => {
    const families = fontFamilies([
      { name: "Inter", weight: 700 },
      { name: "Lora", weight: 400 },
      { name: " inter", weight: 400 },
    ]);
    assert.deepEqual(
      families.map((f) => [f.name, f.faces.map((x) => x.weight)]),
      [
        ["Inter", [400, 700]],
        ["Lora", [400]],
      ],
    );
  });
});

describe("fontKey", () => {
  it("is the same for names that differ in case and spaces around them", () => assert.equal(fontKey(" Inter "), fontKey("inter")));
  it("keeps quotes and other characters out of CSS", () => assert.match(fontKey(`Bra"nd; }`), /^rlxf-[0-9a-f-]+$/));
  it("tells different names apart", () => assert.notEqual(fontKey("Inter"), fontKey("Inter Display")));
});

describe("isFontFile", () => {
  it("accepts a font by type", () => assert.equal(isFontFile({ name: "x", type: "font/woff2" }), true));
  it("accepts a font by extension when the browser gives no type", () => assert.equal(isFontFile({ name: "Inter.OTF", type: "" }), true));
  it("refuses other files", () => assert.equal(isFontFile({ name: "logo.png", type: "image/png" }), false));
});

describe("checkFonts", () => {
  const font = (name: string, weight: number, resource_id: string): FontEntry => ({ name, weight, resource_id });
  const cases: [string, FontEntry[], Record<number, string>][] = [
    ["a family with two weights", [font("Inter", 400, "a"), font("Inter", 700, "b")], {}],
    ["two families with one weight", [font("Inter", 400, "a"), font("Lora", 400, "b")], {}],
    ["a blank name", [font("  ", 400, "a")], { 0: "Give the font a name" }],
    ["a long name", [font("x".repeat(61), 400, "a")], { 0: "Names are at most 60 characters" }],
    ["an odd weight", [font("Inter", 450, "a")], { 0: "Choose a weight" }],
    ["a file twice", [font("Inter", 400, "a"), font("Lora", 700, "a")], { 1: "This file is already in the list" }],
    ["a weight twice", [font("Inter", 400, "a"), font("INTER", 400, "b")], { 1: "Another file of this font has this weight" }],
    ["a variable font after a static one", [font("Inter", 400, "a"), font("Inter", 0, "b")], { 1: "A variable font is the only file of its family" }],
    ["a static font after a variable one", [font("Inter", 0, "a"), font("Inter", 700, "b")], { 1: "A variable font is the only file of its family" }],
  ];
  for (const [label, fonts, want] of cases) {
    it(label, () => assert.deepEqual(checkFonts(fonts), want));
  }
});
