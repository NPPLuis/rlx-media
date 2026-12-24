"use client";

import { useLayoutEffect, useMemo, useRef, useState } from "react";
import { ChevronLeftIcon, ChevronRightIcon } from "@/components/icons";

import { Button } from "@/components/ui/button";
import { Preview, picturesOf } from "@/components/video/editor/preview";
import { TimelineView } from "@/components/video/editor/timeline-view";
import type { Media } from "@/lib/video/api";
import { fitZoom } from "@/lib/video/history";
import { duration, formatTime, readTimeline } from "@/lib/video/timeline";

type Props = {
  brandId: string;
  document: Record<string, unknown>;
  width: number;
  height: number;
  /** The brand's files; clips using other files show as missing. Null when the list could not be read. */
  files: Media[] | null;
};

// The timeline's track names take 7rem, or 9rem from the sm breakpoint on.
const HEADER_PX = 144;
const STEP = 1000;

/**
 * A version's frame and timeline, read only. Pressing on the ruler or a lane
 * moves the playhead, and the frame shows that moment.
 */
export function VersionPreview({ brandId, document, width, height, files }: Props) {
  const timeline = useMemo(() => readTimeline(document), [document]);
  const total = duration(timeline);
  const [time, setTime] = useState(0);
  const names = useMemo(() => new Map((files ?? []).map((f) => [f.id, f.name])), [files]);
  const pictures = useMemo(() => picturesOf(brandId, files ?? []), [brandId, files]);
  // Without the list, nothing can be called missing.
  const available = useMemo(() => {
    if (files) return new Set(files.map((f) => f.id));
    const ids = new Set<string>();
    for (const t of timeline.tracks) for (const i of t.items) if (i.type === "clip") ids.add(i.resource_id);
    return ids;
  }, [files, timeline]);

  // The whole timeline fits the room it has, at the closest zoom the editor offers.
  const box = useRef<HTMLDivElement>(null);
  const [scale, setScale] = useState(() => fitZoom(total, 0));
  useLayoutEffect(() => {
    const element = box.current;
    if (!element) return;
    const measure = () => setScale(fitZoom(total, element.getBoundingClientRect().width - HEADER_PX - 16));
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, [total]);

  const seek = (to: number) => setTime(Math.max(0, Math.min(total, to)));
  const step = (by: number) => setTime((t) => Math.max(0, Math.min(total, t + by)));

  if (timeline.tracks.length === 0) {
    return <p className="text-sm text-muted-foreground">The timeline of this version is empty</p>;
  }

  return (
    <div ref={box} className="flex flex-col gap-3">
      <div className="surface h-64 p-5 sm:h-96">
        <Preview
          brandId={brandId}
          timeline={timeline}
          width={width}
          height={height}
          time={time}
          playing={false}
          available={available}
          selected={null}
          editable={false}
          onSelect={() => {}}
          onTextMove={() => {}}
        />
      </div>
      <div className="flex items-center gap-1">
        <Button variant="ghost" size="icon-sm" aria-label="Back one second" title="Back one second" disabled={time <= 0} onClick={() => step(-STEP)}>
          <ChevronLeftIcon />
        </Button>
        <Button variant="ghost" size="icon-sm" aria-label="Forward one second" title="Forward one second" disabled={time >= total} onClick={() => step(STEP)}>
          <ChevronRightIcon />
        </Button>
        <span aria-live="polite" className="text-xs text-muted-foreground tabular-nums">
          {formatTime(time, true)} of {formatTime(total, true)}
        </span>
      </div>
      <div className="surface overflow-hidden [--ground:var(--card)]">
        <TimelineView
          timeline={timeline}
          time={time}
          scale={scale}
          selected={null}
          names={names}
          pictures={pictures}
          available={available}
          editable={false}
          onSeek={seek}
          onSelect={() => {}}
          onGesture={() => {}}
          onTrack={() => {}}
        />
      </div>
    </div>
  );
}
