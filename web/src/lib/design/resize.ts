// Refits a design's layers to another artboard size, for copies of a design
// made at another format. No React or DOM imports, so `node --test` runs it.

import type { DesignNode, Scene } from "./scene";

const round = (n: number) => Math.round(n * 100) / 100;

/** A box edge this close to the artboard's edge counts as touching it. */
const EDGE = 1;

type Axis = { pos: number; size: number; from: number; to: number };

/**
 * Where a box goes on one axis when it gets `size` long: the room left
 * around it is shared out as it was before, so a box against an edge stays
 * against it, a centered one stays centered and margins grow or shrink with
 * the room.
 */
function place({ pos, size, from, to }: Axis, next: number) {
  const before = pos;
  const after = from - (pos + size);
  if (before >= 0 && after >= 0 && before + after > 0) return ((to - next) * before) / (before + after);
  // A box that sticks out of the artboard keeps its center where it was, in proportion.
  const center = ((pos + size / 2) * to) / from;
  return center - next / 2;
}

const spans = (pos: number, size: number, from: number) => pos <= EDGE && pos + size >= from - EDGE;

/**
 * The scene at `width` by `height`. Layers keep their proportions and scale
 * by the smaller of the two size ratios, so everything still fits. Shapes
 * that run edge to edge stretch along that edge (a full background stays
 * full), and images that cover the artboard keep covering it.
 */
export function refitScene(scene: Scene, width: number, height: number): Scene {
  const sx = width / scene.width;
  const sy = height / scene.height;
  const s = Math.min(sx, sy);

  const nodes = scene.nodes.map((node): DesignNode => {
    const x: Axis = { pos: node.x, size: node.width, from: scene.width, to: width };
    const y: Axis = { pos: node.y, size: node.height, from: scene.height, to: height };
    const wide = spans(node.x, node.width, scene.width);
    const tall = spans(node.y, node.height, scene.height);

    let box: { x: number; y: number; width: number; height: number };
    let k = s;
    if (node.type === "text") {
      box = { x: place(x, node.width * s), y: place(y, node.height * s), width: node.width * s, height: node.height * s };
    } else if (node.type === "image") {
      // Images are drawn stretched to their box, so they only ever scale evenly.
      k = wide && tall ? Math.max(sx, sy) : wide ? sx : tall ? sy : s;
      const w = node.width * k;
      const h = node.height * k;
      box = {
        x: wide && tall ? ((node.x + node.width / 2) * width) / scene.width - w / 2 : wide ? node.x * sx : place(x, w),
        y: wide && tall ? ((node.y + node.height / 2) * height) / scene.height - h / 2 : tall ? node.y * sy : place(y, h),
        width: w,
        height: h,
      };
    } else {
      const w = wide ? node.width * sx : node.width * s;
      const h = tall ? node.height * sy : node.height * s;
      box = { x: wide ? node.x * sx : place(x, w), y: tall ? node.y * sy : place(y, h), width: w, height: h };
    }

    const moved = { ...node, x: round(box.x), y: round(box.y), width: round(box.width), height: round(box.height) };
    switch (moved.type) {
      case "text":
        return { ...moved, fontSize: Math.max(1, round(moved.fontSize * s)) };
      case "rect":
        return { ...moved, strokeWidth: round(moved.strokeWidth * s), radius: round(moved.radius * s) };
      case "ellipse":
      case "path":
        return { ...moved, strokeWidth: round(moved.strokeWidth * s) };
      default:
        return moved;
    }
  });

  return { width, height, background: scene.background, nodes };
}
