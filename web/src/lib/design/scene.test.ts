import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  corners,
  handles,
  normalizePath,
  pathData,
  readDocument,
  resizeBox,
  rotate,
  snap,
  withoutBrandFonts,
  wrapText,
  type DesignNode,
  type Handle,
} from "./scene.ts";

const handle = (id: string) => handles.find((h) => h.id === id) as Handle;
const near = (a: number, b: number) => assert.ok(Math.abs(a - b) < 1e-6, `${a} ≉ ${b}`);

describe("withoutBrandFonts", () => {
  it("takes the brand font off texts, keeps the rest and leaves the scene it was given alone", () => {
    const text = { id: "t", type: "text", text: "Hi", fontFamily: "serif", brandFont: "Lora" } as unknown as DesignNode;
    const rect = { id: "r", type: "rect" } as unknown as DesignNode;
    const scene = { width: 10, height: 10, background: "#ffffff", nodes: [text, rect] };
    const { brandFont, ...plain } = text as DesignNode & { brandFont?: string };
    assert.equal(brandFont, "Lora");
    assert.deepEqual(withoutBrandFonts(scene), { ...scene, nodes: [plain, rect] });
    assert.equal("brandFont" in scene.nodes[0], true);
  });
});

describe("resizeBox", () => {
  const box = { x: 100, y: 100, width: 200, height: 100, rotation: 0 };

  it("drags the bottom-right corner and keeps the top-left fixed", () => {
    const r = resizeBox(box, handle("se"), { x: 400, y: 300 }, false);
    assert.deepEqual(r, { x: 100, y: 100, width: 300, height: 200 });
  });

  it("drags the left edge and keeps the right edge and the height", () => {
    const r = resizeBox(box, handle("w"), { x: 50, y: 999 }, false);
    assert.deepEqual(r, { x: 50, y: 100, width: 250, height: 100 });
  });

  it("keeps the proportions when asked", () => {
    const r = resizeBox(box, handle("se"), { x: 500, y: 150 }, true);
    near(r.width / r.height, 2);
    near(r.x, 100);
    near(r.y, 100);
  });

  it("never collapses below one pixel", () => {
    const r = resizeBox(box, handle("se"), { x: 0, y: 0 }, false);
    assert.equal(r.width, 1);
    assert.equal(r.height, 1);
  });

  it("keeps the opposite corner fixed in artboard space when rotated", () => {
    const rotated = { ...box, rotation: 30 };
    const before = corners(rotated)[0];
    const r = resizeBox(rotated, handle("se"), rotate({ x: 450, y: 260 }, 0), false);
    const after = corners({ ...r, rotation: 30 })[0];
    near(after.x, before.x);
    near(after.y, before.y);
  });
});

describe("paths", () => {
  it("normalizes pen points into a box and fractions", () => {
    const { box, points } = normalizePath([
      { x: 10, y: 20 },
      { x: 110, y: 70 },
    ]);
    assert.deepEqual(box, { x: 10, y: 20, width: 100, height: 50 });
    assert.deepEqual(points, [
      { x: 0, y: 0 },
      { x: 1, y: 1 },
    ]);
  });

  it("gives a horizontal line one pixel of height", () => {
    const { box, points } = normalizePath([
      { x: 0, y: 50 },
      { x: 100, y: 50 },
    ]);
    assert.equal(box.height, 1);
    assert.equal(points[0].y, 0.5);
  });

  it("writes straight and curved segments", () => {
    assert.equal(
      pathData(
        [
          { x: 0, y: 0 },
          { x: 1, y: 0 },
          { x: 1, y: 1 },
        ],
        true,
        10,
        10,
      ),
      "M 0 0 L 10 0 L 10 10 L 0 0 Z",
    );
    assert.equal(
      pathData([{ x: 0, y: 0, outX: 0.5, outY: 0 }, { x: 1, y: 1 }], false, 10, 10),
      "M 0 0 C 5 0 10 10 10 10",
    );
  });
});

describe("wrapText", () => {
  // Every character is 10 pixels wide.
  const measure = (text: string) => text.length * 10;
  const node = { text: "one two three", width: 75, fontWeight: 400 as const, fontSize: 16, fontFamily: "sans" as const };

  it("wraps on spaces at the box width", () => {
    assert.deepEqual(wrapText(node, measure), ["one two", "three"]);
  });

  it("keeps line breaks and empty lines", () => {
    assert.deepEqual(wrapText({ ...node, text: "a\n\nb" }, measure), ["a", "", "b"]);
  });

  it("keeps a word longer than the box on its own line", () => {
    assert.deepEqual(wrapText({ ...node, text: "extraordinary" }, measure), ["extraordinary"]);
  });
});

describe("snap", () => {
  it("pulls the nearest edge or center onto a line within the threshold", () => {
    const r = snap({ x: 97, y: 0, width: 50, height: 50 }, { x: [100], y: [500] }, 5);
    assert.equal(r.dx, 3);
    assert.equal(r.dy, 0);
    assert.deepEqual(r.guides, [{ axis: "x", at: 100 }]);
  });
});

describe("readDocument", () => {
  it("drops what it does not understand", () => {
    const scene = readDocument({ background: "red", nodes: [{ id: "a", type: "blob" }, null] }, 100, 50);
    assert.deepEqual(scene, { width: 100, height: 50, background: "#ffffff", nodes: [] });
  });
});
