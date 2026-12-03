// Refits a video project's timeline to another frame size, for copies of a
// project made at another format. Plain data in and out, so `node --test` runs it.

import { MAX_TEXT_SIZE, MIN_TEXT_SIZE, type Timeline } from "./timeline.ts";

/**
 * The timeline for a frame of `to` instead of `from`. Clips need no change,
 * since the preview and the export fit every picture into the frame. Texts
 * keep their place as a fraction of the frame and scale by the smaller of the
 * two size ratios, so a line that fit across the old frame fits the new one.
 */
export function refitTimeline(
  timeline: Timeline,
  from: { width: number; height: number },
  to: { width: number; height: number },
): Timeline {
  const s = Math.min(to.width / from.width, to.height / from.height);
  return {
    tracks: timeline.tracks.map((track) => ({
      ...track,
      items: track.items.map((item) =>
        item.type === "text"
          ? { ...item, size: Math.min(MAX_TEXT_SIZE, Math.max(MIN_TEXT_SIZE, Math.round(item.size * s))) }
          : item,
      ),
    })),
  };
}
