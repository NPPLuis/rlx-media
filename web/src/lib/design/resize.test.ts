import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { refitScene } from "./resize.ts";
import type { DesignNode, Scene } from "./scene.ts";

const base = { rotation: 0, opacity: 1, visible: true, locked: false };

function rect(id: string, x: number, y: number, width: number, height: number): DesignNode {
  return { ...base, id, name: id, type: "rect", x, y, width, height, fill: "#123456", stroke: "#000000", strokeWidth: 4, radius: 20 };
}

function image(id: string, x: number, y: number, width: number, height: number): DesignNode {
  return { ...base, id, name: id, type: "image", x, y, width, height, brandId: "b", resourceId: "r" };
}

function text(id: string, x: number, y: number, width: number, height: number): DesignNode {
  return {
    ...base,
    id,
    name: id,
    type: "text",
    x,
    y,
    width,
    height,
    text: "Autumn roast",
    fontFamily: "sans",
    fontSize: 80,
    fontWeight: 600,
    lineHeight: 1.2,
    align: "center",
    fill: "#ffffff",
  };
}

const square = (nodes: DesignNode[]): Scene => ({ width: 1080, height: 1080, background: "#f4efe6", nodes });
const box = (n: DesignNode) => [n.x, n.y, n.width, n.height];

describe("refitScene", () => {
  it("sets the new size and keeps the background and layer order", () => {
    const out = refitScene(square([rect("a", 10, 10, 100, 100), rect("b", 20, 20, 50, 50)]), 1080, 1920);
    assert.equal(out.width, 1080);
    assert.equal(out.height, 1920);
    assert.equal(out.background, "#f4efe6");
    assert.deepEqual(out.nodes.map((n) => n.id), ["a", "b"]);
  });

  const cases: { name: string; node: DesignNode; width: number; height: number; want: number[] }[] = [
    { name: "a full background stretches", node: rect("bg", 0, 0, 1080, 1080), width: 1080, height: 1920, want: [0, 0, 1080, 1920] },
    { name: "a full-width band stretches across", node: rect("band", 0, 880, 1080, 200), width: 1920, height: 1080, want: [0, 880, 1920, 200] },
    { name: "a centered box stays centered", node: rect("c", 440, 440, 200, 200), width: 1080, height: 1920, want: [440, 860, 200, 200] },
    { name: "a box in the top left corner stays there", node: rect("tl", 0, 0, 200, 100), width: 1920, height: 1080, want: [0, 0, 200, 100] },
    { name: "a box against the bottom right stays there", node: rect("br", 880, 980, 200, 100), width: 1080, height: 1920, want: [880, 1820, 200, 100] },
    { name: "margins share the new room", node: rect("m", 40, 40, 200, 200), width: 1080, height: 1920, want: [40, 78.18, 200, 200] },
    { name: "layers shrink by the smaller ratio", node: rect("s", 440, 440, 200, 200), width: 540, height: 1080, want: [220, 490, 100, 100] },
    { name: "an image that covers the artboard keeps covering it", node: image("photo", 0, 0, 1080, 1080), width: 1080, height: 1920, want: [-420, 0, 1920, 1920] },
    { name: "a full-width image scales evenly", node: image("strip", 0, 0, 1080, 300), width: 1920, height: 1080, want: [0, 0, 1920, 533.33] },
    { name: "a small image keeps its shape", node: image("logo", 40, 40, 200, 100), width: 1920, height: 1080, want: [78.18, 40, 200, 100] },
    { name: "a box sticking out keeps its center in proportion", node: rect("out", -100, 500, 300, 80), width: 1080, height: 1920, want: [-100, 920, 300, 80] },
  ];
  for (const c of cases) {
    it(c.name, () => {
      const out = refitScene(square([c.node]), c.width, c.height);
      assert.deepEqual(box(out.nodes[0]), c.want);
    });
  }

  it("scales text, strokes and corners with the layers", () => {
    const scene: Scene = { width: 1920, height: 1080, background: "#ffffff", nodes: [text("t", 160, 400, 1600, 96), rect("r", 100, 100, 400, 200)] };
    const out = refitScene(scene, 1080, 1080);
    const [t, r] = out.nodes;
    assert.equal(t.type === "text" && t.fontSize, 45);
    assert.deepEqual(box(t), [90, 417.07, 900, 54]);
    assert.equal(r.type === "rect" && r.strokeWidth, 2.25);
    assert.equal(r.type === "rect" && r.radius, 11.25);
  });

  it("keeps every layer inside when the artboard gets smaller in both directions", () => {
    const nodes = [rect("a", 0, 0, 500, 500), rect("b", 580, 580, 500, 500), text("t", 100, 400, 880, 200)];
    const out = refitScene(square(nodes), 1080, 1350);
    for (const n of out.nodes) {
      assert.ok(n.x >= 0 && n.y >= 0 && n.x + n.width <= 1080.01 && n.y + n.height <= 1350.01, n.id);
    }
  });

  it("does not change the scene it was given", () => {
    const scene = square([rect("a", 10, 10, 100, 100)]);
    const copy = structuredClone(scene);
    refitScene(scene, 1920, 1080);
    assert.deepEqual(scene, copy);
  });
});
