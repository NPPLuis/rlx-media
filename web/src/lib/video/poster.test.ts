import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { firstPicture } from "./poster.ts";
import type { Clip, MediaKind, Track } from "./timeline.ts";

const clip = (resource_id: string, start: number, media: MediaKind = "video"): Clip => ({ id: resource_id, type: "clip", resource_id, media, start, end: start + 1000 });
const track = (items: Clip[], more: Partial<Track> = {}): Track => ({ id: "t", kind: "video", name: "Video", items, ...more });

describe("the picture of a video", () => {
  it("is what it opens with, whatever the order of the clips", () => {
    assert.equal(firstPicture({ tracks: [track([clip("later", 3000), clip("opening", 0)])] }), "opening");
  });

  it("is the top one of two that start together", () => {
    assert.equal(firstPicture({ tracks: [track([clip("top", 0)]), track([clip("under", 0)])] }), "top");
  });

  it("leaves out hidden tracks and sound", () => {
    assert.equal(firstPicture({ tracks: [track([clip("hidden", 0)], { hidden: true }), track([clip("song", 0, "audio")], { kind: "audio" }), track([clip("seen", 500, "image")])] }), "seen");
  });

  it("is missing from a video without pictures", () => {
    assert.equal(firstPicture({ tracks: [] }), null);
  });
});
