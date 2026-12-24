"use client";

import { Fragment, useEffect, useLayoutEffect, useRef, useState, type PointerEvent as ReactPointerEvent } from "react";

import {
  fadeLevel,
  itemAt,
  sourceTime,
  transitionAt,
  transitionLooks,
  type Clip,
  type Look,
  type TextItem,
  type Timeline,
  type Track,
} from "@/lib/video/timeline";
import type { Media } from "@/lib/video/api";
import { cn } from "@/lib/utils";
import "@/components/design/editor/design.css";

export const fileUrl = (brandId: string, resourceId: string) =>
  `/dashboard/brands/${encodeURIComponent(brandId)}/files/${encodeURIComponent(resourceId)}`;
export const thumbnailUrl = (brandId: string, resourceId: string) => `${fileUrl(brandId, resourceId)}/thumbnail`;

/** Where to find a picture of each file that has one: a frame of a video, or the image itself. */
export const picturesOf = (brandId: string, media: Media[]): Map<string, string> =>
  new Map(
    media.flatMap((m): [string, string][] =>
      m.kind === "video" && m.has_thumbnail ? [[m.id, thumbnailUrl(brandId, m.id)]] : m.kind === "image" ? [[m.id, fileUrl(brandId, m.id)]] : [],
    ),
  );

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
        className="relative overflow-hidden rounded-sm shadow-art"
        style={{ width: Math.round(width * scale), height: Math.round(height * scale) }}
        role="img"
        aria-label="Preview of the frame at the playhead"
      >
        {/* The black behind the pictures. It ends a pixel early, or a line of it would show where a picture ends between two pixels. */}
        <div className="absolute inset-px bg-black" />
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
          // During a transition the clip before it stays on its last frame
          // underneath, for the kinds that come from it.
          const state = transitionAt(track, time);
          const looks = state ? transitionLooks(state.kind, state.progress) : null;
          const previous = state?.previous && looks?.outgoing ? state.previous : null;
          return (
            <Fragment key={track.id}>
              {previous && (
                <ClipLayer
                  // The element that played the clip before keeps showing it, unless the same file comes in.
                  key={`${previous.resource_id}${previous.resource_id === item.resource_id ? "-out" : ""}`}
                  brandId={brandId}
                  clip={previous}
                  track={track}
                  time={previous.end - 1}
                  playing={false}
                  hold
                  available={available}
                  z={i}
                  look={looks?.outgoing ?? undefined}
                />
              )}
              <ClipLayer
                key={item.resource_id}
                brandId={brandId}
                clip={item}
                track={track}
                time={time}
                playing={playing}
                available={available}
                z={i}
                look={looks?.incoming}
              />
            </Fragment>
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

type LayerProps = {
  brandId: string;
  clip: Clip;
  track: Track;
  time: number;
  playing: boolean;
  /** Silent, on the frame at `time`: the clip before a transition. */
  hold?: boolean;
  available: Set<string>;
  z: number;
  look?: Look;
};

/** A clip on a video track: its picture, drawn with the look of a transition when one is playing. */
function ClipLayer({ available, ...props }: LayerProps) {
  const { brandId, clip, z, look } = props;
  if (!available.has(clip.resource_id)) return null;
  if (clip.media === "image") {
    return (
      // eslint-disable-next-line @next/next/no-img-element -- a brand file through the web server, sized by the frame
      <img src={fileUrl(brandId, clip.resource_id)} alt="" className="absolute inset-0 size-full object-contain" style={{ zIndex: z, ...look }} />
    );
  }
  return <ClipPlayer {...props} visual />;
}

/** One media element following the clock. */
function ClipPlayer({
  brandId,
  clip,
  track,
  time,
  playing,
  hold = false,
  visual = false,
  z,
  look,
}: Omit<LayerProps, "available"> & { visual?: boolean }) {
  const ref = useRef<HTMLVideoElement & HTMLAudioElement>(null);

  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    const target = sourceTime(clip, time) / 1000;
    // HTML media plays at most at full volume; louder clips are louder only in the export.
    element.volume = Math.min(1, Math.max(0, clip.volume ?? 1)) * fadeLevel(clip, time);
    element.muted = !!track.muted || hold;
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
  }, [clip, track.muted, hold, time, playing]);

  const src = fileUrl(brandId, clip.resource_id);
  if (!visual) return <audio ref={ref} src={src} preload="auto" />;
  return <video ref={ref} src={src} preload="auto" playsInline className="absolute inset-0 size-full object-contain" style={{ zIndex: z, ...look }} />;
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
        // The font of the exported file.
        fontFamily: '"Geist Design", sans-serif',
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
