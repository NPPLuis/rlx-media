// The design editor's actions as tools for the assistant: their definitions,
// sent to Claude with every message, and the code that runs a call against
// the scene. Plain data in and out, so the editor applies the result as one
// undoable change and the tests can run it with node.

import type { ToolCall, ToolDefinition } from "../ai/assistant.ts";
import {
  baseNode,
  round,
  type DesignNode,
  type EllipseNode,
  type FontFamily,
  type ImageNode,
  type RectNode,
  type Scene,
  type TextAlign,
  type TextNode,
} from "./scene.ts";

/** What a tool needs from the editor besides the scene. */
export type DesignToolEnv = {
  /** The scene as it is now; read after any wait, since the person may edit meanwhile. */
  scene: () => Scene;
  selection: () => string[];
  brandId: string;
  /** The colors the editor would use for a new shape or text, and the brand font a new text starts in. */
  defaults: { fill: string; text: string; font?: string };
  /** The names of the brand's font families. */
  fonts?: string[];
  /** Sets a text layer's height from its wrapped lines. */
  layoutText: (node: TextNode) => TextNode;
  /** The brand's image files; null when they cannot be loaded. */
  listImages: () => Promise<{ id: string; name: string }[] | null>;
  /** The natural size of a brand image. */
  imageSize: (resourceId: string) => Promise<{ width: number; height: number }>;
};

/** What a call did: the text for Claude, and the scene and selection to apply when it changed them. */
export type DesignToolResult = {
  content: string;
  isError: boolean;
  scene?: Scene;
  selection?: string[];
};

const MAX_COORD = 100_000;
const HEX = /^#[0-9a-fA-F]{6}$/;

const color = (description: string) => ({
  type: ["string", "null"],
  pattern: "^#[0-9a-fA-F]{6}$",
  description: `${description} A hex color like #1a2b3c, or null for none.`,
});

const geometry = {
  x: { type: "number", description: "Left edge, in artboard pixels from the artboard's left." },
  y: { type: "number", description: "Top edge, in artboard pixels from the artboard's top." },
  width: { type: "number", minimum: 1, description: "Width in pixels." },
  height: { type: "number", minimum: 1, description: "Height in pixels." },
};

const textProperties = {
  text: { type: "string", minLength: 1, maxLength: 5000, description: "The text. Use \\n for a new paragraph." },
  font_size: { type: "number", minimum: 1, maximum: 1000, description: "Font size in pixels." },
  font_weight: { type: "integer", enum: [100, 200, 300, 400, 500, 600, 700, 800, 900] },
  font_family: { type: "string", enum: ["sans", "serif", "mono"], description: "sans is Geist. The fallback when brand_font is set." },
  brand_font: {
    type: ["string", "null"],
    maxLength: 60,
    description: "One of the brand's fonts, by the name the context lists. It is drawn instead of font_family. null goes back to font_family.",
  },
  align: { type: "string", enum: ["left", "center", "right"] },
  line_height: { type: "number", minimum: 0.5, maximum: 5, description: "A multiple of the font size." },
  color: color("The text color."),
};

const changeProperties = {
  name: { type: "string", minLength: 1, maxLength: 100, description: "The layer's name in the layers list." },
  ...geometry,
  rotation: { type: "number", minimum: -360, maximum: 360, description: "Degrees, clockwise, around the center." },
  opacity: { type: "number", minimum: 0, maximum: 1 },
  visible: { type: "boolean" },
  locked: { type: "boolean", description: "A locked layer cannot be moved or changed until it is unlocked." },
  fill: color("Shapes only: the fill."),
  stroke: color("Shapes only: the outline."),
  stroke_width: { type: "number", minimum: 0, maximum: 1000, description: "Shapes only." },
  corner_radius: { type: "number", minimum: 0, description: "Rectangles only." },
  ...textProperties,
};

/** The tools the design editor offers the assistant. */
export const designTools: ToolDefinition[] = [
  {
    name: "get_design",
    description:
      "Read the open design: the artboard's size and background, which layers are selected, and every layer from bottom to top with its id, type, position, size and style. Read it before changing the design.",
    input_schema: { type: "object", properties: {} },
  },
  {
    name: "add_shape",
    description: "Add a rectangle or an ellipse on top of the other layers and select it.",
    input_schema: {
      type: "object",
      properties: {
        shape: { type: "string", enum: ["rectangle", "ellipse"] },
        ...geometry,
        fill: color("The fill. Defaults to a brand color."),
        stroke: color("The outline. Defaults to none."),
        stroke_width: { type: "number", minimum: 0, maximum: 1000 },
        corner_radius: { type: "number", minimum: 0, description: "Rectangles only." },
        opacity: { type: "number", minimum: 0, maximum: 1 },
        name: { type: "string", minLength: 1, maxLength: 100 },
      },
      required: ["shape", "x", "y", "width", "height"],
    },
  },
  {
    name: "add_text",
    description:
      "Add a text layer on top of the other layers and select it. The text wraps at the width; the height follows the text.",
    input_schema: {
      type: "object",
      properties: {
        ...textProperties,
        x: geometry.x,
        y: geometry.y,
        width: { ...geometry.width, description: "Where the text wraps. Defaults to 80% of the artboard." },
        name: { type: "string", minLength: 1, maxLength: 100 },
      },
      required: ["text", "x", "y"],
    },
  },
  {
    name: "list_brand_images",
    description: "List the brand's image files that can be placed on the artboard, newest first.",
    input_schema: { type: "object", properties: {} },
  },
  {
    name: "add_image",
    description:
      "Place one of the brand's images (from list_brand_images) on top of the other layers and select it. It keeps its proportions; without a width it fits inside half the artboard. Without x and y it is centered.",
    input_schema: {
      type: "object",
      properties: {
        resource_id: { type: "string", description: "The image file's id." },
        x: geometry.x,
        y: geometry.y,
        width: geometry.width,
        name: { type: "string", minLength: 1, maxLength: 100 },
      },
      required: ["resource_id"],
    },
  },
  {
    name: "update_layers",
    description:
      "Change layers. Every listed layer gets the same changes; properties that do not apply to a layer's type are refused. A locked layer only takes visible and locked unless the same call unlocks it. A text layer's height follows its text. Nothing changes when any part is refused.",
    input_schema: {
      type: "object",
      properties: {
        ids: { type: "array", items: { type: "string" }, minItems: 1, maxItems: 200 },
        changes: { type: "object", properties: changeProperties, additionalProperties: false },
      },
      required: ["ids", "changes"],
    },
  },
  {
    name: "delete_layers",
    description: "Delete layers. Locked layers are refused.",
    input_schema: {
      type: "object",
      properties: { ids: { type: "array", items: { type: "string" }, minItems: 1, maxItems: 200 } },
      required: ["ids"],
    },
  },
  {
    name: "arrange_layers",
    description: "Move layers in the stacking order: to the front (top), to the back, or one step forward or backward.",
    input_schema: {
      type: "object",
      properties: {
        ids: { type: "array", items: { type: "string" }, minItems: 1, maxItems: 200 },
        to: { type: "string", enum: ["front", "back", "forward", "backward"] },
      },
      required: ["ids", "to"],
    },
  },
  {
    name: "set_background",
    description: "Set the artboard's background color.",
    input_schema: {
      type: "object",
      properties: { color: { type: "string", pattern: "^#[0-9a-fA-F]{6}$", description: "A hex color like #ffffff." } },
      required: ["color"],
    },
  },
  {
    name: "select_layers",
    description: "Select layers in the editor so the person sees them highlighted. An empty list clears the selection.",
    input_schema: {
      type: "object",
      properties: { ids: { type: "array", items: { type: "string" }, maxItems: 200 } },
      required: ["ids"],
    },
  },
];

// Reading the input -----------------------------------------------------------------

type Input = Record<string, unknown>;

class Problems {
  list: string[] = [];
  add(message: string) {
    this.list.push(message);
  }
  get any() {
    return this.list.length > 0;
  }
  toString() {
    return this.list.join(" ");
  }
}

function asInput(value: unknown): Input | null {
  return value && typeof value === "object" && !Array.isArray(value) ? (value as Input) : null;
}

function number(input: Input, key: string, problems: Problems, min: number, max: number, required = false): number | undefined {
  const value = input[key];
  if (value === undefined) {
    if (required) problems.add(`${key} is required.`);
    return undefined;
  }
  if (typeof value !== "number" || !Number.isFinite(value) || value < min || value > max) {
    problems.add(`${key} must be a number from ${min} to ${max}.`);
    return undefined;
  }
  return value;
}

function paint(input: Input, key: string, problems: Problems): string | null | undefined {
  const value = input[key];
  if (value === undefined) return undefined;
  if (value === null) return null;
  if (typeof value !== "string" || !HEX.test(value)) {
    problems.add(`${key} must be a hex color like #1a2b3c, or null.`);
    return undefined;
  }
  return value.toLowerCase();
}

function string(input: Input, key: string, problems: Problems, max: number, required = false): string | undefined {
  const value = input[key];
  if (value === undefined) {
    if (required) problems.add(`${key} is required.`);
    return undefined;
  }
  if (typeof value !== "string" || !value.trim() || value.length > max) {
    problems.add(`${key} must be text of 1 to ${max} characters.`);
    return undefined;
  }
  return value;
}

function oneOf<T extends string | number>(input: Input, key: string, options: readonly T[], problems: Problems): T | undefined {
  const value = input[key];
  if (value === undefined) return undefined;
  if (!options.includes(value as T)) {
    problems.add(`${key} must be one of ${options.join(", ")}.`);
    return undefined;
  }
  return value as T;
}

function boolean(input: Input, key: string, problems: Problems): boolean | undefined {
  const value = input[key];
  if (value === undefined) return undefined;
  if (typeof value !== "boolean") {
    problems.add(`${key} must be true or false.`);
    return undefined;
  }
  return value;
}

/** Reads `ids`: known layers, each once. */
function layerIds(input: Input, scene: Scene, problems: Problems, allowEmpty = false): string[] {
  const value = input.ids;
  if (!Array.isArray(value) || value.some((id) => typeof id !== "string") || (!allowEmpty && value.length === 0)) {
    problems.add("ids must be a list of layer ids.");
    return [];
  }
  const known = new Set(scene.nodes.map((n) => n.id));
  const unknown = value.filter((id) => !known.has(id));
  if (unknown.length > 0) problems.add(`No layer has the id ${unknown.join(", ")}. Read the design for the current ids.`);
  return [...new Set(value as string[])];
}

function fail(message: string): DesignToolResult {
  return { content: message, isError: true };
}

// Describing the design ---------------------------------------------------------------

const typeNames: Record<DesignNode["type"], string> = {
  rect: "rectangle",
  ellipse: "ellipse",
  path: "path",
  text: "text",
  image: "image",
};

/** A layer as Claude reads it: rounded numbers and the tools' own property names. */
export function describeNode(node: DesignNode): Record<string, unknown> {
  const out: Record<string, unknown> = {
    id: node.id,
    name: node.name,
    type: typeNames[node.type],
    x: round(node.x),
    y: round(node.y),
    width: round(node.width),
    height: round(node.height),
  };
  if (node.rotation) out.rotation = round(node.rotation);
  if (node.opacity !== 1) out.opacity = round(node.opacity);
  if (!node.visible) out.visible = false;
  if (node.locked) out.locked = true;
  switch (node.type) {
    case "rect":
    case "ellipse":
    case "path":
      out.fill = node.fill;
      out.stroke = node.stroke;
      if (node.stroke) out.stroke_width = node.strokeWidth;
      if (node.type === "rect" && node.radius) out.corner_radius = node.radius;
      if (node.type === "path") {
        out.points = node.points.length;
        out.closed = node.closed;
      }
      break;
    case "text":
      out.text = node.text.length > 2000 ? `${node.text.slice(0, 2000)}…` : node.text;
      out.font_size = node.fontSize;
      out.font_weight = node.fontWeight;
      out.font_family = node.fontFamily;
      if (node.brandFont) out.brand_font = node.brandFont;
      out.align = node.align;
      out.line_height = node.lineHeight;
      out.color = node.fill;
      break;
    case "image":
      out.resource_id = node.resourceId;
      break;
  }
  return out;
}

/** What get_design returns. */
export function describeDesign(scene: Scene, selection: string[]): string {
  return JSON.stringify({
    width: scene.width,
    height: scene.height,
    background: scene.background,
    selected: selection.filter((id) => scene.nodes.some((n) => n.id === id)),
    layers: scene.nodes.map(describeNode),
  });
}

/** The short note on where the person is, sent with each message. */
export function designContext(name: string, scene: Scene, selection: string[], fonts: string[] = []): string {
  const selected = scene.nodes.filter((n) => selection.includes(n.id));
  const lines = [
    `The design editor is open on the design "${name}": a ${scene.width} by ${scene.height} pixel artboard with the background ${scene.background} and ${scene.nodes.length} ${scene.nodes.length === 1 ? "layer" : "layers"}.`,
    selected.length === 0
      ? "Nothing is selected."
      : `Selected: ${selected
          .slice(0, 50)
          .map((n) => `${typeNames[n.type]} "${n.name}" (${n.id})`)
          .join(", ")}${selected.length > 50 ? ` and ${selected.length - 50} more` : ""}.`,
    fonts.length === 0
      ? "The brand has no fonts of its own, so texts use font_family."
      : `The brand's fonts, for brand_font: ${fonts.map((f) => JSON.stringify(f)).join(", ")}. New texts start in ${JSON.stringify(fonts[0])}.`,
  ];
  return lines.join("\n");
}

// Running a call ----------------------------------------------------------------------

/** Runs one tool call. Never throws: a refused call explains itself to Claude. */
export async function runDesignTool(call: Pick<ToolCall, "name" | "input">, env: DesignToolEnv): Promise<DesignToolResult> {
  const input = asInput(call.input ?? {});
  if (!input) return fail("The input must be an object.");
  try {
    switch (call.name) {
      case "get_design":
        return { content: describeDesign(env.scene(), env.selection()), isError: false };
      case "add_shape":
        return addShape(input, env);
      case "add_text":
        return addText(input, env);
      case "list_brand_images":
        return await listImages(env);
      case "add_image":
        return await addImage(input, env);
      case "update_layers":
        return updateLayers(input, env);
      case "delete_layers":
        return deleteLayers(input, env);
      case "arrange_layers":
        return arrangeLayers(input, env);
      case "set_background":
        return setBackground(input, env);
      case "select_layers":
        return selectLayers(input, env);
      default:
        return fail(`The design editor has no tool named ${call.name}.`);
    }
  } catch {
    return fail("The editor could not run this tool.");
  }
}

function added(scene: Scene, node: DesignNode): DesignToolResult {
  return {
    content: `Added the ${typeNames[node.type]} "${node.name}" with the id ${node.id} on top and selected it.`,
    isError: false,
    scene: { ...scene, nodes: [...scene.nodes, node] },
    selection: [node.id],
  };
}

function addShape(input: Input, env: DesignToolEnv): DesignToolResult {
  const problems = new Problems();
  const shape = oneOf(input, "shape", ["rectangle", "ellipse"] as const, problems);
  if (input.shape === undefined) problems.add("shape is required.");
  const x = number(input, "x", problems, -MAX_COORD, MAX_COORD, true);
  const y = number(input, "y", problems, -MAX_COORD, MAX_COORD, true);
  const width = number(input, "width", problems, 1, MAX_COORD, true);
  const height = number(input, "height", problems, 1, MAX_COORD, true);
  const fill = paint(input, "fill", problems);
  const stroke = paint(input, "stroke", problems);
  const strokeWidth = number(input, "stroke_width", problems, 0, 1000);
  const radius = number(input, "corner_radius", problems, 0, MAX_COORD);
  const opacity = number(input, "opacity", problems, 0, 1);
  const name = string(input, "name", problems, 100);
  if (shape === "ellipse" && radius !== undefined) problems.add("corner_radius applies to rectangles only.");
  if (problems.any || !shape) return fail(problems.toString());

  const scene = env.scene();
  const type = shape === "rectangle" ? "rect" : "ellipse";
  const base = { ...baseNode(scene.nodes, type, { x: x!, y: y!, width: width!, height: height! }, name), opacity: opacity ?? 1 };
  const style = {
    fill: fill === undefined ? env.defaults.fill : fill,
    stroke: stroke ?? null,
    strokeWidth: strokeWidth ?? (stroke ? 2 : 0),
  };
  const node: RectNode | EllipseNode =
    type === "rect" ? { ...base, type, ...style, radius: radius ?? 0 } : { ...base, type, ...style };
  return added(scene, node);
}

type TextStyle = Partial<Pick<TextNode, "text" | "fontSize" | "fontWeight" | "fontFamily" | "align" | "lineHeight" | "fill">> & {
  /** null takes the brand font away. */
  brandFont?: string | null;
};

/** The brand family a brand_font names, spelled as the brand spells it; null for none. */
function brandFont(input: Input, fonts: string[], problems: Problems): string | null | undefined {
  const value = input.brand_font;
  if (value === undefined || value === null) return value;
  const found = typeof value === "string" ? fonts.find((f) => f.trim().toLowerCase() === value.trim().toLowerCase()) : undefined;
  if (!found) {
    problems.add(fonts.length === 0 ? "The brand has no fonts; use font_family." : `brand_font must be one of ${fonts.map((f) => JSON.stringify(f)).join(", ")}, or null.`);
    return undefined;
  }
  return found;
}

/** The text with its brand font taken away when the style says so. */
function applyTextStyle(node: TextNode, style: TextStyle): TextNode {
  const { brandFont: chosen, ...rest } = style;
  const next: TextNode = { ...node, ...rest };
  if (chosen === null) delete next.brandFont;
  else if (chosen !== undefined) next.brandFont = chosen;
  return next;
}

function readTextStyle(input: Input, problems: Problems, fonts: string[] = []): TextStyle {
  const style: TextStyle = {};
  const text = input.text;
  if (text !== undefined) {
    if (typeof text !== "string" || !text.trim() || text.length > 5000) problems.add("text must be text of 1 to 5000 characters.");
    else style.text = text;
  }
  style.fontSize = number(input, "font_size", problems, 1, 1000);
  style.fontWeight = oneOf(input, "font_weight", [100, 200, 300, 400, 500, 600, 700, 800, 900] as const, problems);
  style.fontFamily = oneOf<FontFamily>(input, "font_family", ["sans", "serif", "mono"], problems);
  style.brandFont = brandFont(input, fonts, problems);
  style.align = oneOf<TextAlign>(input, "align", ["left", "center", "right"], problems);
  style.lineHeight = number(input, "line_height", problems, 0.5, 5);
  const fill = paint(input, "color", problems);
  if (fill !== undefined) style.fill = fill;
  for (const key of Object.keys(style) as (keyof TextStyle)[]) if (style[key] === undefined) delete style[key];
  return style;
}

function addText(input: Input, env: DesignToolEnv): DesignToolResult {
  const problems = new Problems();
  if (input.text === undefined) problems.add("text is required.");
  const style = readTextStyle(input, problems, env.fonts);
  const x = number(input, "x", problems, -MAX_COORD, MAX_COORD, true);
  const y = number(input, "y", problems, -MAX_COORD, MAX_COORD, true);
  const width = number(input, "width", problems, 1, MAX_COORD);
  const name = string(input, "name", problems, 100);
  if (problems.any) return fail(problems.toString());

  const scene = env.scene();
  const box = { x: x!, y: y!, width: width ?? Math.round(scene.width * 0.8), height: 1 };
  // A text with only a family named is in that family; otherwise it starts in the brand's font, like the person's own.
  const font = style.brandFont !== undefined ? style.brandFont : style.fontFamily === undefined ? env.defaults.font : null;
  const node: TextNode = env.layoutText({
    ...baseNode(scene.nodes, "text", box, name),
    type: "text",
    text: style.text!,
    fontFamily: style.fontFamily ?? "sans",
    ...(font && { brandFont: font }),
    fontSize: style.fontSize ?? 48,
    fontWeight: style.fontWeight ?? 400,
    lineHeight: style.lineHeight ?? 1.2,
    align: style.align ?? "left",
    fill: style.fill === undefined ? env.defaults.text : style.fill,
  });
  return added(scene, node);
}

async function listImages(env: DesignToolEnv): Promise<DesignToolResult> {
  const images = await env.listImages();
  if (!images) return fail("The brand's files could not be loaded. Try again later.");
  if (images.length === 0) return { content: "The brand has no image files yet.", isError: false };
  const shown = images.slice(0, 200).map((image) => ({ resource_id: image.id, name: image.name }));
  const more = images.length > shown.length ? ` The ${images.length - shown.length} oldest are left out.` : "";
  return { content: JSON.stringify(shown) + more, isError: false };
}

async function addImage(input: Input, env: DesignToolEnv): Promise<DesignToolResult> {
  const problems = new Problems();
  const resourceId = string(input, "resource_id", problems, 100, true);
  const x = number(input, "x", problems, -MAX_COORD, MAX_COORD);
  const y = number(input, "y", problems, -MAX_COORD, MAX_COORD);
  const width = number(input, "width", problems, 1, MAX_COORD);
  const name = string(input, "name", problems, 100);
  if (problems.any) return fail(problems.toString());

  const images = await env.listImages();
  if (!images) return fail("The brand's files could not be loaded. Try again later.");
  const image = images.find((i) => i.id === resourceId);
  if (!image) return fail(`The brand has no image file with the id ${resourceId}. List the brand's images for the ids.`);
  const natural = await env.imageSize(image.id);

  const scene = env.scene();
  const scale = width
    ? width / natural.width
    : Math.min(1, (scene.width * 0.5) / natural.width, (scene.height * 0.5) / natural.height);
  const w = Math.max(1, Math.round(natural.width * scale));
  const h = Math.max(1, Math.round(natural.height * scale));
  const box = { x: x ?? Math.round((scene.width - w) / 2), y: y ?? Math.round((scene.height - h) / 2), width: w, height: h };
  const node: ImageNode = {
    ...baseNode(scene.nodes, "image", box, name ?? (image.name.replace(/\.[^.]+$/, "").slice(0, 60) || undefined)),
    type: "image",
    brandId: env.brandId,
    resourceId: image.id,
  };
  return added(scene, node);
}

const SHAPE_ONLY = ["fill", "stroke", "stroke_width"];
const TEXT_ONLY = ["text", "font_size", "font_weight", "font_family", "brand_font", "align", "line_height", "color"];
const KNOWN = new Set(Object.keys(changeProperties));

function updateLayers(input: Input, env: DesignToolEnv): DesignToolResult {
  const scene = env.scene();
  const problems = new Problems();
  const ids = layerIds(input, scene, problems);
  const changes = asInput(input.changes);
  if (!changes || Object.keys(changes).length === 0) problems.add("changes must name at least one property.");
  if (problems.any || !changes) return fail(problems.toString());

  const unknown = Object.keys(changes).filter((key) => !KNOWN.has(key));
  if (unknown.length > 0) problems.add(`Unknown properties: ${unknown.join(", ")}.`);

  const name = string(changes, "name", problems, 100);
  const x = number(changes, "x", problems, -MAX_COORD, MAX_COORD);
  const y = number(changes, "y", problems, -MAX_COORD, MAX_COORD);
  const width = number(changes, "width", problems, 1, MAX_COORD);
  const height = number(changes, "height", problems, 1, MAX_COORD);
  const rotation = number(changes, "rotation", problems, -360, 360);
  const opacity = number(changes, "opacity", problems, 0, 1);
  const visible = boolean(changes, "visible", problems);
  const locked = boolean(changes, "locked", problems);
  const fill = paint(changes, "fill", problems);
  const stroke = paint(changes, "stroke", problems);
  const strokeWidth = number(changes, "stroke_width", problems, 0, 1000);
  const radius = number(changes, "corner_radius", problems, 0, MAX_COORD);
  const text = readTextStyle(changes, problems, env.fonts);
  if (problems.any) return fail(problems.toString());

  const keys = Object.keys(changes);
  const byId = new Map(scene.nodes.map((n) => [n.id, n]));
  for (const id of ids) {
    const node = byId.get(id)!;
    const label = `${typeNames[node.type]} "${node.name}"`;
    if (node.locked && locked !== false && keys.some((k) => k !== "visible" && k !== "locked")) {
      problems.add(`The ${label} is locked; unlock it in the same call to change it.`);
    }
    if (node.type === "text") {
      const wrong = keys.filter((k) => SHAPE_ONLY.includes(k) || k === "corner_radius" || k === "height");
      if (wrong.length > 0) {
        problems.add(
          `${wrong.join(", ")} ${wrong.length === 1 ? "does" : "do"} not apply to the ${label}: use color for its color; its height follows its text.`,
        );
      }
    } else {
      const wrong = keys.filter((k) => TEXT_ONLY.includes(k) || (k === "corner_radius" && node.type !== "rect"));
      if (node.type === "image") wrong.push(...keys.filter((k) => SHAPE_ONLY.includes(k)));
      if (wrong.length > 0) problems.add(`${wrong.join(", ")} ${wrong.length === 1 ? "does" : "do"} not apply to the ${label}.`);
    }
  }
  if (problems.any) return fail(problems.toString());

  const nodes = scene.nodes.map((node) => {
    if (!ids.includes(node.id)) return node;
    let next: DesignNode = {
      ...node,
      ...(name !== undefined && { name }),
      ...(x !== undefined && { x }),
      ...(y !== undefined && { y }),
      ...(width !== undefined && { width }),
      ...(height !== undefined && { height }),
      ...(rotation !== undefined && { rotation }),
      ...(opacity !== undefined && { opacity }),
      ...(visible !== undefined && { visible }),
      ...(locked !== undefined && { locked }),
    };
    if (next.type === "rect" || next.type === "ellipse" || next.type === "path") {
      next = {
        ...next,
        ...(fill !== undefined && { fill }),
        ...(stroke !== undefined && { stroke }),
        ...(strokeWidth !== undefined && { strokeWidth }),
      };
      // An outline added without a width would not show.
      if (stroke && strokeWidth === undefined && next.strokeWidth === 0) next = { ...next, strokeWidth: 2 };
      if (next.type === "rect" && radius !== undefined) next = { ...next, radius };
    }
    if (next.type === "text") next = env.layoutText(applyTextStyle(next, text));
    return next;
  });
  const names = ids.map((id) => `"${byId.get(id)!.name}"`).join(", ");
  return { content: `Changed ${names}.`, isError: false, scene: { ...scene, nodes } };
}

function deleteLayers(input: Input, env: DesignToolEnv): DesignToolResult {
  const scene = env.scene();
  const problems = new Problems();
  const ids = layerIds(input, scene, problems);
  if (problems.any) return fail(problems.toString());
  const locked = scene.nodes.filter((n) => ids.includes(n.id) && n.locked);
  if (locked.length > 0) {
    return fail(`${locked.map((n) => `"${n.name}"`).join(", ")} ${locked.length === 1 ? "is" : "are"} locked; unlock first.`);
  }
  const selection = env.selection().filter((id) => !ids.includes(id));
  return {
    content: `Deleted ${ids.length} ${ids.length === 1 ? "layer" : "layers"}.`,
    isError: false,
    scene: { ...scene, nodes: scene.nodes.filter((n) => !ids.includes(n.id)) },
    selection,
  };
}

function arrangeLayers(input: Input, env: DesignToolEnv): DesignToolResult {
  const scene = env.scene();
  const problems = new Problems();
  const ids = layerIds(input, scene, problems);
  const to = oneOf(input, "to", ["front", "back", "forward", "backward"] as const, problems);
  if (input.to === undefined) problems.add("to is required.");
  if (problems.any || !to) return fail(problems.toString());

  let nodes: DesignNode[];
  if (to === "front" || to === "back") {
    const chosen = scene.nodes.filter((n) => ids.includes(n.id));
    const rest = scene.nodes.filter((n) => !ids.includes(n.id));
    nodes = to === "front" ? [...rest, ...chosen] : [...chosen, ...rest];
  } else {
    // The same stepping as the editor's own commands.
    nodes = [...scene.nodes];
    const indexes = nodes.map((n, i) => (ids.includes(n.id) ? i : -1)).filter((i) => i >= 0);
    for (const i of to === "forward" ? [...indexes].reverse() : indexes) {
      const j = to === "forward" ? i + 1 : i - 1;
      if (j < 0 || j >= nodes.length || ids.includes(nodes[j].id)) continue;
      [nodes[i], nodes[j]] = [nodes[j], nodes[i]];
    }
  }
  const order = nodes.map((n) => `"${n.name}"`).join(", ");
  return { content: `Moved. The order from bottom to top is now ${order}.`, isError: false, scene: { ...scene, nodes } };
}

function setBackground(input: Input, env: DesignToolEnv): DesignToolResult {
  const value = input.color;
  if (typeof value !== "string" || !HEX.test(value)) return fail("color must be a hex color like #ffffff.");
  const scene = env.scene();
  return { content: `The background is now ${value.toLowerCase()}.`, isError: false, scene: { ...scene, background: value.toLowerCase() } };
}

function selectLayers(input: Input, env: DesignToolEnv): DesignToolResult {
  const scene = env.scene();
  const problems = new Problems();
  const ids = layerIds(input, scene, problems, true);
  if (problems.any) return fail(problems.toString());
  return {
    content: ids.length === 0 ? "Cleared the selection." : `Selected ${ids.length} ${ids.length === 1 ? "layer" : "layers"}.`,
    isError: false,
    selection: ids,
  };
}
