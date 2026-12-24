// The document model of the design editor and the geometry that works on it.
// It is plain data so it can be saved as JSON by the designs service, and it
// has no React or DOM imports so it can be tested and reused for export.

import { fontKey } from "../brands/fonts.ts";

/** A hex color, or null for no paint. */
export type Paint = string | null;

type NodeBase = {
  id: string;
  name: string;
  /** Top-left corner of the unrotated box, in artboard pixels. */
  x: number;
  y: number;
  width: number;
  height: number;
  /** Degrees, clockwise, around the center of the box. */
  rotation: number;
  /** 0 to 1. */
  opacity: number;
  visible: boolean;
  locked: boolean;
};

export type RectNode = NodeBase & { type: "rect"; fill: Paint; stroke: Paint; strokeWidth: number; radius: number };
export type EllipseNode = NodeBase & { type: "ellipse"; fill: Paint; stroke: Paint; strokeWidth: number };

/**
 * A point of a path. Coordinates are fractions of the node's box (0 to 1), so
 * resizing the box reshapes the path. The handles are absolute in the same
 * fractional space; a corner point has none.
 */
export type PathPoint = { x: number; y: number; inX?: number; inY?: number; outX?: number; outY?: number };

export type PathNode = NodeBase & {
  type: "path";
  points: PathPoint[];
  closed: boolean;
  fill: Paint;
  stroke: Paint;
  strokeWidth: number;
};

export type FontFamily = "sans" | "serif" | "mono";
export type FontWeight = 100 | 200 | 300 | 400 | 500 | 600 | 700 | 800 | 900;
export type TextAlign = "left" | "center" | "right";

/** Text wraps to the box width; the height follows the text. */
export type TextNode = NodeBase & {
  type: "text";
  text: string;
  fontFamily: FontFamily;
  /**
   * A family from the brand's fonts, by name. It is drawn instead of
   * fontFamily wherever the brand has it; elsewhere, such as in the gallery
   * or in a brand without it, fontFamily is the fallback.
   */
  brandFont?: string;
  fontSize: number;
  fontWeight: FontWeight;
  lineHeight: number;
  align: TextAlign;
  fill: Paint;
};

/** An image from the brand's files. */
export type ImageNode = NodeBase & { type: "image"; brandId: string; resourceId: string };

export type DesignNode = RectNode | EllipseNode | PathNode | TextNode | ImageNode;
export type NodeType = DesignNode["type"];

/** What is saved as the design's document. Width and height are stored on the design itself. */
export type SceneDocument = { version: 1; background: string; nodes: DesignNode[] };

/** Everything that undo and redo cover. Nodes are bottom to top. */
export type Scene = { width: number; height: number; background: string; nodes: DesignNode[] };

export type Point = { x: number; y: number };
export type Box = { x: number; y: number; width: number; height: number };

export const fontStacks: Record<FontFamily, string> = {
  sans: '"Geist Design", "Geist", ui-sans-serif, system-ui, sans-serif',
  serif: 'Georgia, "Times New Roman", serif',
  mono: 'ui-monospace, "SF Mono", Menlo, monospace',
};

export const fontNames: Record<FontFamily, string> = { sans: "Geist", serif: "Serif", mono: "Mono" };

export function newId() {
  return typeof crypto !== "undefined" && "randomUUID" in crypto
    ? crypto.randomUUID()
    : Math.random().toString(36).slice(2) + Date.now().toString(36);
}

const typeNames: Record<NodeType, string> = {
  rect: "Rectangle",
  ellipse: "Ellipse",
  path: "Path",
  text: "Text",
  image: "Image",
};

/** "Rectangle 3": the next free number for a kind of node. */
export function nextName(nodes: DesignNode[], type: NodeType, base = typeNames[type]) {
  let n = 1;
  const names = new Set(nodes.map((node) => node.name));
  while (names.has(`${base} ${n}`)) n++;
  return `${base} ${n}`;
}

export function baseNode(nodes: DesignNode[], type: NodeType, box: Box, name?: string): NodeBase {
  return {
    id: newId(),
    name: name ?? nextName(nodes, type),
    ...box,
    rotation: 0,
    opacity: 1,
    visible: true,
    locked: false,
  };
}

/** Reads a saved document, keeping only what this version understands. */
export function readDocument(raw: unknown, width: number, height: number): Scene {
  const doc = (raw && typeof raw === "object" ? raw : {}) as Partial<SceneDocument>;
  const nodes = Array.isArray(doc.nodes) ? doc.nodes.filter(isNode) : [];
  const background = typeof doc.background === "string" && HEX.test(doc.background) ? doc.background : "#ffffff";
  return { width, height, background, nodes };
}

export function toDocument(scene: Scene): SceneDocument {
  return { version: 1, background: scene.background, nodes: scene.nodes };
}

const HEX = /^#[0-9a-fA-F]{6}$/;
const NODE_TYPES = new Set<NodeType>(["rect", "ellipse", "path", "text", "image"]);

function isNode(value: unknown): value is DesignNode {
  if (!value || typeof value !== "object") return false;
  const node = value as Partial<DesignNode>;
  return (
    typeof node.id === "string" &&
    NODE_TYPES.has(node.type as NodeType) &&
    [node.x, node.y, node.width, node.height].every((n) => typeof n === "number" && Number.isFinite(n))
  );
}

// Geometry ------------------------------------------------------------------

const rad = (deg: number) => (deg * Math.PI) / 180;

export function rotate(p: Point, deg: number, around: Point = { x: 0, y: 0 }): Point {
  if (!deg) return p;
  const a = rad(deg);
  const dx = p.x - around.x;
  const dy = p.y - around.y;
  return { x: around.x + dx * Math.cos(a) - dy * Math.sin(a), y: around.y + dx * Math.sin(a) + dy * Math.cos(a) };
}

export function center(box: Box): Point {
  return { x: box.x + box.width / 2, y: box.y + box.height / 2 };
}

/** The four corners of a node in artboard space, clockwise from the top left. */
export function corners(node: Box & { rotation: number }): Point[] {
  const c = center(node);
  return [
    { x: node.x, y: node.y },
    { x: node.x + node.width, y: node.y },
    { x: node.x + node.width, y: node.y + node.height },
    { x: node.x, y: node.y + node.height },
  ].map((p) => rotate(p, node.rotation, c));
}

/** The axis-aligned box around a set of points. */
export function boundsOf(points: Point[]): Box {
  const xs = points.map((p) => p.x);
  const ys = points.map((p) => p.y);
  const x = Math.min(...xs);
  const y = Math.min(...ys);
  return { x, y, width: Math.max(...xs) - x, height: Math.max(...ys) - y };
}

/** The axis-aligned box around nodes, rotation included. */
export function selectionBounds(nodes: DesignNode[]): Box | null {
  if (nodes.length === 0) return null;
  return boundsOf(nodes.flatMap(corners));
}

export function intersects(a: Box, b: Box) {
  return a.x < b.x + b.width && a.x + a.width > b.x && a.y < b.y + b.height && a.y + a.height > b.y;
}

/** The SVG path data of a path node, scaled to its box. */
export function pathData(points: PathPoint[], closed: boolean, width: number, height: number) {
  if (points.length === 0) return "";
  const X = (v: number) => round(v * width);
  const Y = (v: number) => round(v * height);
  const segment = (from: PathPoint, to: PathPoint) => {
    const c1x = from.outX ?? from.x;
    const c1y = from.outY ?? from.y;
    const c2x = to.inX ?? to.x;
    const c2y = to.inY ?? to.y;
    const curved = from.outX !== undefined || to.inX !== undefined;
    return curved
      ? ` C ${X(c1x)} ${Y(c1y)} ${X(c2x)} ${Y(c2y)} ${X(to.x)} ${Y(to.y)}`
      : ` L ${X(to.x)} ${Y(to.y)}`;
  };
  let d = `M ${X(points[0].x)} ${Y(points[0].y)}`;
  for (let i = 1; i < points.length; i++) d += segment(points[i - 1], points[i]);
  if (closed && points.length > 2) d += segment(points[points.length - 1], points[0]) + " Z";
  return d;
}

/** Absolute anchor and handle points, as drawn with the pen, become a path node's box and fractions. */
export function normalizePath(points: PathPoint[]): {
  box: Box;
  points: PathPoint[];
} {
  const all: Point[] = points.flatMap((p) => [
    { x: p.x, y: p.y },
    ...(p.inX !== undefined && p.inY !== undefined ? [{ x: p.inX, y: p.inY }] : []),
    ...(p.outX !== undefined && p.outY !== undefined ? [{ x: p.outX, y: p.outY }] : []),
  ]);
  const raw = boundsOf(all);
  // A straight horizontal or vertical line has no extent on one side; give it
  // one pixel so the fractions stay finite.
  const box = { ...raw, width: Math.max(raw.width, 1), height: Math.max(raw.height, 1) };
  if (raw.width < 1) box.x -= (1 - raw.width) / 2;
  if (raw.height < 1) box.y -= (1 - raw.height) / 2;
  const fx = (v: number) => (v - box.x) / box.width;
  const fy = (v: number) => (v - box.y) / box.height;
  return {
    box,
    points: points.map((p) => ({
      x: fx(p.x),
      y: fy(p.y),
      ...(p.inX !== undefined && p.inY !== undefined && { inX: fx(p.inX), inY: fy(p.inY) }),
      ...(p.outX !== undefined && p.outY !== undefined && { outX: fx(p.outX), outY: fy(p.outY) }),
    })),
  };
}

export function round(n: number, places = 2) {
  const f = 10 ** places;
  return Math.round(n * f) / f;
}

// Resizing --------------------------------------------------------------------

/** A resize handle: which edges it moves. -1 left or top, 1 right or bottom, 0 neither. */
export type Handle = { id: string; hx: -1 | 0 | 1; hy: -1 | 0 | 1 };

export const handles: Handle[] = [
  { id: "nw", hx: -1, hy: -1 },
  { id: "n", hx: 0, hy: -1 },
  { id: "ne", hx: 1, hy: -1 },
  { id: "e", hx: 1, hy: 0 },
  { id: "se", hx: 1, hy: 1 },
  { id: "s", hx: 0, hy: 1 },
  { id: "sw", hx: -1, hy: 1 },
  { id: "w", hx: -1, hy: 0 },
];

/**
 * Resizes one box by dragging a handle to `pointer`, keeping the opposite
 * side fixed in artboard space, rotation included. With `keepRatio` the box
 * keeps its proportions.
 */
export function resizeBox(start: Box & { rotation: number }, handle: Handle, pointer: Point, keepRatio: boolean): Box {
  const c = center(start);
  // The fixed point, in the box's own unrotated frame relative to its center.
  const anchorLocal = { x: (-handle.hx * start.width) / 2, y: (-handle.hy * start.height) / 2 };
  const anchor = rotate({ x: c.x + anchorLocal.x, y: c.y + anchorLocal.y }, start.rotation, c);
  // The pointer measured from the anchor, along the box's own axes.
  const v = rotate({ x: pointer.x - anchor.x, y: pointer.y - anchor.y }, -start.rotation);

  let width = handle.hx === 0 ? start.width : Math.max(1, v.x * handle.hx);
  let height = handle.hy === 0 ? start.height : Math.max(1, v.y * handle.hy);
  if (keepRatio && start.width > 0 && start.height > 0) {
    const ratio = start.width / start.height;
    if (handle.hx === 0) width = height * ratio;
    else if (handle.hy === 0) height = width / ratio;
    else if (width / height > ratio) height = width / ratio;
    else width = height * ratio;
  }

  // The new center sits half the new size away from the anchor, along the
  // handle's direction. For an edge handle the anchor is the middle of the
  // opposite edge, so the other axis stays centered on it.
  const offset = rotate({ x: (handle.hx * width) / 2, y: (handle.hy * height) / 2 }, start.rotation);
  const newCenter = { x: anchor.x + offset.x, y: anchor.y + offset.y };
  return { x: newCenter.x - width / 2, y: newCenter.y - height / 2, width, height };
}

/** Scales several boxes from one fixed point: used to resize a multiple selection. */
export function scaleBox(box: Box, from: Point, sx: number, sy: number): Box {
  return {
    x: from.x + (box.x - from.x) * sx,
    y: from.y + (box.y - from.y) * sy,
    width: Math.max(1, box.width * Math.abs(sx)),
    height: Math.max(1, box.height * Math.abs(sy)),
  };
}

// Snapping --------------------------------------------------------------------

export type Guide = { axis: "x" | "y"; at: number };

/**
 * Moves a box by at most `threshold` so one of its edges or its center lines
 * up with a target line. Returns the correction and the guides to draw.
 */
export function snap(box: Box, targets: { x: number[]; y: number[] }, threshold: number) {
  const pick = (values: number[], lines: number[]) => {
    let best: { delta: number; at: number } | null = null;
    for (const v of values) {
      for (const line of lines) {
        const delta = line - v;
        if (Math.abs(delta) <= threshold && (!best || Math.abs(delta) < Math.abs(best.delta))) best = { delta, at: line };
      }
    }
    return best;
  };
  const sx = pick([box.x, box.x + box.width / 2, box.x + box.width], targets.x);
  const sy = pick([box.y, box.y + box.height / 2, box.y + box.height], targets.y);
  const guides: Guide[] = [];
  if (sx) guides.push({ axis: "x", at: sx.at });
  if (sy) guides.push({ axis: "y", at: sy.at });
  return { dx: sx?.delta ?? 0, dy: sy?.delta ?? 0, guides };
}

/** The lines other things on the artboard offer to snap to. */
export function snapTargets(scene: Scene, exclude: Set<string>) {
  const x = [0, scene.width / 2, scene.width];
  const y = [0, scene.height / 2, scene.height];
  for (const node of scene.nodes) {
    if (exclude.has(node.id) || !node.visible) continue;
    const b = boundsOf(corners(node));
    x.push(b.x, b.x + b.width / 2, b.x + b.width);
    y.push(b.y, b.y + b.height / 2, b.y + b.height);
  }
  return { x, y };
}

// Text ------------------------------------------------------------------------

export type Measure = (text: string, font: string) => number;

type FontChoice = Pick<TextNode, "fontFamily" | "brandFont">;

/** The CSS font-family list of a text: its brand font first, when it has one, then the fallback. */
export function fontStack(node: FontChoice) {
  const fallback = fontStacks[node.fontFamily] ?? fontStacks.sans;
  return typeof node.brandFont === "string" && node.brandFont.trim() ? `"${fontKey(node.brandFont)}", ${fallback}` : fallback;
}

/**
 * The scene with every text in its fallback font, as people outside the brand
 * see it: the brand's font files are open only to its members.
 */
export function withoutBrandFonts(scene: Scene): Scene {
  return {
    ...scene,
    nodes: scene.nodes.map((node) => {
      if (node.type !== "text" || node.brandFont === undefined) return node;
      const next: TextNode = { ...node };
      delete next.brandFont;
      return next;
    }),
  };
}

export function fontCss(node: Pick<TextNode, "fontWeight" | "fontSize"> & FontChoice) {
  return `${node.fontWeight} ${node.fontSize}px ${fontStack(node)}`;
}

/** Breaks text into the lines it takes at the node's width. */
export function wrapText(node: Pick<TextNode, "text" | "width" | "fontWeight" | "fontSize" | "fontFamily" | "brandFont">, measure: Measure) {
  const font = fontCss(node);
  const lines: string[] = [];
  for (const paragraph of node.text.split("\n")) {
    const words = paragraph.split(/(\s+)/).filter((w) => w.length > 0);
    let line = "";
    for (const word of words) {
      const candidate = line + word;
      if (line && !/^\s+$/.test(word) && measure(candidate, font) > node.width) {
        lines.push(line.trimEnd());
        line = word.trimStart();
      } else {
        line = candidate;
      }
    }
    lines.push(line.trimEnd());
  }
  return lines;
}

export function textHeight(node: Pick<TextNode, "fontSize" | "lineHeight">, lineCount: number) {
  return Math.max(1, lineCount) * node.fontSize * node.lineHeight;
}
