"use client";

import { memo, useRef, type PointerEvent as ReactPointerEvent } from "react";
import { AudioLinesIcon, FilmIcon, TypeIcon, type LucideIcon } from "lucide-react";

import { formatTime, type Item, type Timeline, type TrackKind } from "@/lib/video/timeline";
import { cn } from "@/lib/utils";

const kindIcons: Record<TrackKind, LucideIcon> = { video: FilmIcon, audio: AudioLinesIcon, text: TypeIcon };
const kindNames: Record<TrackKind, string> = { video: "Video track", audio: "Audio track", text: "Text track" };

/** Pixels per second of the timeline. */
export const SCALE = 80;
const HEADER = "w-(--header)";
// Room after the last item, so something can be added at the end.
const TAIL = 10000;

type Props = {
  timeline: Timeline;
  time: number;
  selected: string | null;
  names: Map<string, string>;
  available: Set<string>;
  onSeek: (time: number) => void;
  onSelect: (id: string | null) => void;
};

/** The tracks and their items on a time ruler, with the playhead. */
export function TimelineView({ timeline, time, selected, names, available, onSeek, onSelect }: Props) {
  const end = timeline.tracks.reduce((m, t) => t.items.reduce((n, i) => Math.max(n, i.end), m), 0);
  const length = Math.max(end + TAIL, 30000);
  const width = (length / 1000) * SCALE;
  const lane = useRef<HTMLDivElement>(null);

  const timeAt = (clientX: number) => {
    const rect = lane.current?.getBoundingClientRect();
    if (!rect) return 0;
    return Math.max(0, Math.round(((clientX - rect.left) / SCALE) * 1000));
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

  return (
    <div className="overflow-x-auto overscroll-x-contain [--header:6rem] sm:[--header:8rem]">
      <div className="relative" style={{ width: `calc(var(--header) + ${width}px)` }}>
        <div className="flex">
          <div className={cn(HEADER, "sticky left-0 z-20 shrink-0 bg-background")} />
          <div
            ref={lane}
            className="relative h-7 shrink-0 cursor-col-resize touch-none border-b select-none"
            style={{ width }}
            onPointerDown={(e) => {
              onSelect(null);
              scrub(e);
            }}
          >
            <Ruler length={length} />
          </div>
        </div>

        {timeline.tracks.length === 0 && (
          <p className="sticky left-0 px-4 py-6 text-sm text-muted-foreground">
            Add a video, a sound or an image from the brand&apos;s files to start the timeline
          </p>
        )}

        {timeline.tracks.map((track) => {
          const Icon = kindIcons[track.kind];
          return (
            <div key={track.id} className="flex border-b">
              <div className={cn(HEADER, "sticky left-0 z-20 flex shrink-0 items-center gap-2 border-r bg-background px-3")}>
                <Icon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
                <span className="truncate text-xs font-medium" title={`${kindNames[track.kind]}: ${track.name}`}>
                  {track.name}
                </span>
              </div>
              <div
                className="relative h-14 shrink-0 touch-none"
                style={{ width }}
                onPointerDown={(e) => {
                  if (e.target !== e.currentTarget) return;
                  onSelect(null);
                  scrub(e);
                }}
              >
                {track.items.map((item) => (
                  <TimelineItem
                    key={item.id}
                    item={item}
                    label={label(item, names)}
                    missing={item.type === "clip" && !available.has(item.resource_id)}
                    selected={item.id === selected}
                    onSelect={onSelect}
                  />
                ))}
              </div>
            </div>
          );
        })}

        <div
          aria-hidden="true"
          className="pointer-events-none absolute top-0 bottom-0 z-10 w-px bg-foreground"
          style={{ left: `calc(var(--header) + ${(time / 1000) * SCALE}px)` }}
        />
      </div>
    </div>
  );
}

function label(item: Item, names: Map<string, string>) {
  if (item.type === "text") return item.text;
  return names.get(item.resource_id) ?? "Missing file";
}

const TimelineItem = memo(function TimelineItem({
  item,
  label,
  missing,
  selected,
  onSelect,
}: {
  item: Item;
  label: string;
  missing: boolean;
  selected: boolean;
  onSelect: (id: string) => void;
}) {
  const left = (item.start / 1000) * SCALE;
  const width = Math.max(4, ((item.end - item.start) / 1000) * SCALE);
  return (
    <button
      type="button"
      aria-pressed={selected}
      aria-label={`${label}, ${formatTime(item.start, true)} to ${formatTime(item.end, true)}${missing ? ", the file is missing" : ""}`}
      onClick={() => onSelect(item.id)}
      className={cn(
        "absolute top-1.5 bottom-1.5 flex min-w-0 flex-col justify-center overflow-hidden rounded-md bg-muted px-2 text-left ring-1 ring-foreground/15 transition-colors outline-none hover:bg-accent focus-visible:ring-3 focus-visible:ring-ring/50",
        selected && "ring-2 ring-foreground",
        missing && "text-destructive",
      )}
      style={{ left, width }}
    >
      <span className="truncate text-xs font-medium">{missing ? "Missing file" : label}</span>
      <span className="truncate text-xs text-muted-foreground tabular-nums">{formatTime(item.end - item.start, true)}</span>
    </button>
  );
});

function Ruler({ length }: { length: number }) {
  const seconds = Math.ceil(length / 1000);
  // A label every five seconds, a tick every second.
  return (
    <>
      {Array.from({ length: seconds + 1 }, (_, s) => (
        <span
          key={s}
          aria-hidden="true"
          className={cn("absolute bottom-0 w-px bg-border", s % 5 === 0 ? "h-3" : "h-1.5")}
          style={{ left: s * SCALE }}
        />
      ))}
      {Array.from({ length: Math.floor(seconds / 5) + 1 }, (_, i) => (
        <span
          key={i}
          aria-hidden="true"
          className="absolute top-1 pl-1 text-xs text-muted-foreground tabular-nums"
          style={{ left: i * 5 * SCALE }}
        >
          {formatTime(i * 5000)}
        </span>
      ))}
    </>
  );
}
