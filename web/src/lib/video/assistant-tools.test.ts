import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { runVideoTool, videoContext, videoTools, type VideoFile, type VideoToolEnv } from "./assistant-tools.ts";
import { findItem, type Clip, type TextItem, type Timeline } from "./timeline.ts";

const files: VideoFile[] = [
  { id: "f-video", name: "intro.mp4", kind: "video", duration_ms: 10_000, has_video: true, has_audio: true },
  { id: "f-audio", name: "music.mp3", kind: "audio", duration_ms: 60_000, has_video: false, has_audio: true },
  { id: "f-logo", name: "logo.png", kind: "image", duration_ms: null, has_video: true, has_audio: false },
];

const clipA: Clip = { id: "c1", type: "clip", resource_id: "f-video", media: "video", start: 0, end: 4000, offset: 0 };
const clipB: Clip = { id: "c2", type: "clip", resource_id: "f-video", media: "video", start: 4000, end: 8000, offset: 4000 };
const song: Clip = { id: "c3", type: "clip", resource_id: "f-audio", media: "audio", start: 0, end: 8000, offset: 0 };
const gone: Clip = { id: "c4", type: "clip", resource_id: "f-deleted", media: "image", start: 9000, end: 10_000 };
const title: TextItem = { id: "x1", type: "text", start: 1000, end: 3000, text: "Spring sale", x: 0.5, y: 0.8, size: 90, color: "#ffffff", weight: 600 };

const base: Timeline = {
  tracks: [
    { id: "tt", kind: "text", name: "Text", items: [title] },
    { id: "tv", kind: "video", name: "Video", items: [clipA, clipB, gone] },
    { id: "ta", kind: "audio", name: "Audio", items: [song] },
  ],
};

function env(timeline: Timeline = base, extra: Partial<VideoToolEnv> = {}): VideoToolEnv {
  return {
    timeline: () => timeline,
    selected: () => "c1",
    time: () => 2000,
    frame: () => ({ width: 1920, height: 1080, fps: 30 }),
    files: async () => files,
    ...extra,
  };
}

const run = (name: string, input: unknown, e = env()) => runVideoTool({ name, input }, e);
const item = (t: Timeline | undefined, id: string) => findItem(t!, id)?.item;

describe("videoTools", () => {
  it("are valid for the AI service: unique names, object schemas, short descriptions", () => {
    const names = videoTools.map((t) => t.name);
    assert.equal(new Set(names).size, names.length);
    for (const tool of videoTools) {
      assert.match(tool.name, /^[a-zA-Z0-9_-]{1,64}$/);
      assert.ok(!tool.name.startsWith("mcp__"));
      assert.equal(tool.input_schema.type, "object");
      assert.ok(tool.description.length > 0 && tool.description.length <= 2048);
    }
    assert.ok(JSON.stringify(videoTools).length < 256 * 1024);
  });

  it("refuses an unknown tool and input that is not an object", async () => {
    assert.equal((await run("resize_frame", {})).isError, true);
    assert.equal((await run("get_timeline", [1])).isError, true);
  });

  it("says so when a tool throws", async () => {
    const r = await run("list_brand_files", {}, env(base, { files: () => Promise.reject(new Error("x")) }));
    assert.deepEqual(r, { content: "The editor could not run this tool.", isError: true });
  });
});

describe("get_timeline", () => {
  it("describes the frame, playhead, selection, tracks and items with file names", async () => {
    const r = await run("get_timeline", {});
    const data = JSON.parse(r.content);
    assert.equal(r.isError, false);
    assert.equal(data.width, 1920);
    assert.equal(data.fps, 30);
    assert.equal(data.length_ms, 10_000);
    assert.equal(data.playhead_ms, 2000);
    assert.equal(data.selected, "c1");
    assert.deepEqual(
      data.tracks.map((t: { name: string }) => t.name),
      ["Text", "Video", "Audio"],
    );
    const video = data.tracks[1].items;
    assert.equal(video[0].file, "intro.mp4");
    assert.equal(video[0].file_length_ms, 10_000);
    assert.equal(video[1].offset_ms, 4000);
    assert.equal(video[2].missing, true);
    assert.equal(data.tracks[0].items[0].text, "Spring sale");
    assert.equal(data.tracks[0].items[0].align, "center");
  });

  it("leaves file names out when the files cannot be loaded", async () => {
    const data = JSON.parse((await run("get_timeline", {}, env(base, { files: async () => null }))).content);
    assert.ok(data.note);
    assert.equal(data.tracks[1].items[0].file, undefined);
    assert.equal(data.tracks[1].items[2].missing, undefined);
  });
});

describe("list_brand_files", () => {
  it("lists ids, kinds and lengths", async () => {
    const list = JSON.parse((await run("list_brand_files", {})).content);
    assert.deepEqual(list[0], { resource_id: "f-video", name: "intro.mp4", kind: "video", length_ms: 10_000 });
    assert.equal(list[2].length_ms, undefined);
  });

  it("says when there are none or they cannot be loaded", async () => {
    assert.equal((await run("list_brand_files", {}, env(base, { files: async () => [] }))).isError, false);
    assert.equal((await run("list_brand_files", {}, env(base, { files: async () => null }))).isError, true);
  });
});

describe("add_clip", () => {
  it("adds the whole file at the playhead and selects it", async () => {
    const r = await run("add_clip", { resource_id: "f-audio" }, env({ tracks: [] }));
    assert.equal(r.isError, false);
    const clip = item(r.timeline, r.selected!) as Clip;
    assert.equal(clip.start, 2000);
    assert.equal(clip.end, 62_000);
    assert.equal(findItem(r.timeline!, clip.id)!.track.kind, "audio");
  });

  it("adds a piece of a file", async () => {
    const r = await run("add_clip", { resource_id: "f-video", at_ms: 8000, offset_ms: 2000, length_ms: 3000, track_id: "tv" });
    const clip = item(r.timeline, r.selected!) as Clip;
    assert.equal(clip.offset, 2000);
    assert.equal(clip.start, 10_000);
    assert.equal(clip.end, 13_000);
  });

  it("keeps an image's length when asked", async () => {
    const r = await run("add_clip", { resource_id: "f-logo", at_ms: 20_000, length_ms: 1500 });
    const clip = item(r.timeline, r.selected!) as Clip;
    assert.equal(clip.end - clip.start, 1500);
    assert.equal(clip.offset, undefined);
  });

  it("refuses unknown files, wrong tracks and pieces outside the file", async () => {
    for (const input of [
      { resource_id: "nope" },
      { resource_id: "f-video", track_id: "ta" },
      { resource_id: "f-video", track_id: "missing" },
      { resource_id: "f-video", offset_ms: 9950 },
      { resource_id: "f-video", offset_ms: 5000, length_ms: 6000 },
      { resource_id: "f-logo", offset_ms: 100 },
      { resource_id: "f-video", length_ms: 50 },
      { resource_id: "f-video", at_ms: -1 },
      { resource_id: "f-video", colour: "red" },
    ]) {
      const r = await run("add_clip", input);
      assert.equal(r.isError, true, JSON.stringify(input));
      assert.equal(r.timeline, undefined);
    }
  });
});

describe("add_text", () => {
  it("adds a styled text for a length and selects it", async () => {
    const r = await run("add_text", { text: "Shop now", at_ms: 5000, length_ms: 2500, y: 0.2, color: "#FFAA00", background: "#000000", align: "left", fade_in_ms: 300 });
    assert.equal(r.isError, false);
    const text = item(r.timeline, r.selected!) as TextItem;
    assert.equal(text.text, "Shop now");
    assert.equal(text.start, 5000);
    assert.equal(text.end, 7500);
    assert.equal(text.y, 0.2);
    assert.equal(text.color, "#ffaa00");
    assert.equal(text.background, "#000000");
    assert.equal(text.align, "left");
    assert.equal(text.fade_in, 300);
    assert.equal(text.size, 90);
  });

  it("refuses a missing or bad text and bad colors", async () => {
    for (const input of [{}, { text: " " }, { text: "a", color: "red" }, { text: "a", weight: 700 }, { text: "a", track_id: "tv" }, { text: "a", x: 2 }]) {
      assert.equal((await run("add_text", input)).isError, true, JSON.stringify(input));
    }
  });
});

describe("update_text", () => {
  it("changes a text and takes its box away", async () => {
    const withBox: Timeline = { tracks: [{ ...base.tracks[0], items: [{ ...title, background: "#111111" }] }, ...base.tracks.slice(1)] };
    const r = await run("update_text", { id: "x1", changes: { text: "Last day", size: 120, background: null } }, env(withBox));
    assert.equal(r.isError, false);
    const text = item(r.timeline, "x1") as TextItem;
    assert.equal(text.text, "Last day");
    assert.equal(text.size, 120);
    assert.equal(text.background, undefined);
  });

  it("refuses clips, unknown ids and unknown properties", async () => {
    assert.match((await run("update_text", { id: "c1", changes: { text: "a" } })).content, /update_clip/);
    assert.equal((await run("update_text", { id: "zz", changes: { text: "a" } })).isError, true);
    assert.equal((await run("update_text", { id: "x1", changes: { font: "serif" } })).isError, true);
    assert.equal((await run("update_text", { id: "x1", changes: {} })).isError, true);
  });
});

describe("update_clip", () => {
  it("sets volume and fades on an audio clip", async () => {
    const r = await run("update_clip", { id: "c3", changes: { volume: 0.5, fade_in_ms: 1000, fade_out_ms: 2000 } });
    const clip = item(r.timeline, "c3") as Clip;
    assert.equal(clip.volume, 0.5);
    assert.equal(clip.fade_in, 1000);
    assert.equal(clip.fade_out, 2000);
  });

  it("sets a transition from the previous clip and takes it away", async () => {
    const r = await run("update_clip", { id: "c2", changes: { transition: { kind: "dissolve", duration_ms: 800 } } });
    assert.deepEqual((item(r.timeline, "c2") as Clip).transition, { kind: "dissolve", duration: 800 });
    const off = await run("update_clip", { id: "c2", changes: { transition: null } }, env(r.timeline));
    assert.equal((item(off.timeline, "c2") as Clip).transition, undefined);
  });

  it("refuses what does not apply", async () => {
    for (const input of [
      { id: "c1", changes: { fade_in_ms: 100 } },
      { id: "c3", changes: { transition: { kind: "fade", duration_ms: 500 } } },
      { id: "c4", changes: { volume: 0.5 } },
      { id: "c1", changes: { transition: { kind: "wipe", duration_ms: 500 } } },
      { id: "c1", changes: { transition: { kind: "spin", duration_ms: 500 } } },
      { id: "c1", changes: { volume: 3 } },
      { id: "x1", changes: { volume: 1 } },
    ]) {
      const r = await run("update_clip", input);
      assert.equal(r.isError, true, JSON.stringify(input));
    }
  });
});

describe("move_item", () => {
  it("moves to the nearest free place and says where", async () => {
    const r = await run("move_item", { id: "x1", start_ms: 6000 });
    assert.equal((item(r.timeline, "x1") as TextItem).start, 6000);
    const blocked = await run("move_item", { id: "c4", start_ms: 3000 });
    assert.equal(blocked.isError, false);
    assert.equal(item(blocked.timeline, "c4")!.start, 8000);
    assert.match(blocked.content, /nearest place/);
  });

  it("moves to another track of the same kind only", async () => {
    const two: Timeline = { tracks: [...base.tracks, { id: "tv2", kind: "video", name: "Video 2", items: [] }] };
    const r = await run("move_item", { id: "c1", start_ms: 0, track_id: "tv2" }, env(two));
    assert.equal(findItem(r.timeline!, "c1")!.track.id, "tv2");
    assert.equal((await run("move_item", { id: "c1", start_ms: 0, track_id: "ta" })).isError, true);
  });
});

describe("trim_item", () => {
  it("trims a clip's start into its file", async () => {
    const r = await run("trim_item", { id: "c1", start_ms: 1000 });
    const clip = item(r.timeline, "c1") as Clip;
    assert.equal(clip.start, 1000);
    assert.equal(clip.offset, 1000);
    assert.equal(r.isError, false);
  });

  it("stops at the neighbour and the file's end and says so", async () => {
    const r = await run("trim_item", { id: "c1", end_ms: 6000 });
    assert.equal(r.isError, true);
    assert.equal(r.timeline, undefined);
    const lone: Timeline = { tracks: [{ id: "tv", kind: "video", name: "Video", items: [clipB] }] };
    const longer = await run("trim_item", { id: "c2", end_ms: 20_000 }, env(lone));
    assert.equal(item(longer.timeline, "c2")!.end, 10_000);
    assert.match(longer.content, /as far as it goes/);
  });

  it("moves both edges, growing to the right", async () => {
    const lone: Timeline = { tracks: [{ id: "tt", kind: "text", name: "Text", items: [title] }] };
    const r = await run("trim_item", { id: "x1", start_ms: 4000, end_ms: 6000 }, env(lone));
    const text = item(r.timeline, "x1")!;
    assert.deepEqual([text.start, text.end], [4000, 6000]);
  });

  it("needs an edge", async () => {
    assert.equal((await run("trim_item", { id: "c1" })).isError, true);
  });
});

describe("cut_items, join_clips and delete_items", () => {
  it("cuts everything playing at a time", async () => {
    const r = await run("cut_items", { at_ms: 2000 });
    assert.equal(r.isError, false);
    assert.equal(item(r.timeline, "c1")!.end, 2000);
    assert.equal(item(r.timeline, "x1")!.end, 2000);
    assert.equal(item(r.timeline, "c3")!.end, 2000);
    assert.match(r.content, /c1, x1, c3|x1, c1, c3/);
  });

  it("cuts only the given items, and refuses a time outside them", async () => {
    const r = await run("cut_items", { at_ms: 2000, ids: ["c3"] });
    assert.equal(item(r.timeline, "c1")!.end, 4000);
    assert.equal(item(r.timeline, "c3")!.end, 2000);
    assert.equal((await run("cut_items", { at_ms: 8500 })).isError, true);
    assert.equal((await run("cut_items", { at_ms: 50, ids: ["c1"] })).isError, true);
  });

  it("joins the two halves of a cut", async () => {
    const r = await run("join_clips", { id: "c2" });
    assert.equal(r.isError, false);
    assert.equal(item(r.timeline, "c1")!.end, 8000);
    assert.equal(item(r.timeline, "c2"), undefined);
    assert.equal(r.selected, "c1");
    assert.equal((await run("join_clips", { id: "c3" })).isError, true);
  });

  it("deletes items and clears a deleted selection", async () => {
    const r = await run("delete_items", { ids: ["c1", "x1"] });
    assert.equal(item(r.timeline, "c1"), undefined);
    assert.equal(r.selected, null);
    const other = await run("delete_items", { ids: ["x1"] });
    assert.equal("selected" in other, false);
    assert.equal((await run("delete_items", { ids: ["c1", "nope"] })).isError, true);
  });
});

describe("tracks, selection and playhead", () => {
  it("adds, renames, mutes and deletes tracks", async () => {
    const added = await run("add_track", { kind: "audio" });
    assert.equal(added.timeline!.tracks.at(-1)!.name, "Audio 2");
    const renamed = await run("update_track", { id: "ta", name: "Music", muted: true });
    assert.equal(renamed.timeline!.tracks[2].name, "Music");
    assert.equal(renamed.timeline!.tracks[2].muted, true);
    assert.equal((await run("update_track", { id: "ta", hidden: true })).isError, true);
    assert.equal((await run("update_track", { id: "tt", muted: true })).isError, true);
    const deleted = await run("delete_track", { id: "tv" });
    assert.equal(deleted.timeline!.tracks.length, 2);
    assert.equal(deleted.selected, null);
  });

  it("refuses a 21st track", async () => {
    const full: Timeline = { tracks: Array.from({ length: 20 }, (_, i) => ({ id: `t${i}`, kind: "video" as const, name: `V${i}`, items: [] })) };
    assert.equal((await run("add_track", { kind: "video" }, env(full))).isError, true);
  });

  it("selects, clears and moves the playhead", async () => {
    assert.equal((await run("select_item", { id: "x1" })).selected, "x1");
    assert.equal((await run("select_item", { id: null })).selected, null);
    assert.equal((await run("select_item", { id: "nope" })).isError, true);
    assert.equal((await run("set_playhead", { at_ms: 4500 })).time, 4500);
    assert.equal((await run("set_playhead", { at_ms: -1 })).isError, true);
  });
});

describe("videoContext", () => {
  it("names the video, the playhead and the selection", () => {
    const text = videoContext("Spring cut", { width: 1080, height: 1920, fps: 30 }, base, 2000, "c1", new Map([["f-video", "intro.mp4"]]));
    assert.match(text, /"Spring cut": 1080 by 1920 pixels at 30 frames per second, 10 s long, with 3 tracks and 5 items/);
    assert.match(text, /playhead is at 2000 ms/);
    assert.match(text, /the video clip "intro.mp4" \(c1\) on the track "Video", from 0 to 4000 ms/);
    assert.match(videoContext("A", { width: 1, height: 1, fps: 1 }, { tracks: [] }, 0, null, new Map()), /Nothing is selected/);
  });
});
