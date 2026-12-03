// The version history of a video project as the history page shows it. Plain
// data in and out, so `node --test` runs it.

import type { VersionSummary } from "../versions.ts";
import { ZOOM_LEVELS, formatTime } from "./timeline.ts";

/** A project version in a list: the shared fields plus the frame rate and the length. */
export type ProjectVersionSummary = VersionSummary & {
  project_id: string;
  fps: number;
  /** Where the version's last item ends, in milliseconds. */
  duration: number;
};

/** One project version with its timeline. */
export type ProjectVersion = ProjectVersionSummary & { document: Record<string, unknown> };

/**
 * The timeline zoom (pixels per second) that shows `duration` milliseconds in
 * `room` pixels: the closest level the editor offers, or the smallest one for
 * a video too long to fit.
 */
export function fitZoom(duration: number, room: number) {
  if (duration <= 0 || room <= 0) return ZOOM_LEVELS[ZOOM_LEVELS.length - 1];
  const fitting = ZOOM_LEVELS.filter((scale) => (duration / 1000) * scale <= room);
  return fitting.length > 0 ? fitting[fitting.length - 1] : ZOOM_LEVELS[0];
}

/** The frame and length of a version: "1080 × 1920, 30 frames per second, 0:15 long", or "empty". */
export function frameText(version: Pick<ProjectVersionSummary, "width" | "height" | "fps" | "duration">) {
  const length = version.duration > 0 ? `${formatTime(version.duration)} long` : "empty";
  return `${version.width} × ${version.height}, ${version.fps} frames per second, ${length}`;
}
