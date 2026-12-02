"use client";

import { useCallback, useRef, useState } from "react";

import { textHeight, wrapText, type DesignNode, type Measure, type Scene, type TextNode } from "@/lib/design/scene";

export type Tool = "select" | "hand" | "rect" | "ellipse" | "line" | "pen" | "text";

const HISTORY_LIMIT = 200;

/**
 * The scene with undo and redo. Changes made while a drag is under way are
 * previews; the drag ends with one history entry for the whole gesture.
 */
export function useSceneHistory(initial: Scene) {
  const [scene, setSceneState] = useState(initial);
  // The stacks live in refs so undo and redo stay pure; `depth` re-renders
  // the controls when they change.
  const [depth, setDepth] = useState({ past: 0, future: 0 });
  const current = useRef(initial);
  const past = useRef<Scene[]>([]);
  const future = useRef<Scene[]>([]);
  const gestureStart = useRef<Scene | null>(null);

  const sync = useCallback(() => setDepth({ past: past.current.length, future: future.current.length }), []);

  const set = useCallback((next: Scene) => {
    current.current = next;
    setSceneState(next);
  }, []);

  const record = useCallback(
    (before: Scene) => {
      past.current = [...past.current.slice(-HISTORY_LIMIT + 1), before];
      future.current = [];
      sync();
    },
    [sync],
  );

  /** A finished change: recorded for undo. */
  const commit = useCallback(
    (update: (scene: Scene) => Scene) => {
      const before = current.current;
      const next = update(before);
      if (next === before) return;
      record(before);
      set(next);
    },
    [record, set],
  );

  /** A change during a drag. Call `begin` first and `end` when the pointer lifts. */
  const preview = useCallback((update: (scene: Scene) => Scene) => set(update(current.current)), [set]);

  const begin = useCallback(() => {
    gestureStart.current = current.current;
  }, []);

  const end = useCallback(() => {
    const start = gestureStart.current;
    gestureStart.current = null;
    if (start && start !== current.current) record(start);
  }, [record]);

  /** A change that should not be undone on its own, such as text heights after fonts load. */
  const silent = useCallback((update: (scene: Scene) => Scene) => set(update(current.current)), [set]);

  const undo = useCallback(() => {
    const previous = past.current.at(-1);
    if (!previous) return;
    past.current = past.current.slice(0, -1);
    future.current = [current.current, ...future.current];
    set(previous);
    sync();
  }, [set, sync]);

  const redo = useCallback(() => {
    const [next, ...rest] = future.current;
    if (!next) return;
    future.current = rest;
    past.current = [...past.current, current.current];
    set(next);
    sync();
  }, [set, sync]);

  return {
    scene,
    current,
    commit,
    preview,
    begin,
    end,
    silent,
    undo,
    redo,
    canUndo: depth.past > 0,
    canRedo: depth.future > 0,
  };
}

export type SceneHistory = ReturnType<typeof useSceneHistory>;

/** Replaces the nodes with the given ids. */
export function updateNodes(scene: Scene, ids: Iterable<string>, update: (node: DesignNode) => DesignNode): Scene {
  const set = new Set(ids);
  let changed = false;
  const nodes = scene.nodes.map((node) => {
    if (!set.has(node.id)) return node;
    const next = update(node);
    if (next !== node) changed = true;
    return next;
  });
  return changed ? { ...scene, nodes } : scene;
}

// Text measuring ----------------------------------------------------------------

let context: CanvasRenderingContext2D | null = null;

/** Measures text with a hidden canvas, in the same fonts the editor draws. */
export const measure: Measure = (text, font) => {
  if (typeof document === "undefined") {
    // No canvas outside the browser: estimate from the font size.
    const size = Number(/(\d+(?:\.\d+)?)px/.exec(font)?.[1] ?? 16);
    return text.length * size * 0.55;
  }
  if (!context) context = document.createElement("canvas").getContext("2d");
  if (!context) return text.length * 8;
  context.font = font;
  return context.measureText(text).width;
};

/** Sets a text node's height from its wrapped lines. */
export function layoutText(node: TextNode): TextNode {
  const height = textHeight(node, wrapText(node, measure).length);
  return Math.abs(height - node.height) < 0.01 ? node : { ...node, height };
}

export function relayout(node: DesignNode): DesignNode {
  return node.type === "text" ? layoutText(node) : node;
}
