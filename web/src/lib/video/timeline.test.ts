import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  addClip,
  addTrack,
  duration,
  findSlot,
  fixTransitions,
  formatTime,
  readTimeline,
  removeItems,
  sourceTime,
  visibleAt,
  MAX_TIME,
  type Clip,
  type Item,
  type Source,
  type Timeline,
} from "./timeline.ts";

const video: Source = { id: "v1", name: "Roast.mp4", kind: "video", duration_ms: 6000, has_video: true, has_audio: true };
const silent: Source = { id: "v2", name: "Voice.mp4", kind: "video", duration_ms: 4000, has_video: false, has_audio: true };
const song: Source = { id: "a1", name: "Song.mp3", kind: "audio", duration_ms: 20000, has_video: null, has_audio: null };
const logo: Source = { id: "i1", name: "Logo.png", kind: "image", duration_ms: null, has_video: null, has_audio: null };

const clip = (id: string, start: number, end: number, extra: Partial<Clip> = {}): Clip => ({
  id,
  type: "clip",
  resource_id: "v1",
  media: "video",
  start,
  end,
  ...extra,
});

describe("readTimeline", () => {
  it("reads the service's example and drops what it does not know", () => {
    const t = readTimeline({
      tracks: [
        { id: "titles", kind: "text", name: "Titles", items: [{ id: "t1", type: "text", start: 0, end: 2500, text: "Hi", x: 0.5, y: 0.8, size: 72, color: "#ffffff", weight: 600 }] },
        { id: "main", kind: "video", name: "Video", muted: true, items: [{ id: "c1", type: "clip", resource_id: "r", media: "video", start: 0, end: 6000, offset: 1500, transition: { kind: "fade", duration: 400 } }, { id: "bad" }] },
        { id: "x", kind: "smell", items: [] },
        "nonsense",
      ],
    });
    assert.equal(t.tracks.length, 2);
    assert.deepEqual(t.tracks[1], {
      id: "main",
      kind: "video",
      name: "Video",
      muted: true,
      items: [{ id: "c1", type: "clip", resource_id: "r", media: "video", start: 0, end: 6000, offset: 1500, transition: { kind: "fade", duration: 400 } }],
    });
    assert.equal(t.tracks[0].items[0].type, "text");
  });

  it("starts empty from anything else", () => {
    assert.deepEqual(readTimeline(null), { tracks: [] });
    assert.deepEqual(readTimeline({ tracks: "no" }), { tracks: [] });
  });
});

describe("findSlot", () => {
  const items: Item[] = [clip("a", 1000, 2000), clip("b", 2000, 5000), clip("c", 8000, 9000)];
  const cases: [string, number, number, number | null][] = [
    ["free at the time", 0, 1000, 0],
    ["pushed past touching clips", 1500, 1000, 5000],
    ["fits in a gap", 5000, 3000, 5000],
    ["gap too small", 5000, 3001, 9000],
    ["negative time", -50, 500, 0],
    ["past four hours", MAX_TIME - 10, 100, null],
  ];
  for (const [name, at, length, want] of cases) {
    it(name, () => assert.equal(findSlot(items, at, length), want));
  }
});

describe("addClip", () => {
  it("creates a video track and places the whole file", () => {
    const r = addClip({ tracks: [] }, video, 0);
    assert.ok("timeline" in r);
    assert.equal(r.timeline.tracks.length, 1);
    assert.equal(r.timeline.tracks[0].kind, "video");
    assert.deepEqual({ ...r.item, id: "" }, { id: "", type: "clip", resource_id: "v1", media: "video", start: 0, end: 6000, offset: 0 });
  });

  it("gives images a few seconds and no offset", () => {
    const r = addClip({ tracks: [] }, logo, 2000);
    assert.ok("timeline" in r);
    assert.equal(r.item.end - r.item.start, 3000);
    assert.equal(r.item.offset, undefined);
    assert.equal(r.item.media, "image");
  });

  it("puts sound and picture-less videos on audio tracks under the video", () => {
    let t: Timeline = { tracks: [] };
    for (const s of [song, video, silent]) {
      const r = addClip(t, s, 0);
      assert.ok("timeline" in r);
      t = r.timeline;
    }
    assert.deepEqual(t.tracks.map((x) => x.kind), ["video", "audio", "audio"]);
    const voice = t.tracks[2].items[0] as Clip;
    assert.equal(voice.media, "video");
  });

  it("uses the next gap on the chosen track", () => {
    const first = addClip({ tracks: [] }, video, 0);
    assert.ok("timeline" in first);
    const trackId = first.timeline.tracks[0].id;
    const second = addClip(first.timeline, video, 1000, trackId);
    assert.ok("timeline" in second);
    assert.equal(second.timeline.tracks.length, 1);
    assert.equal(second.item.start, 6000);
  });

  it("opens a new track when no track of the kind is free at the time", () => {
    const first = addClip({ tracks: [] }, video, 0);
    assert.ok("timeline" in first);
    const second = addClip(first.timeline, logo, 1000);
    assert.ok("timeline" in second);
    assert.equal(second.timeline.tracks.length, 2);
    assert.equal(second.item.start, 1000);
  });
});

describe("addTrack", () => {
  it("orders text, video, audio and numbers names", () => {
    let t: Timeline = { tracks: [] };
    for (const kind of ["audio", "video", "text", "video"] as const) {
      const r = addTrack(t, kind);
      assert.ok(r);
      t = r.timeline;
    }
    assert.deepEqual(t.tracks.map((x) => x.name), ["Text", "Video", "Video 2", "Audio"]);
  });

  it("stops at twenty tracks", () => {
    let t: Timeline = { tracks: [] };
    for (let i = 0; i < 20; i++) t = addTrack(t, "video")!.timeline;
    assert.equal(addTrack(t, "audio"), null);
  });
});

describe("removeItems and transitions", () => {
  it("drops a dissolve whose previous clip is gone and keeps a fade", () => {
    const t: Timeline = {
      tracks: [
        {
          id: "v",
          kind: "video",
          name: "Video",
          items: [clip("a", 0, 2000), clip("b", 2000, 4000, { transition: { kind: "dissolve", duration: 500 } }), clip("c", 4000, 6000, { transition: { kind: "fade", duration: 500 } })],
        },
      ],
    };
    const next = removeItems(t, ["a"]);
    assert.deepEqual(next.tracks[0].items.map((i) => (i as Clip).transition?.kind), [undefined, "fade"]);
    assert.equal(removeItems(t, ["zzz"]), t);
  });

  it("drops a transition longer than its clip or than the previous clip", () => {
    const items = fixTransitions([clip("a", 0, 300), clip("b", 300, 1300, { transition: { kind: "wipe", duration: 500 } }), clip("c", 2000, 2200, { transition: { kind: "fade", duration: 300 } })]);
    assert.equal((items[1] as Clip).transition, undefined);
    assert.equal((items[2] as Clip).transition, undefined);
  });
});

describe("playback helpers", () => {
  const t: Timeline = {
    tracks: [
      { id: "x", kind: "text", name: "Text", hidden: true, items: [{ id: "t", type: "text", start: 0, end: 9000, text: "Hi", x: 0.5, y: 0.5, size: 40, color: "#fff" }] },
      { id: "v", kind: "video", name: "Video", items: [clip("a", 0, 2000), clip("b", 2000, 4000, { offset: 500 })] },
      { id: "s", kind: "audio", name: "Audio", items: [clip("m", 0, 12000, { media: "audio" })] },
    ],
  };

  it("finds what is visible, end exclusive, without hidden tracks or sound", () => {
    assert.deepEqual(visibleAt(t, 2000).map((v) => v.item.id), ["b"]);
    assert.deepEqual(visibleAt(t, 4000), []);
  });

  it("maps timeline time into the file", () => {
    assert.equal(sourceTime(t.tracks[1].items[1] as Clip, 2600), 1100);
    assert.equal(sourceTime(t.tracks[1].items[0] as Clip, 100), 100);
  });

  it("measures the duration", () => assert.equal(duration(t), 12000));
});

describe("formatTime", () => {
  const cases: [number, boolean, string][] = [
    [0, false, "0:00"],
    [6500, true, "0:06.5"],
    [65000, false, "1:05"],
    [3 * 3600000 + 61000, false, "3:01:01"],
    [-5, false, "0:00"],
  ];
  for (const [ms, precise, want] of cases) it(`${ms} → ${want}`, () => assert.equal(formatTime(ms, precise), want));
});
