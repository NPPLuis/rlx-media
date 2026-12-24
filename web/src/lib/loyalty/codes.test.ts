import assert from "node:assert/strict";
import { describe, it } from "node:test";

import jsQR from "jsqr";

import { codeToScan, scannedCode, typedCode, writtenCode } from "./codes.ts";
import { qrPath } from "./qr.ts";

describe("typedCode", () => {
  const cases: [string, string | null][] = [
    ["K7MP3XQA", "K7MP3XQA"],
    [" k7mp 3xqa ", "K7MP3XQA"],
    ["k7mp-3xqa", "K7MP3XQA"],
    ["K7MP3XQ", null],
    ["K7MP3XQAA", null],
    ["K7MP3XQ0", null],
    ["K7MP3XQI", null],
    ["K7MP3XQȚ", null],
    ["", null],
  ];
  for (const [text, want] of cases) it(`reads ${JSON.stringify(text)} as ${want}`, () => assert.equal(typedCode(text), want));

  it("reads a code the way it is written", () => assert.equal(typedCode(writtenCode("K7MP3XQA")), "K7MP3XQA"));
});

describe("scannedCode", () => {
  const cases: [string, string | null][] = [
    ["RLX:K7MP3XQA", "K7MP3XQA"],
    ["RLX:K7MP3XQA\n", "K7MP3XQA"],
    ["K7MP3XQA", null],
    ["CARD:K7MP3XQA", null],
    ["RLX:k7mp3xqa", null],
    ["RLX:K7MP3XQA/../admin", null],
    ["https://example.com/RLX:K7MP3XQA", null],
  ];
  for (const [text, want] of cases) it(`finds ${want} in ${JSON.stringify(text)}`, () => assert.equal(scannedCode(text), want));
});

describe("qrPath", () => {
  // Draws the path the way a browser does and reads it with the scanner's own reader.
  const read = (text: string) => {
    const { side, path } = qrPath(text);
    const scale = 4;
    const size = side * scale;
    const pixels = new Uint8ClampedArray(size * size * 4).fill(255);
    for (const [, x, y, width] of path.matchAll(/M(\d+) (\d+)h(\d+)v1h-\d+z/g)) {
      for (let row = Number(y) * scale; row < (Number(y) + 1) * scale; row++) {
        for (let column = Number(x) * scale; column < (Number(x) + Number(width)) * scale; column++) pixels.fill(0, (row * size + column) * 4, (row * size + column) * 4 + 3);
      }
    }
    return jsQR(pixels, size, size)?.data;
  };
  for (const text of [codeToScan("K7MP3XQA"), "https://cards.example.com/join/northwind-coffee", "https://example.com/" + "a".repeat(200)]) {
    it(`can be scanned: ${text.slice(0, 50)}`, () => assert.equal(read(text), text));
  }
});
