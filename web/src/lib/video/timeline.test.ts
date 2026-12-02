import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  addClip,
  addText,
  fadeLevel,
  updateText,
  updateClip,
  transitionAt,
  transitionLooks,
  transitionRoom,
  addTrack,
  cutItems,
  duration,
  edges,
  findItem,
  findSlot,
  fixTransitions,
  formatTime,
  joinItems,
  joinPair,
  missingClips,
  moveItem,
  nearestSlot,
  readTimeline,
  removeItems,
  removeTrack,
  renameTrack,
  rulerStep,
  setTrackFlag,
  snapStart,
  sourceTime,
  trimItem,
  visibleAt,
  zoomStep,
  MAX_TIME,
  type Clip,
  type Item,
  type Source,
  type TextItem,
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

describe("missingClips", () => {
  const t: Timeline = {
    tracks: [
      { id: "t", kind: "text", name: "Text", items: [] },
      { id: "v", kind: "video", name: "Video", items: [clip("a", 0, 2000), clip("b", 3000, 4000, { resource_id: "gone" })] },
      { id: "s", kind: "audio", name: "Audio", items: [clip("c", 0, 5000, { resource_id: "gone2", media: "audio" }), clip("d", 5000, 6000, { resource_id: "a1", media: "audio" })] },
    ],
  };
  it("lists clips whose file is gone, by start", () => {
    assert.deepEqual(
      missingClips(t, new Set(["v1", "a1"])).map((m) => [m.track.id, m.item.id]),
      [
        ["s", "c"],
        ["v", "b"],
      ],
    );
  });
  it("is empty when every file is there", () => {
    assert.deepEqual(missingClips(t, new Set(["v1", "a1", "gone", "gone2"])), []);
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

const track = (id: string, kind: "video" | "audio" | "text", items: Item[]) => ({ id, kind, name: id, items });
const get = (t: Timeline, id: string) => findItem(t, id)!.item as Clip;

describe("nearestSlot and snapStart", () => {
  const items: Item[] = [clip("a", 1000, 2000), clip("b", 4000, 5000)];
  const cases: [string, number, number, number | null][] = [
    ["free where wanted", 2500, 1000, 2500],
    ["pulled back before a clip", 3500, 1000, 3000],
    ["pushed after a clip", 1800, 1000, 2000],
    ["too long for the middle gap goes before", 1500, 2500, 5000],
    ["not before zero", -400, 500, 0],
  ];
  for (const [name, at, length, want] of cases) it(name, () => assert.equal(nearestSlot(items, at, length), want));

  it("snaps the start or the end within the distance", () => {
    assert.equal(snapStart(1030, 500, [1000], 50), 1000);
    assert.equal(snapStart(480, 500, [1000], 50), 500);
    assert.equal(snapStart(1100, 500, [1000], 50), 1100);
  });
});

describe("moveItem", () => {
  const t: Timeline = {
    tracks: [
      track("v1", "video", [clip("a", 0, 2000), clip("b", 2000, 4000, { transition: { kind: "dissolve", duration: 500 } })]),
      track("v2", "video", [clip("c", 1000, 3000)]),
      track("s", "audio", [clip("m", 0, 5000, { media: "audio" })]),
    ],
  };

  it("moves along a track and drops a transition that lost its clip", () => {
    const next = moveItem(t, "b", "v1", 1000);
    assert.equal(get(next, "b").start, 3000);
    assert.equal(get(next, "b").end, 5000);
    assert.equal(get(next, "b").transition, undefined);
  });

  it("stops at a neighbour instead of overlapping", () => assert.equal(get(moveItem(t, "a", "v1", 1500), "a").start, 0));

  it("moves to another track of the same kind", () => {
    const next = moveItem(t, "a", "v2", 3000);
    assert.equal(findItem(next, "a")!.track.id, "v2");
    assert.equal(get(next, "a").start, 3000);
    assert.equal(next.tracks[0].items.length, 1);
  });

  it("stays on its track when the other is of another kind", () => {
    const next = moveItem(t, "a", "s", 6000);
    assert.equal(findItem(next, "a")!.track.id, "v1");
    assert.equal(get(next, "a").start, 6000);
  });

  it("snaps to edges", () => {
    const next = moveItem(t, "c", "v2", 950, edges(t, "c"), 100);
    assert.equal(get(next, "c").start, 2000);
  });

  it("returns the same timeline when nothing moves", () => assert.equal(moveItem(t, "a", "v1", 0), t));
});

describe("trimItem", () => {
  const t: Timeline = {
    tracks: [
      track("v", "video", [
        clip("a", 0, 2000, { offset: 500 }),
        clip("b", 3000, 5000, { offset: 1000, transition: { kind: "fade", duration: 1500 } }),
        clip("i", 6000, 8000, { media: "image", resource_id: "i1" }),
      ]),
      track("s", "audio", [clip("m", 0, 4000, { media: "audio", fade_in: 1000, fade_out: 2000 })]),
    ],
  };

  it("moves the start and the offset together, not before the file", () => {
    const next = trimItem(t, "b", "start", 1500, 6000);
    assert.equal(get(next, "b").start, 2000);
    assert.equal(get(next, "b").offset, 0);
  });

  it("stops the start at the previous clip", () => {
    const next = trimItem(t, "b", "start", 2500, 6000);
    assert.equal(get(next, "b").start, 2500);
    assert.equal(trimItem(t, "a", "start", -100, 6000), t);
  });

  it("stops the end where the file ends", () => {
    const next = trimItem(t, "a", "end", 2900, 2800);
    assert.equal(get(next, "a").end, 2300);
  });

  it("only shortens a clip whose file length is unknown", () => {
    assert.equal(trimItem(t, "a", "end", 2500, null), t);
    assert.equal(get(trimItem(t, "a", "end", 1500, null), "a").end, 1500);
  });

  it("keeps a minimum length and fits the transition", () => {
    const next = trimItem(t, "b", "end", 0, 6000);
    assert.equal(get(next, "b").end, 3100);
    assert.equal(get(next, "b").transition, undefined);
  });

  it("lets images run as long as there is room", () => {
    assert.equal(get(trimItem(t, "i", "end", 20000, null), "i").end, 20000);
    assert.equal(get(trimItem(t, "i", "start", 5000, null), "i").start, 5000);
    assert.equal(get(trimItem(t, "i", "start", 5000, null), "i").offset, undefined);
  });

  it("shortens fades with the clip", () => {
    const m = get(trimItem(t, "m", "end", 2500, 20000), "m");
    assert.equal(m.fade_in, 1000);
    assert.equal(m.fade_out, 1500);
  });
});

describe("cutItems and joinItems", () => {
  const t: Timeline = {
    tracks: [
      track("v", "video", [clip("a", 1000, 5000, { offset: 200, transition: { kind: "fade", duration: 500 } })]),
      track("s", "audio", [clip("m", 0, 6000, { media: "audio", offset: 0, fade_in: 500, fade_out: 800 })]),
    ],
  };

  it("cuts at the playhead and goes on in the file", () => {
    const r = cutItems(t, ["a"], 3000);
    assert.ok("timeline" in r);
    const [first, second] = r.timeline.tracks[0].items as Clip[];
    assert.deepEqual([first.start, first.end, first.offset, first.transition?.kind], [1000, 3000, 200, "fade"]);
    assert.deepEqual([second.start, second.end, second.offset, second.transition], [3000, 5000, 2200, undefined]);
    assert.equal(r.ids[0], second.id);
    assert.notEqual(second.id, first.id);
  });

  it("splits the fades between the parts", () => {
    const r = cutItems(t, ["a", "m"], 3000);
    assert.ok("timeline" in r);
    const [first, second] = r.timeline.tracks[1].items as Clip[];
    assert.deepEqual([first.fade_in, first.fade_out, second.fade_in, second.fade_out], [500, undefined, undefined, 800]);
    assert.equal(r.ids.length, 2);
  });

  it("refuses a cut at an edge or outside", () => {
    assert.ok("error" in cutItems(t, ["a"], 1050));
    assert.ok("error" in cutItems(t, ["a"], 7000));
  });

  it("joins the parts of a cut back into one", () => {
    const r = cutItems(t, ["a"], 3000);
    assert.ok("timeline" in r);
    assert.ok(joinPair(r.timeline, r.ids[0]));
    const j = joinItems(r.timeline, r.ids[0]);
    assert.ok("timeline" in j);
    assert.deepEqual(j.timeline.tracks[0].items, t.tracks[0].items);
  });

  it("does not join clips that jump in the file or do not touch", () => {
    const jump: Timeline = { tracks: [track("v", "video", [clip("a", 0, 1000, { offset: 0 }), clip("b", 1000, 2000, { offset: 1500 })])] };
    assert.equal(joinPair(jump, "a"), null);
    assert.ok("error" in joinItems(jump, "b"));
    const gap: Timeline = { tracks: [track("v", "video", [clip("a", 0, 1000), clip("b", 1200, 2000, { offset: 1000 })])] };
    assert.equal(joinPair(gap, "a"), null);
  });
});

describe("track changes", () => {
  const t: Timeline = { tracks: [track("v", "video", []), track("s", "audio", []), track("x", "text", [])] };

  it("renames with a real name only", () => {
    assert.equal(renameTrack(t, "v", "  Intro  ")!.tracks[0].name, "Intro");
    assert.equal(renameTrack(t, "v", "   "), null);
    assert.equal(renameTrack(t, "v", "x".repeat(51)), null);
    assert.equal(renameTrack(t, "zz", "Name"), null);
  });

  it("removes a track", () => assert.deepEqual(removeTrack(t, "s").tracks.map((x) => x.id), ["v", "x"]));

  it("mutes and hides only where it means something", () => {
    assert.equal(setTrackFlag(t, "v", "muted", true).tracks[0].muted, true);
    assert.equal("muted" in setTrackFlag(setTrackFlag(t, "v", "muted", true), "v", "muted", false).tracks[0], false);
    assert.equal(setTrackFlag(t, "s", "hidden", true), t);
    assert.equal(setTrackFlag(t, "x", "muted", true), t);
    assert.equal(setTrackFlag(t, "x", "hidden", true).tracks[2].hidden, true);
  });
});

describe("zoom", () => {
  it("steps through the levels and stops at the ends", () => {
    assert.equal(zoomStep(80, 1), 160);
    assert.equal(zoomStep(5, -1), 5);
    assert.equal(zoomStep(320, 1), 320);
    assert.equal(zoomStep(33, -1), 40);
  });

  it("spaces ruler labels", () => {
    assert.equal(rulerStep(80), 1);
    assert.equal(rulerStep(20), 5);
    assert.equal(rulerStep(5), 15);
  });
});

const text = (id: string, start: number, end: number, extra: Partial<TextItem> = {}): TextItem => ({
  id,
  type: "text",
  start,
  end,
  text: "Hi",
  x: 0.5,
  y: 0.5,
  size: 64,
  color: "#ffffff",
  ...extra,
});

describe("addText", () => {
  it("adds a text track on top and a text in the middle of the frame", () => {
    const start: Timeline = { tracks: [{ id: "v", kind: "video", name: "Video", items: [clip("a", 0, 5000)] }] };
    const r = addText(start, 1200, 1080);
    assert.ok(!("error" in r));
    assert.equal(r.timeline.tracks[0].kind, "text");
    assert.equal(r.timeline.tracks[0].name, "Text");
    assert.deepEqual({ ...r.item, id: "" }, { id: "", type: "text", start: 1200, end: 4200, text: "Title", x: 0.5, y: 0.5, size: 90, color: "#ffffff", weight: 600 });
  });

  const cases: [string, Timeline, string | undefined, string, number][] = [
    [
      "a free text track at the playhead",
      { tracks: [{ id: "t", kind: "text", name: "Text", items: [text("x", 5000, 6000)] }] },
      undefined,
      "t",
      0,
    ],
    [
      "the selected text's track, after the text",
      { tracks: [{ id: "t", kind: "text", name: "Text", items: [text("x", 0, 1000)] }, { id: "u", kind: "text", name: "Text 2", items: [] }] },
      "t",
      "t",
      1000,
    ],
    [
      "a new track when the only one is busy",
      { tracks: [{ id: "t", kind: "text", name: "Text", items: [text("x", 0, 1000)] }] },
      undefined,
      "new",
      0,
    ],
  ];
  for (const [name, timeline, trackId, want, start] of cases) {
    it(`goes on ${name}`, () => {
      const r = addText(timeline, 0, 720, trackId);
      assert.ok(!("error" in r));
      const found = findItem(r.timeline, r.item.id)!;
      if (want === "new") assert.equal(r.timeline.tracks.length, timeline.tracks.length + 1);
      else assert.equal(found.track.id, want);
      assert.equal(r.item.start, start);
      assert.equal(r.item.size, 60);
    });
  }

  it("keeps the size within the limits for tiny frames", () => {
    const r = addText({ tracks: [] }, 0, 50);
    assert.ok(!("error" in r));
    assert.equal(r.item.size, 8);
  });
});

describe("updateText", () => {
  const base: Timeline = { tracks: [{ id: "t", kind: "text", name: "Text", items: [text("x", 0, 2000, { fade_in: 500, fade_out: 500 })] }] };
  const get = (t: Timeline) => findItem(t, "x")!.item as TextItem;
  const cases: [string, Parameters<typeof updateText>[2], Partial<TextItem> | "same"][] = [
    ["changes the words", { text: "Autumn roast\nfrom 8" }, { text: "Autumn roast\nfrom 8" }],
    ["refuses a blank text", { text: "  " }, "same"],
    ["refuses a text over 500 characters", { text: "a".repeat(501) }, "same"],
    ["keeps the position inside the frame", { x: 1.4, y: -0.2 }, { x: 1, y: 0 }],
    ["rounds positions", { x: 0.12345 }, { x: 0.123 }],
    ["keeps the size within limits", { size: 4000 }, { size: 1000 }],
    ["rounds the size", { size: 31.6 }, { size: 32 }],
    ["lowercases a color", { color: "#FFAA00" }, { color: "#ffaa00" }],
    ["refuses a color that is not hex", { color: "red" }, "same"],
    ["adds a background", { background: "#000000" }, { background: "#000000" }],
    ["refuses a bad background", { background: "#000" }, "same"],
    ["stores weight 600", { weight: 600 }, { weight: 600 }],
    ["leaves out the default weight", { weight: 400 }, "same"],
    ["stores a left alignment", { align: "left" }, { align: "left" }],
    ["shortens the fade-out for a long fade-in", { fade_in: 1800 }, { fade_in: 1800, fade_out: 200 }],
    ["keeps the fade-out within what is left", { fade_out: 3000 }, { fade_out: 1500 }],
    ["drops a fade of zero", { fade_in: 0 }, { fade_in: undefined }],
  ];
  for (const [name, change, want] of cases) {
    it(name, () => {
      const next = updateText(base, "x", change);
      if (want === "same") {
        assert.equal(next, base);
        return;
      }
      const item = get(next);
      for (const [k, v] of Object.entries(want)) {
        if (v === undefined) assert.ok(!(k in item), `${k} should be left out`);
        else assert.deepEqual(item[k as keyof TextItem], v);
      }
    });
  }

  it("takes the background away", () => {
    const withBox = updateText(base, "x", { background: "#112233" });
    assert.ok(!("background" in get(updateText(withBox, "x", { background: null }))));
  });

  it("ignores clips and unknown IDs", () => {
    const t: Timeline = { tracks: [{ id: "v", kind: "video", name: "Video", items: [clip("a", 0, 1000)] }] };
    assert.equal(updateText(t, "a", { text: "No" }), t);
    assert.equal(updateText(base, "nope", { text: "No" }), base);
  });
});

describe("fadeLevel", () => {
  const item = text("x", 1000, 3000, { fade_in: 500, fade_out: 1000 });
  const cases: [number, number][] = [
    [1000, 0],
    [1250, 0.5],
    [1500, 1],
    [2000, 1],
    [2500, 0.5],
    [3000, 0],
  ];
  for (const [time, want] of cases) it(`is ${want} at ${time}`, () => assert.equal(fadeLevel(item, time), want));
  it("is 1 without fades", () => assert.equal(fadeLevel(text("y", 0, 1000), 0), 1));
});

describe("updateClip", () => {
  const base: Timeline = {
    tracks: [
      {
        id: "v",
        kind: "video",
        name: "Video",
        items: [clip("a", 0, 2000), clip("b", 2000, 6000), clip("i", 7000, 7050, { resource_id: "i1", media: "image" }), clip("c", 8000, 9000, { volume: 0.5 })],
      },
      { id: "s", kind: "audio", name: "Audio", items: [clip("m", 0, 4000, { resource_id: "a1", media: "audio", fade_in: 500 })] },
    ],
  };
  const get = (t: Timeline, id: string) => findItem(t, id)!.item as Clip;
  const cases: [string, string, Parameters<typeof updateClip>[2], Partial<Clip> | "same"][] = [
    ["sets the volume", "a", { volume: 0.4 }, { volume: 0.4 }],
    ["keeps the volume within 0 to 2", "a", { volume: 3 }, { volume: 2 }],
    ["rounds the volume to hundredths", "a", { volume: 0.333 }, { volume: 0.33 }],
    ["leaves out the default volume", "c", { volume: 1 }, { volume: undefined }],
    ["ignores the volume of an image", "i", { volume: 0.5 }, "same"],
    ["fades a clip on an audio track", "m", { fade_out: 1000 }, { fade_in: 500, fade_out: 1000 }],
    ["shortens the fade-out for a long fade-in", "m", { fade_in: 3500, fade_out: 1000 }, { fade_in: 3500, fade_out: 500 }],
    ["does not fade a clip on a video track", "a", { fade_in: 500 }, "same"],
    ["adds a fade", "a", { transition: { kind: "fade", duration: 400 } }, { transition: { kind: "fade", duration: 400 } }],
    ["keeps a fade within the clip", "a", { transition: { kind: "fade", duration: 4000 } }, { transition: { kind: "fade", duration: 2000 } }],
    ["keeps a transition at least 100 ms", "a", { transition: { kind: "fade", duration: 10 } }, { transition: { kind: "fade", duration: 100 } }],
    ["adds a dissolve from the clip before", "b", { transition: { kind: "dissolve", duration: 500 } }, { transition: { kind: "dissolve", duration: 500 } }],
    ["keeps a wipe within the clip before", "b", { transition: { kind: "wipe", duration: 3000 } }, { transition: { kind: "wipe", duration: 2000 } }],
    ["refuses a slide without a clip right before", "a", { transition: { kind: "slide", duration: 500 } }, "same"],
    ["refuses a transition on a clip under 100 ms", "i", { transition: { kind: "fade", duration: 100 } }, "same"],
    ["does not put a transition on an audio track", "m", { transition: { kind: "fade", duration: 500 } }, "same"],
  ];
  for (const [name, id, change, want] of cases) {
    it(name, () => {
      const next = updateClip(base, id, change);
      if (want === "same") {
        assert.equal(next, base);
        return;
      }
      const item = get(next, id);
      for (const [k, v] of Object.entries(want)) {
        if (v === undefined) assert.ok(!(k in item), `${k} should be left out`);
        else assert.deepEqual(item[k as keyof Clip], v);
      }
    });
  }

  it("takes a transition away", () => {
    const withOne = updateClip(base, "b", { transition: { kind: "slide", duration: 500 } });
    assert.ok(!("transition" in get(updateClip(withOne, "b", { transition: null }), "b")));
  });

  it("returns the same timeline when nothing changes and for texts or unknown IDs", () => {
    assert.equal(updateClip(base, "c", { volume: 0.5 }), base);
    assert.equal(updateClip(base, "nope", { volume: 0.5 }), base);
    const t: Timeline = { tracks: [{ id: "t", kind: "text", name: "Text", items: [text("x", 0, 1000)] }] };
    assert.equal(updateClip(t, "x", { volume: 0.5 }), t);
  });
});

describe("transitionRoom", () => {
  const t: Timeline = {
    tracks: [
      { id: "v", kind: "video", name: "Video", items: [clip("a", 0, 300), clip("b", 300, 9000), clip("c", 9500, 9550), clip("d", 10000, 11000)] },
      { id: "s", kind: "audio", name: "Audio", items: [clip("m", 0, 4000, { media: "audio" })] },
    ],
  };
  const cases: [string, string, ReturnType<typeof transitionRoom>][] = [
    ["a first clip can only fade", "a", { fade: 300, previous: 0 }],
    ["the clip before limits the others", "b", { fade: 5000, previous: 300 }],
    ["a clip under 100 ms has none", "c", null],
    ["a clip after a gap can only fade", "d", { fade: 1000, previous: 0 }],
    ["clips on audio tracks have none", "m", null],
  ];
  for (const [name, id, want] of cases) it(name, () => assert.deepEqual(transitionRoom(t, id), want));
});

describe("transitionAt", () => {
  const track = {
    id: "v",
    kind: "video" as const,
    name: "Video",
    items: [clip("a", 0, 2000), clip("b", 2000, 4000, { transition: { kind: "dissolve", duration: 1000 } }), clip("c", 5000, 6000, { transition: { kind: "fade", duration: 500 } })],
  };
  it("is halfway through a dissolve with the clip before", () => {
    const state = transitionAt(track, 2500)!;
    assert.equal(state.clip.id, "b");
    assert.equal(state.kind, "dissolve");
    assert.equal(state.progress, 0.5);
    assert.equal(state.previous?.id, "a");
  });
  it("starts at 0", () => assert.equal(transitionAt(track, 2000)?.progress, 0));
  it("is over once the transition has played", () => assert.equal(transitionAt(track, 3000), null));
  it("has no previous clip for a fade", () => assert.equal(transitionAt(track, 5250)?.previous, null));
  it("is nothing where no clip has one", () => {
    assert.equal(transitionAt(track, 1000), null);
    assert.equal(transitionAt(track, 4500), null);
  });
});

describe("transitionLooks", () => {
  const cases: [Parameters<typeof transitionLooks>[0], number, ReturnType<typeof transitionLooks>][] = [
    ["fade", 0.25, { incoming: { opacity: 0.25 }, outgoing: null }],
    ["dissolve", 0.5, { incoming: { opacity: 0.5 }, outgoing: {} }],
    ["wipe", 0.25, { incoming: { clipPath: "inset(0 75% 0 0)" }, outgoing: {} }],
    ["slide", 0.25, { incoming: { transform: "translateX(75%)" }, outgoing: { transform: "translateX(-25%)" } }],
    ["fade", 2, { incoming: { opacity: 1 }, outgoing: null }],
  ];
  for (const [kind, progress, want] of cases) it(`${kind} at ${progress}`, () => assert.deepEqual(transitionLooks(kind, progress), want));
});
