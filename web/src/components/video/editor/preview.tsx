"use client";

import { useEffect, useLayoutEffect, useRef, useState, type PointerEvent as ReactPointerEvent } from "react";

import { fadeLevel, itemAt, sourceTime, type Clip, type TextItem, type Timeline, type Track } from "@/lib/video/timeline";
import { cn } from "@/lib/utils";

export const fileUrl = (brandId: string, resourceId: string) =>
  `/dashboard/brands/${encodeURIComponent(brandId)}/files/${encodeURIComponent(resourceId)}`;
export const thumbnailUrl = (brandId: string, resourceId: string) => `${fileUrl(brandId, resourceId)}/thumbnail`;

// How far a playing element may drift from the clock before it is moved back, in seconds.
const DRIFT = 0.25;

type Props = {
  brandId: string;
  timeline: Timeline;
  width: number;
  height: number;
  time: number;
  playing: boolean;
  /** Resource IDs the brand still has; other clips show as missing. */
  available: Set<string>;
  selected: string | null;
  editable: boolean;
  onSelect: (id: string) => void;
  /** A text dragged in the frame: where its centre is, as fractions of the frame. */
  onTextMove: (move: TextMove) => void;
};

export type TextMove = { phase: "start"; id: string } | { phase: "move"; id: string; x: number; y: number } | { phase: "end" };

/**
 * The frame at the playhead. Every video track draws its current clip with a
 * media element of its own, kept in step with the editor's clock; earlier
 * tracks are drawn above later ones, like the export will.
 */
export function Preview({ brandId, timeline, width, height, time, playing, available, selected, editable, onSelect, onTextMove }: Props) {
  const box = useRef<HTMLDivElement>(null);
  const [scale, setScale] = useState(0);

  // The frame keeps the project's proportions inside whatever room it has.
  useLayoutEffect(() => {
    const element = box.current;
    if (!element) return;
    const measure = () => {
      const r = element.getBoundingClientRect();
      setScale(Math.max(0, Math.min(r.width / width, r.height / height)));
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(element);
    return () => observer.disconnect();
  }, [width, height]);

  const layers = [...timeline.tracks].reverse();
  const frame = useRef<HTMLDivElement>(null);

  // A press on a text selects it; dragging moves its centre, keeping the
  // distance between the pointer and the centre it started with.
  const pressText = (event: ReactPointerEvent<HTMLElement>, item: TextItem) => {
    if (event.button !== 0) return;
    onSelect(item.id);
    const rect = frame.current?.getBoundingClientRect();
    if (!editable || !rect || rect.width === 0 || rect.height === 0) return;
    event.preventDefault();
    const target = event.currentTarget;
    target.setPointerCapture(event.pointerId);
    const grabX = (event.clientX - rect.left) / rect.width - item.x;
    const grabY = (event.clientY - rect.top) / rect.height - item.y;
    let moving = false;
    const move = (e: PointerEvent) => {
      if (!moving) {
        if (Math.hypot(e.clientX - event.clientX, e.clientY - event.clientY) < 3) return;
        moving = true;
        onTextMove({ phase: "start", id: item.id });
      }
      onTextMove({
        phase: "move",
        id: item.id,
        x: (e.clientX - rect.left) / rect.width - grabX,
        y: (e.clientY - rect.top) / rect.height - grabY,
      });
    };
    const up = () => {
      target.removeEventListener("pointermove", move);
      target.removeEventListener("pointerup", up);
      target.removeEventListener("pointercancel", up);
      if (moving) onTextMove({ phase: "end" });
    };
    target.addEventListener("pointermove", move);
    target.addEventListener("pointerup", up);
    target.addEventListener("pointercancel", up);
  };

  return (
    <div ref={box} className="flex size-full items-center justify-center">
      <div
        ref={frame}
        className="relative overflow-hidden bg-black"
        style={{ width: width * scale, height: height * scale }}
        role="img"
        aria-label="Preview of the frame at the playhead"
      >
        {layers.map((track, i) => {
          if (track.kind === "audio") {
            return <SoundTrack key={track.id} brandId={brandId} track={track} time={time} playing={playing} available={available} />;
          }
          if (track.hidden) return null;
          const item = itemAt(track.items, time);
          if (!item) return null;
          if (item.type === "text") {
            return (
              <TextLayer
                key={track.id}
                item={item}
                scale={scale}
                z={i}
                opacity={fadeLevel(item, time)}
                selected={item.id === selected}
                editable={editable}
                onPress={pressText}
              />
            );
          }
          if (!available.has(item.resource_id)) return null;
          if (item.media === "image") {
            return (
              // eslint-disable-next-line @next/next/no-img-element -- a brand file through the web server, sized by the frame
              <img
                key={track.id}
                src={fileUrl(brandId, item.resource_id)}
                alt=""
                className="absolute inset-0 size-full object-contain"
                style={{ zIndex: i }}
              />
            );
          }
          return (
            <ClipPlayer
              key={`${track.id}-${item.resource_id}`}
              brandId={brandId}
              clip={item}
              track={track}
              time={time}
              playing={playing}
              visual
              z={i}
            />
          );
        })}
      </div>
    </div>
  );
}

function SoundTrack({ brandId, track, time, playing, available }: { brandId: string; track: Track; time: number; playing: boolean; available: Set<string> }) {
  const item = itemAt(track.items, time);
  if (!item || item.type !== "clip" || !available.has(item.resource_id)) return null;
  return <ClipPlayer key={item.resource_id} brandId={brandId} clip={item} track={track} time={time} playing={playing} z={0} />;
}

/** One media element following the clock. */
function ClipPlayer({
  brandId,
  clip,
  track,
  time,
  playing,
  visual = false,
  z,
}: {
  brandId: string;
  clip: Clip;
  track: Track;
  time: number;
  playing: boolean;
  visual?: boolean;
  z: number;
}) {
  const ref = useRef<HTMLVideoElement & HTMLAudioElement>(null);

  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    const target = sourceTime(clip, time) / 1000;
    // HTML media plays at most at full volume; louder clips are louder only in the export.
    element.volume = Math.min(1, Math.max(0, clip.volume ?? 1));
    element.muted = !!track.muted;
    if (!playing) {
      if (!element.paused) element.pause();
      if (Math.abs(element.currentTime - target) > 0.02) element.currentTime = target;
      return;
    }
    if (element.paused) {
      element.currentTime = target;
      element.play().catch(() => {
        // Autoplay rules or a file that cannot be decoded: the clock goes on without it.
      });
    } else if (Math.abs(element.currentTime - target) > DRIFT) {
      element.currentTime = target;
    }
  }, [clip, track.muted, time, playing]);

  const src = fileUrl(brandId, clip.resource_id);
  if (!visual) return <audio ref={ref} src={src} preload="auto" />;
  return <video ref={ref} src={src} preload="auto" playsInline className="absolute inset-0 size-full object-contain" style={{ zIndex: z }} />;
}

function TextLayer({
  item,
  scale,
  z,
  opacity,
  selected,
  editable,
  onPress,
}: {
  item: TextItem;
  scale: number;
  z: number;
  opacity: number;
  selected: boolean;
  editable: boolean;
  onPress: (event: ReactPointerEvent<HTMLElement>, item: TextItem) => void;
}) {
  const align = item.align ?? "center";
  return (
    <div
      aria-hidden="true"
      onPointerDown={(e) => onPress(e, item)}
      className={cn(
        "absolute touch-none leading-tight whitespace-pre select-none",
        editable && "cursor-move",
        selected && "outline-2 outline-offset-2 outline-ring",
      )}
      style={{
        left: `${item.x * 100}%`,
        top: `${item.y * 100}%`,
        // x and y are the centre of the text; align only lines the rows up.
        transform: "translate(-50%, -50%)",
        zIndex: z,
        opacity,
        fontSize: item.size * scale,
        fontWeight: item.weight ?? 400,
        color: item.color,
        background: item.background,
        textAlign: align,
        padding: item.background ? `${0.15 * item.size * scale}px ${0.3 * item.size * scale}px` : undefined,
      }}
    >
      {item.text}
    </div>
  );
}
