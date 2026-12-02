import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  MAX_SAVE_BYTES,
  exportFileName,
  formatDateTime,
  exportsPath,
  isUnfinished,
  percent,
  saveOption,
  shouldAutoSave,
  statusText,
  type SaveOption,
} from "./exports.ts";

describe("statusText", () => {
  const cases: [Parameters<typeof statusText>[0], string][] = [
    [{ status: "waiting", progress: 0 }, "Waiting for the files"],
    [{ status: "queued", progress: 0 }, "Waiting to render"],
    [{ status: "rendering", progress: 0.426 }, "Rendering, 42 %"],
    [{ status: "rendering", progress: 1.2 }, "Rendering, 100 %"],
    [{ status: "done", progress: 1 }, "Done"],
    [{ status: "failed", progress: 0.3 }, "Failed"],
  ];
  for (const [input, want] of cases) {
    it(`${input.status} ${input.progress}`, () => assert.equal(statusText(input), want));
  }
});

describe("isUnfinished and percent", () => {
  it("knows the unfinished states", () => {
    assert.deepEqual(
      (["waiting", "queued", "rendering", "done", "failed"] as const).map(isUnfinished),
      [true, true, true, false, false],
    );
  });
  it("clamps percent", () => {
    assert.equal(percent(-0.1), 0);
    assert.equal(percent(0.999), 99);
  });
});

describe("saveOption", () => {
  const done = { status: "done" as const, size_bytes: 1000, resource_id: null };
  const cases: [string, Parameters<typeof saveOption>[0], boolean, SaveOption][] = [
    ["done, editor", done, true, "save"],
    ["done, viewer", done, false, "none"],
    ["saved, viewer", { ...done, resource_id: "r" }, false, "saved"],
    ["too large", { ...done, size_bytes: MAX_SAVE_BYTES + 1 }, true, "too-large"],
    ["exactly the limit", { ...done, size_bytes: MAX_SAVE_BYTES }, true, "save"],
    ["rendering", { ...done, status: "rendering" }, true, "none"],
    ["failed", { ...done, status: "failed" }, true, "none"],
  ];
  for (const [name, input, canEdit, want] of cases) {
    it(name, () => assert.equal(saveOption(input, canEdit), want));
  }
});

describe("shouldAutoSave", () => {
  const e = { id: "a", status: "done" as const, size_bytes: 10, resource_id: null };
  const cases: [string, Parameters<typeof shouldAutoSave>[0], boolean, string[], string[], boolean][] = [
    ["watched it finish", e, true, ["a"], [], true],
    ["finished before the page opened", e, true, [], [], false],
    ["already tried", e, true, ["a"], ["a"], false],
    ["viewer", e, false, ["a"], [], false],
    ["already saved", { ...e, resource_id: "r" }, true, ["a"], [], false],
    ["still rendering", { ...e, status: "rendering" }, true, ["a"], [], false],
  ];
  for (const [name, input, canEdit, watched, tried, want] of cases) {
    it(name, () => assert.equal(shouldAutoSave(input, canEdit, new Set(watched), new Set(tried)), want));
  }
});

describe("exportFileName", () => {
  const cases: [string, string][] = [
    ["Autumn roast, reel", "Autumn roast, reel.mp4"],
    ["a/b\\c", "a-b-c.mp4"],
    ["line\nbreak", "line-break.mp4"],
    ["..", "video.mp4"],
    ["  ", "video.mp4"],
  ];
  for (const [input, want] of cases) {
    it(JSON.stringify(input), () => assert.equal(exportFileName(input), want));
  }
});

describe("exportsPath", () => {
  it("leaves out the first page", () => assert.equal(exportsPath("b", "p"), "/video/b/p/exports"));
  it("adds later pages", () => assert.equal(exportsPath("b", "p", 3), "/video/b/p/exports?page=3"));
});

describe("formatDateTime", () => {
  it("shows UTC", () => assert.equal(formatDateTime("2026-12-02T10:40:12.402118Z"), "2 Dec 2026, 10:40 UTC"));
});
