import assert from "node:assert/strict";
import { describe, it } from "node:test";

import type { Job, JobKind } from "./api.ts";
import {
  MAX_CUTOUT_BYTES,
  MAX_SAVE_BYTES,
  canCutOut,
  checkJob,
  generatePath,
  jobFilePath,
  optionsText,
  previewKind,
  readJobQuery,
  resultFileName,
  saveOption,
  shouldAutoSave,
  startedWhileOpen,
  statusText,
} from "./jobs.ts";

const SOURCE = "0190b8a4-7c2e-7a51-9d3e-2f1c4b5a6d7e";
const voices = ["alloy", "ash", "coral"];

describe("checkJob", () => {
  type Case = {
    name: string;
    kind: JobKind;
    values: Record<string, string>;
    body?: Record<string, string | number>;
    sourceId?: string;
    fields?: string[];
  };
  const cases: Case[] = [
    {
      name: "image with defaults",
      kind: "image",
      values: { prompt: "  A cup on a table  " },
      body: { kind: "image", prompt: "A cup on a table", size: "square" },
    },
    { name: "image size", kind: "image", values: { prompt: "x", size: "landscape" }, body: { kind: "image", prompt: "x", size: "landscape" } },
    { name: "image blank prompt", kind: "image", values: { prompt: "   " }, fields: ["prompt"] },
    { name: "image long prompt", kind: "image", values: { prompt: "a".repeat(2001) }, fields: ["prompt"] },
    { name: "image prompt at the limit in emoji", kind: "image", values: { prompt: "☕".repeat(2000) }, body: { kind: "image", prompt: "☕".repeat(2000), size: "square" } },
    { name: "image unknown size", kind: "image", values: { prompt: "x", size: "huge" }, fields: ["size"] },
    {
      name: "video with defaults",
      kind: "video",
      values: { prompt: "Waves" },
      body: { kind: "video", prompt: "Waves", orientation: "landscape", seconds: 4 },
    },
    {
      name: "video portrait 12 s",
      kind: "video",
      values: { prompt: "Waves", orientation: "portrait", seconds: "12" },
      body: { kind: "video", prompt: "Waves", orientation: "portrait", seconds: 12 },
    },
    { name: "video bad seconds", kind: "video", values: { prompt: "Waves", seconds: "5", orientation: "square" }, fields: ["orientation", "seconds"] },
    { name: "voice first voice by default", kind: "voice", values: { prompt: "Hello" }, body: { kind: "voice", prompt: "Hello", voice: "alloy" } },
    { name: "voice picked", kind: "voice", values: { prompt: "Hello", voice: "coral" }, body: { kind: "voice", prompt: "Hello", voice: "coral" } },
    { name: "voice unknown", kind: "voice", values: { prompt: "Hello", voice: "nova" }, fields: ["voice"] },
    { name: "voice long text allowed", kind: "voice", values: { prompt: "a".repeat(4096) }, body: { kind: "voice", prompt: "a".repeat(4096), voice: "alloy" } },
    { name: "voice too long", kind: "voice", values: { prompt: "a".repeat(4097), voice: "ash" }, fields: ["prompt"] },
    {
      name: "subtitles minimal",
      kind: "subtitles",
      values: { source: SOURCE, prompt: " " },
      body: { kind: "subtitles", format: "srt" },
      sourceId: SOURCE,
    },
    {
      name: "subtitles full",
      kind: "subtitles",
      values: { source: SOURCE, prompt: "Northwind, Lindqvist", format: "vtt", language: " EN " },
      body: { kind: "subtitles", prompt: "Northwind, Lindqvist", format: "vtt", language: "en" },
      sourceId: SOURCE,
    },
    { name: "subtitles without a file", kind: "subtitles", values: {}, fields: ["source"] },
    { name: "subtitles bad language and format", kind: "subtitles", values: { source: SOURCE, language: "eng", format: "ass" }, fields: ["format", "language"] },
    { name: "subtitles long words", kind: "subtitles", values: { source: SOURCE, prompt: "a".repeat(501) }, fields: ["prompt"] },
    { name: "cutout", kind: "cutout", values: { source: ` ${SOURCE} ` }, body: { kind: "cutout" }, sourceId: SOURCE },
    { name: "cutout ignores a stray prompt", kind: "cutout", values: { source: SOURCE, prompt: "the mug" }, body: { kind: "cutout" }, sourceId: SOURCE },
    { name: "cutout without an image", kind: "cutout", values: { source: "nope" }, fields: ["source"] },
  ];
  for (const c of cases) {
    it(c.name, () => {
      const got = checkJob(c.kind, c.values, voices);
      if (c.fields) {
        assert.equal(got.ok, false);
        if (!got.ok) assert.deepEqual(Object.keys(got.fields).sort(), [...c.fields].sort());
      } else {
        assert.ok(got.ok, JSON.stringify(got));
        if (got.ok) {
          assert.deepEqual(got.request.body, c.body);
          assert.equal(got.request.sourceId, c.sourceId);
        }
      }
    });
  }

  it("voice without any voices from the service", () => {
    const got = checkJob("voice", { prompt: "Hello" }, []);
    assert.equal(got.ok, false);
  });
});

describe("statusText", () => {
  const cases: [Parameters<typeof statusText>[0], string][] = [
    [{ kind: "subtitles", status: "waiting", progress: 0 }, "Waiting for the file"],
    [{ kind: "image", status: "queued", progress: 0 }, "Waiting to start"],
    [{ kind: "image", status: "running", progress: 0 }, "Generating"],
    [{ kind: "video", status: "running", progress: 0.426 }, "Generating, 42 %"],
    [{ kind: "subtitles", status: "running", progress: 0 }, "Transcribing"],
    [{ kind: "cutout", status: "waiting", progress: 0 }, "Waiting for the file"],
    [{ kind: "cutout", status: "running", progress: 0 }, "Removing the background"],
    [{ kind: "voice", status: "done", progress: 1 }, "Done"],
    [{ kind: "video", status: "failed", progress: 0.3 }, "Failed"],
  ];
  for (const [input, want] of cases) {
    it(`${input.kind} ${input.status} ${input.progress}`, () => assert.equal(statusText(input), want));
  }
});

describe("optionsText", () => {
  const cases: [Pick<Job, "kind" | "options">, string][] = [
    [{ kind: "image", options: { size: "portrait" } }, "Portrait, 1024 × 1536"],
    [{ kind: "video", options: { orientation: "landscape", seconds: 8 } }, "Landscape, 1280 × 720, 8 seconds"],
    [{ kind: "voice", options: { voice: "ash" } }, "Voice ash"],
    [{ kind: "subtitles", options: { format: "vtt", language: "ro" } }, "WebVTT (.vtt), language ro"],
    [{ kind: "subtitles", options: { format: "srt" } }, "SubRip (.srt)"],
    [{ kind: "cutout", options: {} }, "Transparent background"],
  ];
  for (const [input, want] of cases) {
    it(input.kind + " " + want, () => assert.equal(optionsText(input), want));
  }
});

describe("saveOption and shouldAutoSave", () => {
  const job = (o: Partial<Job>) => ({ id: "j", status: "done" as const, size_bytes: 1000, resource_id: null, ...o });
  it("offers to save a finished job to editors", () => assert.equal(saveOption(job({}), true), "save"));
  it("offers nothing to viewers", () => assert.equal(saveOption(job({}), false), "none"));
  it("knows a saved job", () => assert.equal(saveOption(job({ resource_id: "r" }), false), "saved"));
  it("refuses one larger than the brands limit", () => assert.equal(saveOption(job({ size_bytes: MAX_SAVE_BYTES + 1 }), true), "too-large"));
  it("offers nothing for an unfinished job", () => assert.equal(saveOption(job({ status: "running" }), true), "none"));

  it("saves only watched jobs, once", () => {
    const watched = new Set(["j"]);
    assert.equal(shouldAutoSave(job({}), true, watched, new Set()), true);
    assert.equal(shouldAutoSave(job({}), true, watched, new Set(["j"])), false);
    assert.equal(shouldAutoSave(job({}), true, new Set(), new Set()), false);
    assert.equal(shouldAutoSave(job({}), false, watched, new Set()), false);
  });
});

describe("previewKind", () => {
  it("draws images, plays videos and voice", () => {
    assert.equal(previewKind({ kind: "image", status: "done" }), "image");
    assert.equal(previewKind({ kind: "video", status: "done" }), "video");
    assert.equal(previewKind({ kind: "voice", status: "done" }), "audio");
    assert.equal(previewKind({ kind: "cutout", status: "done" }), "image");
    assert.equal(previewKind({ kind: "subtitles", status: "done" }), null);
    assert.equal(previewKind({ kind: "image", status: "running" }), null);
  });
});

describe("resultFileName", () => {
  const cases: [Pick<Job, "kind" | "file_name" | "options">, string][] = [
    [{ kind: "image", file_name: "A cup of coffee.png", options: {} }, "A cup of coffee.png"],
    [{ kind: "image", file_name: "a/b\\c\u0007.png", options: {} }, "a-b-c-.png"],
    [{ kind: "video", file_name: null, options: {} }, "video.mp4"],
    [{ kind: "subtitles", file_name: "..", options: { format: "vtt" } }, "subtitles.vtt"],
    [{ kind: "voice", file_name: "  ", options: {} }, "voice.mp3"],
    [{ kind: "cutout", file_name: "Mug on the counter cutout.png", options: {} }, "Mug on the counter cutout.png"],
    [{ kind: "cutout", file_name: null, options: {} }, "cutout.png"],
  ];
  for (const [input, want] of cases) {
    it(want, () => assert.equal(resultFileName(input), want));
  }
});

describe("canCutOut", () => {
  const cases: [string, number, boolean][] = [
    ["image/png", 1000, true],
    ["image/jpeg", MAX_CUTOUT_BYTES, true],
    ["image/webp; charset=binary", 10, true],
    ["IMAGE/PNG", 10, true],
    ["image/svg+xml", 10, false],
    ["image/gif", 10, false],
    ["image/png", MAX_CUTOUT_BYTES + 1, false],
    ["image/png", 0, false],
    ["video/mp4", 10, false],
  ];
  for (const [type, size, want] of cases) {
    it(`${type} ${size}`, () => assert.equal(canCutOut({ content_type: type, size_bytes: size }), want));
  }
});

describe("readJobQuery and generatePath", () => {
  it("keeps known kinds and sane pages", () => {
    assert.deepEqual(readJobQuery({ kind: "voice", page: "3" }), { kind: "voice", page: 3 });
    assert.deepEqual(readJobQuery({ kind: "music", page: "-2" }), { kind: undefined, page: 1 });
    assert.deepEqual(readJobQuery({ kind: ["image", "video"], page: "abc" }), { kind: "image", page: 1 });
    assert.deepEqual(readJobQuery({ page: "99999999" }), { kind: undefined, page: 10_000 });
  });
  it("builds the paths", () => {
    assert.equal(generatePath("b"), "/ai/b");
    assert.equal(generatePath("b", { kind: "image", page: 2 }), "/ai/b?kind=image&page=2");
    assert.equal(generatePath("b", { page: 1 }), "/ai/b");
    assert.equal(jobFilePath("j"), "/dashboard/ai/jobs/j/file");
  });
});

describe("startedWhileOpen", () => {
  const opened = Date.parse("2026-12-03T08:00:00Z");
  const cases: [string, boolean][] = [
    ["2026-12-03T08:00:05Z", true],
    ["2026-12-03T07:59:30Z", true],
    ["2026-12-03T07:58:00Z", false],
    ["not a date", false],
  ];
  for (const [created, want] of cases) {
    it(created, () => assert.equal(startedWhileOpen({ created_at: created }, opened), want));
  }
});
