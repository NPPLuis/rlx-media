import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { designContext, designTools, runDesignTool, type DesignToolEnv } from "./assistant-tools.ts";
import type { DesignNode, Scene, TextNode } from "./scene.ts";

const rect: DesignNode = {
  id: "r1",
  name: "Rectangle 1",
  type: "rect",
  x: 10,
  y: 20,
  width: 100,
  height: 50,
  rotation: 0,
  opacity: 1,
  visible: true,
  locked: false,
  fill: "#ff0000",
  stroke: null,
  strokeWidth: 0,
  radius: 4,
};

const text: TextNode = {
  id: "t1",
  name: "Title",
  type: "text",
  x: 0,
  y: 0,
  width: 400,
  height: 48,
  rotation: 0,
  opacity: 1,
  visible: true,
  locked: false,
  text: "Spring sale",
  fontFamily: "sans",
  fontSize: 40,
  fontWeight: 600,
  lineHeight: 1.2,
  align: "left",
  fill: "#111111",
};

const locked: DesignNode = { ...rect, id: "l1", name: "Logo plate", locked: true };

const base: Scene = { width: 1080, height: 1080, background: "#ffffff", nodes: [rect, text, locked] };

function env(scene: Scene = base, extra: Partial<DesignToolEnv> = {}): DesignToolEnv {
  return {
    scene: () => scene,
    selection: () => ["r1"],
    brandId: "brand-1",
    defaults: { fill: "#0055ff", text: "#111111" },
    // One line per 20 characters, like a fixed-width measure.
    layoutText: (node) => ({ ...node, height: Math.ceil(node.text.length / 20) * node.fontSize * node.lineHeight }),
    listImages: async () => [{ id: "img-1", name: "logo.png" }],
    imageSize: async () => ({ width: 800, height: 400 }),
    ...extra,
  };
}

const run = (name: string, input: unknown, e = env()) => runDesignTool({ name, input }, e);

describe("designTools", () => {
  it("are valid for the AI service: unique names, object schemas, short descriptions", () => {
    const names = designTools.map((t) => t.name);
    assert.equal(new Set(names).size, names.length);
    for (const tool of designTools) {
      assert.match(tool.name, /^[a-zA-Z0-9_-]{1,64}$/);
      assert.ok(!tool.name.startsWith("mcp__"));
      assert.equal(tool.input_schema.type, "object");
      assert.ok(tool.description.length > 0 && tool.description.length <= 2048);
    }
    assert.ok(JSON.stringify(designTools).length < 256 * 1024);
  });
});

describe("get_design", () => {
  it("lists the artboard, the selection and the layers with the tools' property names", async () => {
    const result = await run("get_design", {});
    assert.equal(result.isError, false);
    assert.equal(result.scene, undefined);
    const design = JSON.parse(result.content);
    assert.equal(design.width, 1080);
    assert.deepEqual(design.selected, ["r1"]);
    assert.deepEqual(design.layers[0], {
      id: "r1",
      name: "Rectangle 1",
      type: "rectangle",
      x: 10,
      y: 20,
      width: 100,
      height: 50,
      fill: "#ff0000",
      stroke: null,
      corner_radius: 4,
    });
    assert.equal(design.layers[1].color, "#111111");
    assert.equal(design.layers[2].locked, true);
  });
});

describe("add_shape", () => {
  it("adds a rectangle on top, selected, with the brand default fill", async () => {
    const result = await run("add_shape", { shape: "rectangle", x: 0, y: 0, width: 200, height: 100 });
    assert.equal(result.isError, false, result.content);
    const node = result.scene!.nodes.at(-1)!;
    assert.equal(node.type, "rect");
    assert.equal(node.type === "rect" && node.fill, "#0055ff");
    assert.equal(node.name, "Rectangle 2");
    assert.deepEqual(result.selection, [node.id]);
    assert.match(result.content, new RegExp(node.id));
  });

  it("gives an outline a width", async () => {
    const result = await run("add_shape", { shape: "ellipse", x: 0, y: 0, width: 50, height: 50, fill: null, stroke: "#000000" });
    const node = result.scene!.nodes.at(-1)!;
    assert.ok(node.type === "ellipse" && node.fill === null && node.strokeWidth === 2);
  });

  const refused: [string, Record<string, unknown>, RegExp][] = [
    ["missing size", { shape: "rectangle", x: 0, y: 0 }, /width is required/],
    ["unknown shape", { shape: "star", x: 0, y: 0, width: 1, height: 1 }, /shape must be one of/],
    ["bad color", { shape: "rectangle", x: 0, y: 0, width: 1, height: 1, fill: "red" }, /fill must be a hex color/],
    ["zero width", { shape: "rectangle", x: 0, y: 0, width: 0, height: 1 }, /width must be a number/],
    ["radius on an ellipse", { shape: "ellipse", x: 0, y: 0, width: 1, height: 1, corner_radius: 3 }, /rectangles only/],
  ];
  for (const [name, input, want] of refused) {
    it(`refuses ${name}`, async () => {
      const result = await run("add_shape", input);
      assert.equal(result.isError, true);
      assert.match(result.content, want);
      assert.equal(result.scene, undefined);
    });
  }
});

describe("add_text", () => {
  it("adds text with defaults and lays it out", async () => {
    const result = await run("add_text", { text: "A headline that wraps over two lines", x: 40, y: 40, font_size: 50 });
    assert.equal(result.isError, false, result.content);
    const node = result.scene!.nodes.at(-1) as TextNode;
    assert.equal(node.width, 864);
    assert.equal(node.fill, "#111111");
    assert.equal(node.height, 2 * 50 * 1.2);
  });

  it("refuses blank text", async () => {
    const result = await run("add_text", { text: " ", x: 0, y: 0 });
    assert.equal(result.isError, true);
  });
});

describe("brand fonts", () => {
  const branded = env(base, { fonts: ["Inter", "Lora"], defaults: { fill: "#0055ff", text: "#111111", font: "Inter" } });

  it("starts a new text in the brand's first font", async () => {
    const result = await run("add_text", { text: "Hello", x: 0, y: 0 }, branded);
    assert.equal((result.scene!.nodes.at(-1) as TextNode).brandFont, "Inter");
  });

  it("keeps a new text in the family it names", async () => {
    const result = await run("add_text", { text: "Hello", x: 0, y: 0, font_family: "serif" }, branded);
    const node = result.scene!.nodes.at(-1) as TextNode;
    assert.equal(node.fontFamily, "serif");
    assert.equal(node.brandFont, undefined);
  });

  it("sets a brand font by name, in the brand's spelling", async () => {
    const result = await run("update_layers", { ids: ["t1"], changes: { brand_font: "lora" } }, branded);
    assert.equal(result.isError, false, result.content);
    assert.equal((result.scene!.nodes.find((n) => n.id === "t1") as TextNode).brandFont, "Lora");
  });

  it("takes a brand font away with null", async () => {
    const withFont = { ...base, nodes: [rect, { ...text, brandFont: "Inter" }, locked] };
    const result = await run("update_layers", { ids: ["t1"], changes: { brand_font: null } }, env(withFont, { fonts: ["Inter"] }));
    assert.equal(result.isError, false, result.content);
    assert.equal("brandFont" in (result.scene!.nodes.find((n) => n.id === "t1") as TextNode), false);
  });

  it("refuses a font the brand does not have", async () => {
    const result = await run("update_layers", { ids: ["t1"], changes: { brand_font: "Comic Sans" } }, branded);
    assert.equal(result.isError, true);
    assert.match(result.content, /brand_font must be one of "Inter", "Lora"/);
  });

  it("lists the fonts in the context", () => {
    assert.match(designContext("Post", base, [], ["Inter", "Lora"]), /The brand's fonts, for brand_font: "Inter", "Lora"\. New texts start in "Inter"/);
    assert.match(designContext("Post", base, []), /no fonts of its own/);
  });
});

describe("images", () => {
  it("lists the brand's images", async () => {
    const result = await run("list_brand_images", {});
    assert.deepEqual(JSON.parse(result.content), [{ resource_id: "img-1", name: "logo.png" }]);
  });

  it("says when the files cannot be loaded", async () => {
    const result = await run("list_brand_images", {}, env(base, { listImages: async () => null }));
    assert.equal(result.isError, true);
  });

  it("places an image centered in half the artboard, keeping its proportions", async () => {
    const result = await run("add_image", { resource_id: "img-1" });
    const node = result.scene!.nodes.at(-1)!;
    assert.ok(node.type === "image");
    assert.deepEqual([node.x, node.y, node.width, node.height], [270, 405, 540, 270]);
    assert.equal(node.name, "logo");
    assert.equal(node.type === "image" && node.brandId, "brand-1");
  });

  it("scales to a given width", async () => {
    const result = await run("add_image", { resource_id: "img-1", x: 0, y: 0, width: 200 });
    const node = result.scene!.nodes.at(-1)!;
    assert.deepEqual([node.x, node.y, node.width, node.height], [0, 0, 200, 100]);
  });

  it("refuses an image that is not the brand's", async () => {
    const result = await run("add_image", { resource_id: "other" });
    assert.equal(result.isError, true);
    assert.match(result.content, /no image file with the id other/);
  });
});

describe("update_layers", () => {
  it("changes shapes and text with their own properties", async () => {
    const result = await run("update_layers", { ids: ["r1"], changes: { x: 5, fill: "#00FF00", corner_radius: 10, stroke: "#000000" } });
    assert.equal(result.isError, false, result.content);
    const node = result.scene!.nodes[0];
    assert.ok(node.type === "rect");
    assert.deepEqual([node.x, node.fill, node.radius, node.stroke, node.strokeWidth], [5, "#00ff00", 10, "#000000", 2]);
  });

  it("lays text out again", async () => {
    const result = await run("update_layers", { ids: ["t1"], changes: { text: "x".repeat(60), color: "#ffffff" } });
    const node = result.scene!.nodes[1] as TextNode;
    assert.equal(node.height, 3 * 40 * 1.2);
    assert.equal(node.fill, "#ffffff");
  });

  it("unlocks and moves in one call", async () => {
    const result = await run("update_layers", { ids: ["l1"], changes: { locked: false, x: 0 } });
    assert.equal(result.isError, false, result.content);
    assert.equal(result.scene!.nodes[2].x, 0);
  });

  const refused: [string, Record<string, unknown>, RegExp][] = [
    ["an unknown id", { ids: ["nope"], changes: { x: 1 } }, /No layer has the id nope/],
    ["no changes", { ids: ["r1"], changes: {} }, /at least one property/],
    ["an unknown property", { ids: ["r1"], changes: { blur: 3 } }, /Unknown properties: blur/],
    ["text properties on a shape", { ids: ["r1"], changes: { font_size: 20 } }, /font_size does not apply/],
    ["fill on text", { ids: ["t1"], changes: { fill: "#000000" } }, /use color/],
    ["height on text", { ids: ["t1"], changes: { height: 10 } }, /height follows its text/],
    ["moving a locked layer", { ids: ["l1"], changes: { x: 1 } }, /is locked/],
    ["a bad opacity", { ids: ["r1"], changes: { opacity: 2 } }, /opacity must be a number from 0 to 1/],
  ];
  for (const [name, input, want] of refused) {
    it(`refuses ${name} and changes nothing`, async () => {
      const result = await run("update_layers", input);
      assert.equal(result.isError, true);
      assert.match(result.content, want);
      assert.equal(result.scene, undefined);
    });
  }

  it("lets a locked layer be hidden", async () => {
    const result = await run("update_layers", { ids: ["l1"], changes: { visible: false } });
    assert.equal(result.isError, false);
  });
});

describe("delete_layers", () => {
  it("deletes and drops them from the selection", async () => {
    const result = await run("delete_layers", { ids: ["r1"] });
    assert.deepEqual(result.scene!.nodes.map((n) => n.id), ["t1", "l1"]);
    assert.deepEqual(result.selection, []);
  });

  it("refuses locked layers", async () => {
    const result = await run("delete_layers", { ids: ["r1", "l1"] });
    assert.equal(result.isError, true);
    assert.match(result.content, /"Logo plate" is locked/);
  });
});

describe("arrange_layers", () => {
  const cases: [string, string[], string, string[]][] = [
    ["front", ["r1"], "front", ["t1", "l1", "r1"]],
    ["back", ["l1"], "back", ["l1", "r1", "t1"]],
    ["forward", ["r1"], "forward", ["t1", "r1", "l1"]],
    ["backward", ["t1"], "backward", ["t1", "r1", "l1"]],
    ["forward at the top", ["l1"], "forward", ["r1", "t1", "l1"]],
  ];
  for (const [name, ids, to, want] of cases) {
    it(name, async () => {
      const result = await run("arrange_layers", { ids, to });
      assert.deepEqual(result.scene!.nodes.map((n) => n.id), want);
    });
  }
});

describe("set_background and select_layers", () => {
  it("sets the background", async () => {
    const result = await run("set_background", { color: "#ABCDEF" });
    assert.equal(result.scene!.background, "#abcdef");
  });

  it("refuses a color name", async () => {
    assert.equal((await run("set_background", { color: "blue" })).isError, true);
  });

  it("selects known layers only", async () => {
    assert.deepEqual((await run("select_layers", { ids: ["t1"] })).selection, ["t1"]);
    assert.deepEqual((await run("select_layers", { ids: [] })).selection, []);
    assert.equal((await run("select_layers", { ids: ["x"] })).isError, true);
  });
});

describe("runDesignTool", () => {
  it("refuses an unknown tool and input that is not an object", async () => {
    assert.match((await run("draw_star", {})).content, /no tool named draw_star/);
    assert.equal((await run("get_design", [1, 2])).isError, true);
  });

  it("treats a missing input as empty", async () => {
    assert.equal((await runDesignTool({ name: "get_design", input: undefined }, env())).isError, false);
  });

  it("turns a failure inside the editor into an error result", async () => {
    const broken = env(base, {
      listImages: async () => {
        throw new Error("boom");
      },
    });
    const result = await run("list_brand_images", {}, broken);
    assert.deepEqual(result, { content: "The editor could not run this tool.", isError: true });
  });
});

describe("designContext", () => {
  it("names the design, its size and the selection", () => {
    const context = designContext("Spring post", base, ["t1"]);
    assert.match(context, /"Spring post": a 1080 by 1080 pixel artboard with the background #ffffff and 3 layers/);
    assert.match(context, /Selected: text "Title" \(t1\)/);
    assert.match(designContext("Empty", { ...base, nodes: [] }, []), /0 layers\.\nNothing is selected/);
  });
});
