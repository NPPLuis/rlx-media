// The picture that stands for a video in a list: the first thing it shows.

import type { Timeline } from "./timeline.ts";

/** The brand file on screen when the video starts, or the first one after that. */
export function firstPicture(timeline: Timeline): string | null {
  let first: { file: string; start: number } | null = null;
  for (const track of timeline.tracks) {
    if (track.kind !== "video" || track.hidden) continue;
    for (const item of track.items) {
      if (item.type !== "clip" || item.media === "audio") continue;
      // Earlier tracks are on top, so of two that start together the first one found is seen.
      if (first === null || item.start < first.start) first = { file: item.resource_id, start: item.start };
    }
  }
  return first?.file ?? null;
}
