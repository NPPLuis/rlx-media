import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { refitTimeline } from "./resize.ts";
import type { Timeline } from "./timeline.ts";

const timeline = (size: number): Timeline => ({
  tracks: [
    { id: "v1", kind: "video", name: "Video", items: [{ id: "c1", type: "clip", resource_id: "r1", media: "video", start: 0, end: 4000, offset: 500 }] },
    {
      id: "t1",
      kind: "text",
      name: "Text",
      items: [{ id: "x1", type: "text", start: 0, end: 2000, text: "Autumn roast", x: 0.3, y: 0.8, size, color: "#ffffff", weight: 600 }],
    },
  ],
});

const textSize = (t: Timeline) => {
  const item = t.tracks[1].items[0];
  return item.type === "text" ? item.size : null;
};

describe("refitTimeline", () => {
  const cases = [
    { name: "wide to vertical shrinks texts", size: 96, from: [1920, 1080], to: [1080, 1920], want: 54 },
    { name: "square to vertical keeps them", size: 96, from: [1080, 1080], to: [1080, 1920], want: 96 },
    { name: "a larger frame grows them", size: 64, from: [1280, 720], to: [1920, 1080], want: 96 },
    { name: "never below the smallest size", size: 10, from: [1920, 1080], to: [1080, 1920], want: 8 },
    { name: "never above the largest size", size: 900, from: [1280, 720], to: [3840, 2160], want: 1000 },
  ];
  for (const c of cases) {
    it(c.name, () => {
      const out = refitTimeline(timeline(c.size), { width: c.from[0], height: c.from[1] }, { width: c.to[0], height: c.to[1] });
      assert.equal(textSize(out), c.want);
    });
  }

  it("keeps clips, places and everything else", () => {
    const before = timeline(96);
    const out = refitTimeline(before, { width: 1920, height: 1080 }, { width: 1080, height: 1920 });
    assert.deepEqual(out.tracks[0], before.tracks[0]);
    const item = out.tracks[1].items[0];
    assert.ok(item.type === "text");
    assert.equal(item.x, 0.3);
    assert.equal(item.y, 0.8);
    assert.equal(item.weight, 600);
    assert.equal(textSize(before), 96);
  });
});
