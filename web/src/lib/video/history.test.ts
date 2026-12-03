import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { fitZoom, frameText } from "./history.ts";
import { ZOOM_LEVELS } from "./timeline.ts";

describe("fitZoom", () => {
  const cases: { name: string; duration: number; room: number; want: number }[] = [
    { name: "short video gets the largest level that fits", duration: 5000, room: 800, want: 160 },
    { name: "exact fit counts", duration: 10000, room: 800, want: 80 },
    { name: "a minute in a phone-wide room", duration: 60000, room: 300, want: 5 },
    { name: "too long for any level falls back to the smallest", duration: 4 * 60 * 60 * 1000, room: 800, want: ZOOM_LEVELS[0] },
    { name: "an empty timeline shows the largest level", duration: 0, room: 800, want: ZOOM_LEVELS.at(-1)! },
    { name: "no room yet shows the largest level", duration: 5000, room: 0, want: ZOOM_LEVELS.at(-1)! },
  ];
  for (const c of cases) {
    it(c.name, () => assert.equal(fitZoom(c.duration, c.room), c.want));
  }
});

describe("frameText", () => {
  it("names the frame, the rate and the length", () => {
    assert.equal(frameText({ width: 1080, height: 1920, fps: 30, duration: 15000 }), "1080 × 1920, 30 frames per second, 0:15 long");
  });
  it("says when the timeline is empty", () => {
    assert.equal(frameText({ width: 1920, height: 1080, fps: 25, duration: 0 }), "1920 × 1080, 25 frames per second, empty");
  });
  it("counts hours", () => {
    assert.equal(frameText({ width: 1280, height: 720, fps: 60, duration: 3_725_000 }), "1280 × 720, 60 frames per second, 1:02:05 long");
  });
});
