"use client";

import { useCallback, useRef, useState } from "react";

const HISTORY_LIMIT = 200;

/**
 * A value with undo and redo. Changes made while a drag is under way are
 * previews; the drag ends with one history entry for the whole gesture.
 */
export function useHistory<T>(initial: T) {
  const [value, setValueState] = useState(initial);
  // The stacks live in refs so undo and redo stay pure; `depth` re-renders
  // the controls when they change.
  const [depth, setDepth] = useState({ past: 0, future: 0 });
  const current = useRef(initial);
  const past = useRef<T[]>([]);
  const future = useRef<T[]>([]);
  const gestureStart = useRef<T | null>(null);

  const sync = useCallback(() => setDepth({ past: past.current.length, future: future.current.length }), []);

  const set = useCallback((next: T) => {
    current.current = next;
    setValueState(next);
  }, []);

  const record = useCallback(
    (before: T) => {
      past.current = [...past.current.slice(-HISTORY_LIMIT + 1), before];
      future.current = [];
      sync();
    },
    [sync],
  );

  /** A finished change: recorded for undo. */
  const commit = useCallback(
    (update: (value: T) => T) => {
      const before = current.current;
      const next = update(before);
      if (next === before) return;
      record(before);
      set(next);
    },
    [record, set],
  );

  /** A change during a drag. Call `begin` first and `end` when the pointer lifts. */
  const preview = useCallback((update: (value: T) => T) => set(update(current.current)), [set]);

  const begin = useCallback(() => {
    gestureStart.current = current.current;
  }, []);

  const end = useCallback(() => {
    const start = gestureStart.current;
    gestureStart.current = null;
    if (start !== null && start !== current.current) record(start);
  }, [record]);

  const undo = useCallback(() => {
    const previous = past.current.at(-1);
    if (previous === undefined) return;
    past.current = past.current.slice(0, -1);
    future.current = [current.current, ...future.current];
    set(previous);
    sync();
  }, [set, sync]);

  const redo = useCallback(() => {
    const [next, ...rest] = future.current;
    if (next === undefined) return;
    future.current = rest;
    past.current = [...past.current, current.current];
    set(next);
    sync();
  }, [set, sync]);

  return { value, current, commit, preview, begin, end, undo, redo, canUndo: depth.past > 0, canRedo: depth.future > 0 };
}
