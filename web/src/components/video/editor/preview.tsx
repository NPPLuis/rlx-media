"use client";

import { useEffect, useLayoutEffect, useRef, useState } from "react";

import { itemAt, sourceTime, type Clip, type TextItem, type Timeline, type Track } from "@/lib/video/timeline";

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
};

/**
 * The frame at the playhead. Every video track draws its current clip with a
 * media element of its own, kept in step with the editor's clock; earlier
 * tracks are drawn above later ones, like the export will.
 */
export function Preview({ brandId, timeline, width, height, time, playing, available }: Props) {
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

  return (
    <div ref={box} className="flex size-full items-center justify-center">
      <div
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
          if (item.type === "text") return <TextLayer key={track.id} item={item} scale={scale} z={i} />;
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

function TextLayer({ item, scale, z }: { item: TextItem; scale: number; z: number }) {
  const align = item.align ?? "center";
  return (
    <div
      className="pointer-events-none absolute leading-tight whitespace-pre-wrap"
      style={{
        left: `${item.x * 100}%`,
        top: `${item.y * 100}%`,
        // x and y are the centre of the text; align only lines the rows up.
        transform: "translate(-50%, -50%)",
        zIndex: z,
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
