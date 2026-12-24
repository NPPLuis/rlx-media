"use client";

import { useEffect, useId, useRef, useState, type PointerEvent as ReactPointerEvent } from "react";

import { formatOf } from "@/lib/design/formats";
import {
  baseNode,
  boundsOf,
  center,
  corners,
  fontStack,
  handles,
  intersects,
  normalizePath,
  resizeBox,
  rotate,
  scaleBox,
  selectionBounds,
  snap,
  snapTargets,
  type Box,
  type DesignNode,
  type Guide,
  type Handle,
  type PathPoint,
  type Point,
  type Scene,
  type TextNode,
} from "@/lib/design/scene";

import { NodeView } from "./node-view";
import { layoutText, updateNodes, type SceneHistory, type Tool } from "./state";

export type Viewport = { zoom: number; x: number; y: number };

export const MIN_ZOOM = 0.02;
export const MAX_ZOOM = 64;

/** What a new layer starts with. `font` is the brand family new texts use, when the brand has fonts. */
export type Defaults = { fill: string; stroke: string; text: string; font?: string };

type Props = {
  history: SceneHistory;
  selection: string[];
  onSelect: (ids: string[]) => void;
  tool: Tool;
  onTool: (tool: Tool) => void;
  viewport: Viewport;
  onViewport: (update: (v: Viewport) => Viewport) => void;
  editingId: string | null;
  onEdit: (id: string | null) => void;
  defaults: Defaults;
  /** True while the space bar is held: drag pans whatever the tool. */
  panning: boolean;
  readOnly: boolean;
};

type Gesture =
  | { kind: "pan"; start: Point; from: Viewport }
  | { kind: "marquee"; start: Point; additive: boolean; base: string[] }
  | { kind: "move"; start: Point; origin: Scene; ids: string[]; moved: boolean }
  | { kind: "resize"; handle: Handle; origin: Scene; ids: string[]; bounds: Box }
  | { kind: "rotate"; origin: Scene; id: string; center: Point; startAngle: number; startRotation: number }
  | { kind: "create"; type: "rect" | "ellipse" | "line" | "text"; start: Point; id: string }
  | { kind: "pen"; index: number };

const HANDLE = 8;
const ROTATE_OFFSET = 24;

export function Canvas({
  history,
  selection,
  onSelect,
  tool,
  onTool,
  viewport,
  onViewport,
  editingId,
  onEdit,
  defaults,
  panning,
  readOnly,
}: Props) {
  // Another design can still be in the document, hidden, with an artboard of another size.
  const clip = useId();
  const { scene } = history;
  const svg = useRef<SVGSVGElement>(null);
  const gesture = useRef<Gesture | null>(null);
  const [marquee, setMarquee] = useState<Box | null>(null);
  const [guides, setGuides] = useState<Guide[]>([]);
  const [pen, setPen] = useState<PathPoint[]>([]);
  const [hover, setHover] = useState<Point | null>(null);
  const [dragging, setDragging] = useState(false);

  const selected = scene.nodes.filter((n) => selection.includes(n.id));
  const effectiveTool: Tool = panning ? "hand" : tool;

  // Screen and artboard coordinates ---------------------------------------------

  const toWorld = (clientX: number, clientY: number): Point => {
    const rect = svg.current!.getBoundingClientRect();
    return { x: (clientX - rect.left - viewport.x) / viewport.zoom, y: (clientY - rect.top - viewport.y) / viewport.zoom };
  };
  const toScreen = (p: Point): Point => ({ x: p.x * viewport.zoom + viewport.x, y: p.y * viewport.zoom + viewport.y });

  // Wheel: scroll pans, pinch or Cmd/Ctrl zooms around the pointer. It needs a
  // non-passive listener to stop the page from zooming.
  useEffect(() => {
    const element = svg.current;
    if (!element) return;
    const onWheel = (event: WheelEvent) => {
      event.preventDefault();
      if (event.ctrlKey || event.metaKey) {
        const rect = element.getBoundingClientRect();
        const px = event.clientX - rect.left;
        const py = event.clientY - rect.top;
        onViewport((v) => {
          const zoom = Math.min(MAX_ZOOM, Math.max(MIN_ZOOM, v.zoom * Math.exp(-event.deltaY * 0.01)));
          return { zoom, x: px - ((px - v.x) / v.zoom) * zoom, y: py - ((py - v.y) / v.zoom) * zoom };
        });
      } else {
        onViewport((v) => ({ ...v, x: v.x - event.deltaX, y: v.y - event.deltaY }));
      }
    };
    element.addEventListener("wheel", onWheel, { passive: false });
    return () => element.removeEventListener("wheel", onWheel);
  }, [onViewport]);

  // Finishing a pen path ------------------------------------------------------------

  const finishPen = (closed: boolean) => {
    if (pen.length >= 2) {
      const { box, points } = normalizePath(pen);
      history.commit((s) => {
        const node: DesignNode = {
          ...baseNode(s.nodes, "path", box),
          type: "path",
          points,
          closed,
          fill: closed ? defaults.fill : null,
          stroke: defaults.stroke,
          strokeWidth: 2,
        };
        onSelect([node.id]);
        return { ...s, nodes: [...s.nodes, node] };
      });
      onTool("select");
    }
    setPen([]);
  };

  // Enter or Escape ends the pen path; Escape with nothing drawn leaves the tool.
  useEffect(() => {
    if (tool !== "pen") return;
    const onKey = (event: KeyboardEvent) => {
      if (event.key === "Enter") finishPen(false);
      else if (event.key === "Escape") {
        if (pen.length >= 2) finishPen(false);
        else {
          setPen([]);
          onTool("select");
        }
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });

  // Pointer handling ------------------------------------------------------------------

  const onPointerDown = (event: ReactPointerEvent<SVGSVGElement>) => {
    if (event.button === 1 || effectiveTool === "hand") {
      gesture.current = { kind: "pan", start: { x: event.clientX, y: event.clientY }, from: viewport };
      capture(event);
      return;
    }
    if (event.button !== 0 || readOnly) {
      if (readOnly && event.button === 0) {
        gesture.current = { kind: "pan", start: { x: event.clientX, y: event.clientY }, from: viewport };
        capture(event);
      }
      return;
    }
    if (editingId) onEdit(null);
    const p = toWorld(event.clientX, event.clientY);
    const target = event.target as Element;

    if (effectiveTool === "select") {
      const handleId = target.closest("[data-handle]")?.getAttribute("data-handle");
      if (handleId === "rotate" && selected.length === 1) {
        const c = center(selected[0]);
        history.begin();
        gesture.current = {
          kind: "rotate",
          origin: scene,
          id: selected[0].id,
          center: c,
          startAngle: Math.atan2(p.y - c.y, p.x - c.x),
          startRotation: selected[0].rotation,
        };
        capture(event);
        return;
      }
      const handle = handles.find((h) => h.id === handleId);
      if (handle) {
        history.begin();
        gesture.current = {
          kind: "resize",
          handle,
          origin: scene,
          ids: selected.map((n) => n.id),
          bounds: selectionBounds(selected)!,
        };
        capture(event);
        return;
      }

      const node = hitNode(target);
      if (node) {
        let ids = selection;
        if (event.shiftKey) {
          ids = selection.includes(node.id) ? selection.filter((id) => id !== node.id) : [...selection, node.id];
        } else if (!selection.includes(node.id)) {
          ids = [node.id];
        }
        onSelect(ids);
        if (ids.includes(node.id)) {
          history.begin();
          gesture.current = { kind: "move", start: p, origin: scene, ids, moved: false };
          capture(event);
        }
        return;
      }

      gesture.current = { kind: "marquee", start: p, additive: event.shiftKey, base: event.shiftKey ? selection : [] };
      if (!event.shiftKey) onSelect([]);
      capture(event);
      return;
    }

    if (effectiveTool === "pen") {
      if (pen.length >= 3 && distance(toScreen(pen[0]), toScreen(p)) < 8) {
        finishPen(true);
        return;
      }
      setPen((points) => [...points, { x: p.x, y: p.y }]);
      gesture.current = { kind: "pen", index: pen.length };
      capture(event);
      return;
    }

    if (effectiveTool === "rect" || effectiveTool === "ellipse" || effectiveTool === "line" || effectiveTool === "text") {
      history.begin();
      const id = createNode(effectiveTool, p);
      gesture.current = { kind: "create", type: effectiveTool, start: p, id };
      capture(event);
    }
  };

  const createNode = (type: "rect" | "ellipse" | "line" | "text", p: Point) => {
    let id = "";
    history.preview((s) => {
      const box = { x: p.x, y: p.y, width: 1, height: 1 };
      let node: DesignNode;
      if (type === "rect") {
        node = { ...baseNode(s.nodes, "rect", box), type: "rect", fill: defaults.fill, stroke: null, strokeWidth: 2, radius: 0 };
      } else if (type === "ellipse") {
        node = { ...baseNode(s.nodes, "ellipse", box), type: "ellipse", fill: defaults.fill, stroke: null, strokeWidth: 2 };
      } else if (type === "line") {
        node = {
          ...baseNode(s.nodes, "path", box, nextLineName(s)),
          type: "path",
          points: [
            { x: 0, y: 0 },
            { x: 1, y: 1 },
          ],
          closed: false,
          fill: null,
          stroke: defaults.stroke,
          strokeWidth: 4,
        };
      } else {
        const fontSize = Math.max(12, Math.round(Math.min(s.width, s.height) / 20));
        node = layoutText({
          ...baseNode(s.nodes, "text", { ...box, width: Math.round(s.width * 0.6) }),
          type: "text",
          text: "",
          fontFamily: "sans",
          ...(defaults.font && { brandFont: defaults.font }),
          fontSize,
          fontWeight: 500,
          lineHeight: 1.2,
          align: "left",
          fill: defaults.text,
        });
      }
      id = node.id;
      return { ...s, nodes: [...s.nodes, node] };
    });
    onSelect([id]);
    return id;
  };

  const onPointerMove = (event: ReactPointerEvent<SVGSVGElement>) => {
    const g = gesture.current;
    const p = toWorld(event.clientX, event.clientY);
    if (tool === "pen") setHover(p);
    if (!g) return;
    setDragging(true);

    switch (g.kind) {
      case "pan":
        onViewport(() => ({
          ...g.from,
          x: g.from.x + event.clientX - g.start.x,
          y: g.from.y + event.clientY - g.start.y,
        }));
        return;

      case "marquee": {
        const box = boundsOf([g.start, p]);
        setMarquee(box);
        const hit = scene.nodes.filter((n) => n.visible && !n.locked && intersects(boundsOf(corners(n)), box)).map((n) => n.id);
        onSelect([...new Set([...g.base, ...hit])]);
        return;
      }

      case "move": {
        let dx = p.x - g.start.x;
        let dy = p.y - g.start.y;
        if (event.shiftKey) {
          if (Math.abs(dx) > Math.abs(dy)) dy = 0;
          else dx = 0;
        }
        const moving = g.origin.nodes.filter((n) => g.ids.includes(n.id));
        const bounds = selectionBounds(moving)!;
        const snapped = event.altKey
          ? { dx: 0, dy: 0, guides: [] }
          : snap(
              { ...bounds, x: bounds.x + dx, y: bounds.y + dy },
              snapTargets(g.origin, new Set(g.ids)),
              6 / viewport.zoom,
            );
        setGuides(snapped.guides);
        dx += snapped.dx;
        dy += snapped.dy;
        g.moved = true;
        history.preview(() =>
          updateNodes(g.origin, g.ids, (n) => (n.locked ? n : { ...n, x: n.x + dx, y: n.y + dy })),
        );
        return;
      }

      case "resize": {
        const origins = g.origin.nodes.filter((n) => g.ids.includes(n.id));
        if (origins.length === 1) {
          const start = origins[0];
          const keepRatio = event.shiftKey !== (start.type === "image");
          const box = resizeBox(start, g.handle, p, keepRatio);
          history.preview(() =>
            updateNodes(g.origin, [start.id], (n) => {
              if (n.type === "text") {
                // Text reflows to the new width; its height follows the lines.
                return layoutText({ ...n, x: box.x, width: box.width, y: g.handle.hy === -1 ? box.y : n.y });
              }
              return { ...n, ...box };
            }),
          );
        } else {
          const b = g.bounds;
          const from = {
            x: g.handle.hx === -1 ? b.x + b.width : b.x,
            y: g.handle.hy === -1 ? b.y + b.height : b.y,
          };
          let sx = g.handle.hx === 0 ? 1 : Math.max(0.01, ((p.x - from.x) * g.handle.hx) / b.width);
          let sy = g.handle.hy === 0 ? 1 : Math.max(0.01, ((p.y - from.y) * g.handle.hy) / b.height);
          if (event.shiftKey) sx = sy = g.handle.hx === 0 ? sy : g.handle.hy === 0 ? sx : Math.max(sx, sy);
          // Every node scales away from the fixed side of the selection.
          history.preview(() =>
            updateNodes(g.origin, g.ids, (n) => {
              const box = scaleBox(n, from, sx, sy);
              return n.type === "text"
                ? layoutText({ ...n, ...box, fontSize: Math.max(1, Math.round(n.fontSize * sx * 10) / 10) })
                : { ...n, ...box };
            }),
          );
        }
        return;
      }

      case "rotate": {
        const angle = Math.atan2(p.y - g.center.y, p.x - g.center.x);
        let rotation = g.startRotation + ((angle - g.startAngle) * 180) / Math.PI;
        if (event.shiftKey) rotation = Math.round(rotation / 15) * 15;
        rotation = ((rotation % 360) + 360) % 360;
        history.preview(() => updateNodes(g.origin, [g.id], (n) => ({ ...n, rotation: Math.round(rotation * 10) / 10 })));
        return;
      }

      case "create": {
        let end = p;
        if (event.shiftKey) {
          if (g.type === "line") end = constrainAngle(g.start, p);
          else {
            const size = Math.max(Math.abs(p.x - g.start.x), Math.abs(p.y - g.start.y));
            end = { x: g.start.x + Math.sign(p.x - g.start.x || 1) * size, y: g.start.y + Math.sign(p.y - g.start.y || 1) * size };
          }
        }
        if (g.type === "line") {
          const { box, points } = normalizePath([g.start, end]);
          history.preview((s) => updateNodes(s, [g.id], (n) => (n.type === "path" ? { ...n, ...box, points } : n)));
        } else if (g.type === "text") {
          const width = Math.max(40, Math.abs(end.x - g.start.x));
          history.preview((s) =>
            updateNodes(s, [g.id], (n) => (n.type === "text" ? layoutText({ ...n, x: Math.min(g.start.x, end.x), width }) : n)),
          );
        } else {
          const box = boundsOf([g.start, end]);
          history.preview((s) => updateNodes(s, [g.id], (n) => ({ ...n, ...box, width: Math.max(1, box.width), height: Math.max(1, box.height) })));
        }
        return;
      }

      case "pen":
        // Dragging after placing a point pulls out smooth handles.
        setPen((points) =>
          points.map((pt, i) =>
            i === g.index && distance(toScreen(pt), toScreen(p)) > 3
              ? { ...pt, outX: p.x, outY: p.y, inX: 2 * pt.x - p.x, inY: 2 * pt.y - p.y }
              : pt,
          ),
        );
        return;
    }
  };

  const onPointerUp = (event: ReactPointerEvent<SVGSVGElement>) => {
    const g = gesture.current;
    gesture.current = null;
    setDragging(false);
    setMarquee(null);
    setGuides([]);
    release(event);
    if (!g) return;
    if (g.kind === "move" || g.kind === "resize" || g.kind === "rotate") history.end();
    if (g.kind === "create") {
      const node = history.current.current.nodes.find((n) => n.id === g.id);
      if (node && g.type !== "text" && node.width <= 2 && node.height <= 2) {
        // A click without a drag makes a shape of a sensible default size.
        const size = Math.round(Math.min(scene.width, scene.height) / 4);
        history.preview((s) =>
          updateNodes(s, [g.id], (n) =>
            n.type === "path"
              ? { ...n, width: size, height: 1, points: [{ x: 0, y: 0.5 }, { x: 1, y: 0.5 }] }
              : { ...n, x: n.x - size / 2, y: n.y - size / 2, width: size, height: size },
          ),
        );
      }
      history.end();
      onTool("select");
      if (g.type === "text") onEdit(g.id);
    }
  };

  const onDoubleClick = (event: React.MouseEvent) => {
    if (readOnly || tool !== "select") return;
    const node = hitNode(event.target as Element);
    if (node?.type === "text") {
      onSelect([node.id]);
      onEdit(node.id);
    }
  };

  const hitNode = (target: Element) => {
    const id = target.closest("[data-node-id]")?.getAttribute("data-node-id");
    const node = id ? scene.nodes.find((n) => n.id === id) : undefined;
    return node && !node.locked ? node : undefined;
  };

  // Overlay -------------------------------------------------------------------------

  const editing = editingId ? (scene.nodes.find((n) => n.id === editingId) as TextNode | undefined) : undefined;
  const single = selected.length === 1 ? selected[0] : null;
  const box = selected.length > 1 ? selectionBounds(selected) : null;
  const frame = single ? corners(single).map(toScreen) : box ? corners({ ...box, rotation: 0 }).map(toScreen) : null;
  const handleSpots =
    !readOnly && frame && !editing && !(single?.locked)
      ? handles
          .filter((h) => (single?.type === "text" ? h.hy === 0 : true))
          .map((h) => {
            const b = single ?? { ...box!, rotation: 0 };
            const c = center(b);
            const local = { x: c.x + (h.hx * b.width) / 2, y: c.y + (h.hy * b.height) / 2 };
            return { h, p: toScreen(rotate(local, b.rotation, c)) };
          })
      : [];
  const rotateSpot =
    single && !readOnly && !editing && !single.locked
      ? (() => {
          const c = center(single);
          const top = rotate({ x: c.x, y: single.y }, single.rotation, c);
          const s = toScreen(top);
          const dir = rotate({ x: 0, y: -ROTATE_OFFSET }, single.rotation);
          return { x: s.x + dir.x, y: s.y + dir.y, from: s };
        })()
      : null;

  const safeZone = readOnly ? undefined : formatOf(scene.width, scene.height)?.safeZone;

  const cursor =
    effectiveTool === "hand"
      ? dragging
        ? "grabbing"
        : "grab"
      : effectiveTool === "select"
        ? "default"
        : effectiveTool === "text"
          ? "text"
          : "crosshair";

  return (
    <div className="relative h-full w-full overflow-hidden">
      <svg
        ref={svg}
        className="block h-full w-full touch-none select-none"
        style={{ cursor }}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={onPointerUp}
        onPointerLeave={() => setHover(null)}
        onDoubleClick={onDoubleClick}
        role="application"
        aria-label="Design canvas"
      >
        <defs>
          <clipPath id={clip}>
            <rect width={scene.width} height={scene.height} />
          </clipPath>
        </defs>
        <g transform={`translate(${viewport.x} ${viewport.y}) scale(${viewport.zoom})`}>
          <rect width={scene.width} height={scene.height} fill="none" className="stroke-foreground/15" strokeWidth={1 / viewport.zoom} />
          <g id="artboard-content" clipPath={`url(#${clip})`}>
            <rect width={scene.width} height={scene.height} fill={scene.background} />
            {scene.nodes.map((node) => (
              <g key={node.id} style={editing?.id === node.id ? { opacity: 0 } : undefined}>
                <NodeView node={node} />
              </g>
            ))}
          </g>
        </g>

        {/* Everything below is drawn in screen pixels so it stays the same size at any zoom. */}
        {safeZone &&
          [safeZone.top, safeZone.bottom].map((y) => {
            const from = toScreen({ x: 0, y });
            const line = { x1: from.x, x2: toScreen({ x: scene.width, y }).x, y1: from.y, y2: from.y, strokeWidth: 1 };
            // Dark and light dashes in turn, so the line shows on any design.
            return (
              <g key={y} data-safe-zone pointerEvents="none">
                <line {...line} className="stroke-background" />
                <line {...line} className="stroke-foreground" strokeDasharray="4 4" />
              </g>
            );
          })}

        {guides.map((guide, i) => {
          const a = toScreen(guide.axis === "x" ? { x: guide.at, y: 0 } : { x: 0, y: guide.at });
          return guide.axis === "x" ? (
            <line key={i} x1={a.x} x2={a.x} y1={0} y2="100%" className="stroke-destructive" strokeWidth={1} />
          ) : (
            <line key={i} y1={a.y} y2={a.y} x1={0} x2="100%" className="stroke-destructive" strokeWidth={1} />
          );
        })}

        {selected.length > 1 &&
          selected.map((n) => (
            <polygon
              key={n.id}
              points={corners(n).map(toScreen).map((p) => `${p.x},${p.y}`).join(" ")}
              fill="none"
              className="stroke-primary/50"
              strokeWidth={1}
              pointerEvents="none"
            />
          ))}

        {frame && (
          <polygon
            points={frame.map((p) => `${p.x},${p.y}`).join(" ")}
            fill="none"
            className="stroke-primary"
            strokeWidth={1}
            pointerEvents="none"
          />
        )}

        {rotateSpot && (
          <g data-handle="rotate" style={{ cursor: "grab" }}>
            <line x1={rotateSpot.from.x} y1={rotateSpot.from.y} x2={rotateSpot.x} y2={rotateSpot.y} className="stroke-primary" strokeWidth={1} />
            <circle cx={rotateSpot.x} cy={rotateSpot.y} r={5} className="fill-background stroke-primary" strokeWidth={1} />
          </g>
        )}

        {handleSpots.map(({ h, p }) => (
          <rect
            key={h.id}
            data-handle={h.id}
            x={p.x - HANDLE / 2}
            y={p.y - HANDLE / 2}
            width={HANDLE}
            height={HANDLE}
            className="fill-background stroke-primary"
            strokeWidth={1}
            style={{ cursor: resizeCursor(h, single?.rotation ?? 0) }}
          />
        ))}

        {marquee && (
          <rect
            {...(() => {
              const a = toScreen({ x: marquee.x, y: marquee.y });
              return { x: a.x, y: a.y, width: marquee.width * viewport.zoom, height: marquee.height * viewport.zoom };
            })()}
            className="fill-primary/10 stroke-primary"
            strokeWidth={1}
            pointerEvents="none"
          />
        )}

        {pen.length > 0 && <PenPreview points={pen} hover={hover} toScreen={toScreen} />}
      </svg>

      {editing && (
        <TextEditor
          key={editing.id}
          node={editing}
          viewport={viewport}
          onChange={(text) => history.preview((s) => updateNodes(s, [editing.id], (n) => (n.type === "text" ? layoutText({ ...n, text }) : n)))}
          onBegin={() => history.begin()}
          onDone={() => {
            history.end();
            const node = history.current.current.nodes.find((n) => n.id === editing.id);
            // An empty text box is removed rather than left behind invisible.
            if (node?.type === "text" && node.text.trim() === "") {
              history.commit((s) => ({ ...s, nodes: s.nodes.filter((n) => n.id !== node.id) }));
              onSelect([]);
            }
            onEdit(null);
          }}
        />
      )}
    </div>
  );
}

function PenPreview({ points, hover, toScreen }: { points: PathPoint[]; hover: Point | null; toScreen: (p: Point) => Point }) {
  const s = points.map((p) => ({
    ...toScreen(p),
    out: p.outX !== undefined ? toScreen({ x: p.outX, y: p.outY! }) : undefined,
    in: p.inX !== undefined ? toScreen({ x: p.inX, y: p.inY! }) : undefined,
  }));
  let d = `M ${s[0].x} ${s[0].y}`;
  for (let i = 1; i < s.length; i++) {
    const a = s[i - 1];
    const b = s[i];
    d += a.out || b.in ? ` C ${(a.out ?? a).x} ${(a.out ?? a).y} ${(b.in ?? b).x} ${(b.in ?? b).y} ${b.x} ${b.y}` : ` L ${b.x} ${b.y}`;
  }
  const last = s[s.length - 1];
  const h = hover ? toScreen(hover) : null;
  return (
    <g pointerEvents="none">
      <path d={d} fill="none" className="stroke-primary" strokeWidth={1.5} />
      {h && <line x1={last.x} y1={last.y} x2={h.x} y2={h.y} className="stroke-primary/50" strokeWidth={1} strokeDasharray="4 4" />}
      {s.map((p, i) => (
        <g key={i}>
          {p.out && <line x1={p.x} y1={p.y} x2={p.out.x} y2={p.out.y} className="stroke-primary/60" strokeWidth={1} />}
          {p.in && <line x1={p.x} y1={p.y} x2={p.in.x} y2={p.in.y} className="stroke-primary/60" strokeWidth={1} />}
          <rect x={p.x - 3.5} y={p.y - 3.5} width={7} height={7} className={i === 0 ? "fill-primary" : "fill-background stroke-primary"} strokeWidth={1} />
        </g>
      ))}
    </g>
  );
}

/** An HTML text area laid over a text node while it is edited. */
function TextEditor({
  node,
  viewport,
  onChange,
  onBegin,
  onDone,
}: {
  node: TextNode;
  viewport: Viewport;
  onChange: (text: string) => void;
  onBegin: () => void;
  onDone: () => void;
}) {
  const area = useRef<HTMLTextAreaElement>(null);
  useEffect(() => {
    onBegin();
    area.current?.focus();
    area.current?.select();
    // Starting an edit once per mount is the point; the callbacks are stable enough.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);
  return (
    <textarea
      ref={area}
      aria-label="Text"
      value={node.text}
      onChange={(e) => onChange(e.target.value)}
      onBlur={onDone}
      onKeyDown={(e) => {
        e.stopPropagation();
        if (e.key === "Escape") area.current?.blur();
      }}
      spellCheck={false}
      className="absolute m-0 resize-none overflow-hidden border-0 bg-transparent p-0 outline-none ring-1 ring-primary"
      style={{
        left: viewport.x + node.x * viewport.zoom,
        top: viewport.y + node.y * viewport.zoom,
        width: node.width * viewport.zoom,
        height: Math.max(node.height, node.fontSize * node.lineHeight) * viewport.zoom,
        transform: `rotate(${node.rotation}deg)`,
        transformOrigin: "center",
        fontFamily: fontStack(node),
        fontSize: node.fontSize * viewport.zoom,
        fontWeight: node.fontWeight,
        lineHeight: node.lineHeight,
        textAlign: node.align,
        color: node.fill ?? "transparent",
        caretColor: node.fill ?? "currentColor",
        whiteSpace: "pre-wrap",
        overflowWrap: "normal",
        wordBreak: "normal",
      }}
    />
  );
}

function capture(event: ReactPointerEvent<SVGSVGElement>) {
  event.currentTarget.setPointerCapture(event.pointerId);
}

function release(event: ReactPointerEvent<SVGSVGElement>) {
  if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId);
}

function distance(a: Point, b: Point) {
  return Math.hypot(a.x - b.x, a.y - b.y);
}

function constrainAngle(from: Point, to: Point): Point {
  const angle = Math.atan2(to.y - from.y, to.x - from.x);
  const snapped = Math.round(angle / (Math.PI / 4)) * (Math.PI / 4);
  const length = distance(from, to);
  return { x: from.x + Math.cos(snapped) * length, y: from.y + Math.sin(snapped) * length };
}

function nextLineName(scene: Scene) {
  let n = 1;
  const names = new Set(scene.nodes.map((node) => node.name));
  while (names.has(`Line ${n}`)) n++;
  return `Line ${n}`;
}

const cursors = ["ns-resize", "nesw-resize", "ew-resize", "nwse-resize"];

function resizeCursor(h: Handle, rotation: number) {
  const base = Math.atan2(h.hy, h.hx) * (180 / Math.PI) + rotation;
  const index = Math.round((((base % 180) + 180) % 180) / 45) % 4;
  // 0° is east, which is a horizontal resize.
  return cursors[(index + 2) % 4];
}
