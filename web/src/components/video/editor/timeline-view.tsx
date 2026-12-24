"use client";

import { memo, useCallback, useLayoutEffect, useRef, type MouseEvent as ReactMouseEvent, type PointerEvent as ReactPointerEvent } from "react";

import { formatTime, rulerStep, type Item, type Timeline } from "@/lib/video/timeline";
import { cn } from "@/lib/utils";

import { TrackHeader, type TrackChange } from "./track-header";

const HEADER = "w-(--header)";
// The names of the tracks stand on the ground of what holds the timeline.
const ground = "bg-(--ground,var(--popover))";
// Room after the last item, so something can be added or moved past the end.
const TAIL = 10000;
// How far the pointer travels before a press on an item becomes a drag.
const DRAG_THRESHOLD = 4;

export type DragMode = "move" | "start" | "end";

/** A drag on an item: it starts, moves by `delta` milliseconds over a track, and ends. */
export type Gesture =
  | { phase: "start"; id: string; mode: DragMode }
  | { phase: "move"; id: string; mode: DragMode; trackId: string | null; delta: number }
  | { phase: "end" };

type Props = {
  timeline: Timeline;
  time: number;
  /** Pixels per second. */
  scale: number;
  selected: string | null;
  names: Map<string, string>;
  /** Where to find a picture of each file that has one. */
  pictures: Map<string, string>;
  available: Set<string>;
  editable: boolean;
  onSeek: (time: number) => void;
  onSelect: (id: string | null) => void;
  onGesture: (gesture: Gesture) => void;
  onTrack: (id: string, change: TrackChange) => void;
};

/** The tracks and their items on a time ruler, with the playhead. */
export function TimelineView({ timeline, time, scale, selected, names, pictures, available, editable, onSeek, onSelect, onGesture, onTrack }: Props) {
  const end = timeline.tracks.reduce((m, t) => t.items.reduce((n, i) => Math.max(n, i.end), m), 0);
  const length = Math.max(end + Math.max(TAIL, (400 / scale) * 1000), 30000);
  const width = (length / 1000) * scale;
  const lane = useRef<HTMLDivElement>(null);
  const scroller = useRef<HTMLDivElement>(null);

  // Zooming keeps the playhead where it was on screen.
  const shown = useRef({ scale, time });
  useLayoutEffect(() => {
    const element = scroller.current;
    const before = shown.current;
    shown.current = { scale, time };
    if (!element || before.scale === scale) return;
    const onScreen = (before.time / 1000) * before.scale - element.scrollLeft;
    element.scrollLeft = Math.max(0, (time / 1000) * scale - onScreen);
  }, [scale, time]);

  const timeAt = (clientX: number) => {
    const rect = lane.current?.getBoundingClientRect();
    if (!rect) return 0;
    return Math.max(0, Math.round(((clientX - rect.left) / scale) * 1000));
  };

  // Pressing on the ruler or an empty spot moves the playhead and drags it.
  const scrub = (event: ReactPointerEvent<HTMLElement>) => {
    if (event.button !== 0) return;
    const target = event.currentTarget;
    target.setPointerCapture(event.pointerId);
    onSeek(timeAt(event.clientX));
    const move = (e: PointerEvent) => onSeek(timeAt(e.clientX));
    const up = () => {
      target.removeEventListener("pointermove", move);
      target.removeEventListener("pointerup", up);
      target.removeEventListener("pointercancel", up);
    };
    target.addEventListener("pointermove", move);
    target.addEventListener("pointerup", up);
    target.addEventListener("pointercancel", up);
  };

  // On a touch screen a finger on an empty lane pans the timeline, so a tap
  // moves the playhead instead of a press. The ruler scrubs for every pointer.
  const pointerType = useRef("mouse");
  const tapLane = (event: ReactMouseEvent<HTMLElement>) => {
    if (pointerType.current !== "touch" || event.target !== event.currentTarget) return;
    onSelect(null);
    onSeek(timeAt(event.clientX));
  };

  // Item drags read the latest scale and callbacks through a ref, so the
  // memoised items do not re-render on every frame of playback.
  const live = useRef({ scale, editable, onGesture, onSelect });
  useLayoutEffect(() => {
    live.current = { scale, editable, onGesture, onSelect };
  });

  const press = useCallback((event: ReactPointerEvent<HTMLElement>, id: string, mode: DragMode) => {
    if (event.button !== 0) return;
    const { onSelect: select, editable: canEdit } = live.current;
    select(id);
    if (!canEdit) return;
    event.stopPropagation();
    // The item's element is replaced when it moves to another track, so the
    // drag listens on the window rather than capturing the pointer.
    const pointer = event.pointerId;
    const startX = event.clientX;
    let dragging = false;
    const move = (e: PointerEvent) => {
      if (e.pointerId !== pointer) return;
      const dx = e.clientX - startX;
      if (!dragging) {
        if (Math.abs(dx) < DRAG_THRESHOLD && mode === "move") {
          // A small vertical move is enough to change tracks.
          if (Math.abs(e.clientY - event.clientY) < DRAG_THRESHOLD * 2) return;
        }
        dragging = true;
        live.current.onGesture({ phase: "start", id, mode });
      }
      const over = mode === "move" ? trackUnder(e.clientX, e.clientY) : null;
      live.current.onGesture({ phase: "move", id, mode, trackId: over, delta: Math.round((dx / live.current.scale) * 1000) });
    };
    const up = (e: PointerEvent) => {
      if (e.pointerId !== pointer) return;
      window.removeEventListener("pointermove", move);
      window.removeEventListener("pointerup", up);
      window.removeEventListener("pointercancel", up);
      if (dragging) live.current.onGesture({ phase: "end" });
    };
    window.addEventListener("pointermove", move);
    window.addEventListener("pointerup", up);
    window.addEventListener("pointercancel", up);
  }, []);

  return (
    <div ref={scroller} className="overflow-x-auto overscroll-x-contain [--header:7rem] sm:[--header:9rem]">
      <div className="relative" style={{ width: `calc(var(--header) + ${width}px)` }}>
        <div className="flex">
          <div className={cn(HEADER, ground, "sticky left-0 z-20 shrink-0")} />
          <div
            ref={lane}
            className="relative h-7 shrink-0 cursor-col-resize touch-none select-none pointer-coarse:h-9"
            style={{ width }}
            onPointerDown={(e) => {
              onSelect(null);
              scrub(e);
            }}
          >
            <Ruler length={length} scale={scale} />
          </div>
        </div>

        {timeline.tracks.length === 0 && (
          <p className="sticky left-0 px-4 pt-3 pb-8 text-sm text-muted-foreground">
            Add a video, a sound or an image from the brand&apos;s files to start the timeline
          </p>
        )}

        {timeline.tracks.map((track) => (
          <div key={track.id} className="flex border-t">
            <div className={cn(HEADER, ground, "sticky left-0 z-20 flex shrink-0 items-center gap-2 border-r px-3")}>
              <TrackHeader track={track} editable={editable} onChange={onTrack} />
            </div>
            <div
              data-track={track.id}
              className={cn("relative h-14 shrink-0 touch-pan-x touch-pan-y", track.hidden && "opacity-50")}
              style={{ width }}
              onClick={tapLane}
              onPointerDown={(e) => {
                pointerType.current = e.pointerType;
                if (e.target !== e.currentTarget || e.pointerType === "touch") return;
                onSelect(null);
                scrub(e);
              }}
            >
              {track.items.map((item) => (
                <TimelineItem
                  key={item.id}
                  item={item}
                  scale={scale}
                  label={label(item, names)}
                  picture={item.type === "clip" ? pictures.get(item.resource_id) : undefined}
                  missing={item.type === "clip" && !available.has(item.resource_id)}
                  selected={item.id === selected}
                  editable={editable}
                  onSelect={onSelect}
                  onPress={press}
                />
              ))}
            </div>
          </div>
        ))}

        <div
          aria-hidden="true"
          className="pointer-events-none absolute top-0 bottom-0 z-10 w-0.5 -translate-x-px bg-primary before:absolute before:top-1 before:left-1/2 before:size-3 before:-translate-x-1/2 before:rounded-full before:bg-primary"
          style={{ left: `calc(var(--header) + ${(time / 1000) * scale}px)` }}
        />
      </div>
    </div>
  );
}

/** The ID of the track lane under a point, if any. */
function trackUnder(x: number, y: number): string | null {
  for (const element of document.elementsFromPoint(x, y)) {
    const lane = (element as HTMLElement).closest<HTMLElement>("[data-track]");
    if (lane) return lane.dataset.track ?? null;
  }
  return null;
}

function label(item: Item, names: Map<string, string>) {
  if (item.type === "text") return item.text;
  return names.get(item.resource_id) ?? "Missing file";
}

const TimelineItem = memo(function TimelineItem({
  item,
  scale,
  label,
  picture,
  missing,
  selected,
  editable,
  onSelect,
  onPress,
}: {
  item: Item;
  scale: number;
  label: string;
  /** What the clip shows, repeated along it like a strip of film. */
  picture?: string;
  missing: boolean;
  selected: boolean;
  editable: boolean;
  onSelect: (id: string) => void;
  onPress: (event: ReactPointerEvent<HTMLElement>, id: string, mode: DragMode) => void;
}) {
  const left = (item.start / 1000) * scale;
  const width = Math.max(4, ((item.end - item.start) / 1000) * scale);
  const transition = item.type === "clip" ? item.transition : undefined;
  const shown = missing ? "Missing file" : label;
  const length = formatTime(item.end - item.start, true);
  return (
    <button
      type="button"
      aria-pressed={selected}
      aria-label={`${shown} ${length}, from ${formatTime(item.start, true)} to ${formatTime(item.end, true)}${transition ? `, ${transition.kind} in over ${formatTime(transition.duration, true)}` : ""}`}
      onClick={() => onSelect(item.id)}
      onPointerDown={(e) => {
        // A finger on an item that is not selected pans the timeline; a tap selects it, and then it can be dragged.
        if (e.pointerType === "touch" && !selected) return;
        onPress(e, item.id, "move");
      }}
      className={cn(
        "group/item absolute inset-y-1 flex min-w-0 items-start overflow-hidden rounded-lg bg-secondary bg-repeat-x p-1 text-left select-none",
        "after:pointer-events-none after:absolute after:inset-0 after:rounded-lg after:inset-ring after:inset-ring-border after:transition-shadow",
        editable && "cursor-grab active:cursor-grabbing",
        editable && selected ? "touch-none" : "touch-pan-x touch-pan-y",
        selected && "after:inset-ring-3 after:inset-ring-primary",
        missing && "text-destructive",
      )}
      style={{ left, width, ...(picture && !missing && { backgroundImage: `url("${picture}")`, backgroundSize: "auto 100%" }) }}
    >
      {transition && (
        // Covers as much of the clip as its transition does.
        <span
          aria-hidden="true"
          className="absolute inset-y-0 left-0 border-r border-dashed border-foreground/50 bg-background/50"
          style={{ width: Math.min(width, (transition.duration / 1000) * scale) }}
        />
      )}
      <span className={cn("relative flex max-w-full min-w-0 items-baseline gap-1.5 rounded-sm px-1.5 text-xs", picture && !missing && "bg-popover", selected && "ml-2.5")}>
        <span className="truncate font-medium">{shown}</span>{" "}
        {width >= 128 && <span className="shrink-0 tabular-nums">{length}</span>}
      </span>
      {editable && width >= 24 && (
        <>
          <Handle side="start" selected={selected} onPress={(e) => onPress(e, item.id, "start")} />
          <Handle side="end" selected={selected} onPress={(e) => onPress(e, item.id, "end")} />
        </>
      )}
    </button>
  );
});

/** Trims an item at one of its ends. */
function Handle({ side, selected, onPress }: { side: "start" | "end"; selected: boolean; onPress: (event: ReactPointerEvent<HTMLElement>) => void }) {
  return (
    <span
      aria-hidden="true"
      className={cn(
        "absolute inset-y-0 z-10 flex w-2.5 cursor-ew-resize items-center justify-center bg-primary opacity-0 transition-opacity group-hover/item:opacity-100 pointer-coarse:w-4",
        side === "start" ? "left-0" : "right-0",
        selected && "opacity-100",
      )}
      onPointerDown={(e) => {
        if (e.pointerType !== "touch" || selected) onPress(e);
      }}
    >
      <span className="h-4 w-0.5 rounded-full bg-primary-foreground" />
    </span>
  );
}

function Ruler({ length, scale }: { length: number; scale: number }) {
  const step = rulerStep(scale) * 1000;
  const tick = step / 5;
  // A label every `step`, a small tick every fifth of it.
  return (
    <>
      {Array.from({ length: Math.floor(length / tick) + 1 }, (_, i) => (
        <span
          key={i}
          aria-hidden="true"
          className={cn("absolute bottom-0 w-px bg-border", i % 5 === 0 ? "h-3" : "h-1.5")}
          style={{ left: ((i * tick) / 1000) * scale }}
        />
      ))}
      {Array.from({ length: Math.floor(length / step) + 1 }, (_, i) => (
        <span
          key={i}
          aria-hidden="true"
          className="absolute top-1 pl-1 text-xs text-muted-foreground tabular-nums"
          style={{ left: ((i * step) / 1000) * scale }}
        >
          {formatTime(i * step)}
        </span>
      ))}
    </>
  );
}
