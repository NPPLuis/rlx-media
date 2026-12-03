import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { isCurrent, midSentence, pickVersion, restoreText, savedBy, savedText, type VersionSummary } from "./versions.ts";

const A = "01a2a1c0-77d2-7f10-8c4e-2b9d0f6a1e35";
const B = "01a2a1c0-77d2-7f10-8c4e-2b9d0f6a1e36";
const ME = "01a21c3a-bcfd-7570-a85d-f17e0326d932";
const SARA = "01a21c3a-bcfd-7570-a85d-f17e0326d933";

function version(id: string, n: number, extra: Partial<VersionSummary> = {}): VersionSummary {
  return {
    id,
    version: n,
    width: 1080,
    height: 1080,
    saved_by: ME,
    restored_from: null,
    created_at: "2026-12-03T14:02:11Z",
    saved_at: "2026-12-03T14:09:52Z",
    ...extra,
  };
}

describe("pickVersion", () => {
  const versions = [version(B, 5), version(A, 2)];
  const cases: { name: string; param: string | string[] | undefined; want: string | null }[] = [
    { name: "none given", param: undefined, want: B },
    { name: "a listed version", param: A, want: A },
    { name: "upper case", param: A.toUpperCase(), want: A },
    { name: "unknown ID", param: "01a2a1c0-77d2-7f10-8c4e-2b9d0f6a1e99", want: B },
    { name: "not an ID", param: "latest", want: B },
    { name: "repeated", param: [A, B], want: B },
  ];
  for (const c of cases) {
    it(c.name, () => assert.equal(pickVersion(versions, c.param)?.id ?? null, c.want));
  }
  it("is null without versions", () => assert.equal(pickVersion([], A), null));
});

describe("savedText", () => {
  const cases: { name: string; from: string; to: string; want: string }[] = [
    { name: "one save", from: "2026-12-03T14:02:11Z", to: "2026-12-03T14:02:40Z", want: "3 Dec 2026, 14:02 UTC" },
    { name: "a stretch", from: "2026-12-03T14:02:11Z", to: "2026-12-03T14:09:52Z", want: "3 Dec 2026, 14:02 to 14:09 UTC" },
    { name: "over midnight", from: "2026-12-03T23:58:00Z", to: "2026-12-04T00:03:00Z", want: "3 Dec 2026, 23:58 to 4 Dec 2026, 00:03 UTC" },
    { name: "morning hours padded", from: "2026-01-09T08:05:00Z", to: "2026-01-09T08:05:00Z", want: "9 Jan 2026, 08:05 UTC" },
  ];
  for (const c of cases) {
    it(c.name, () => assert.equal(savedText({ created_at: c.from, saved_at: c.to }), c.want));
  }
});

describe("savedBy", () => {
  const names = new Map([[SARA, "Sara Lind"]]);
  const cases: { name: string; id: string; want: string }[] = [
    { name: "the viewer", id: ME, want: "You" },
    { name: "a known person", id: SARA, want: "Sara Lind" },
    { name: "an unknown account", id: A, want: "A deleted account" },
  ];
  for (const c of cases) {
    it(c.name, () => assert.equal(savedBy(c.id, ME, names), c.want));
  }
});

describe("restoreText", () => {
  const source = version(A, 3, { saved_at: "2026-12-02T10:15:00Z" });
  const cases: { name: string; v: VersionSummary; want: string | null }[] = [
    { name: "an ordinary save", v: version(B, 6), want: null },
    { name: "a restore of a listed version", v: version(B, 6, { restored_from: 3 }), want: "Restored the version from 2 Dec 2026, 10:15 UTC" },
    { name: "a restore of a pruned version", v: version(B, 6, { restored_from: 1 }), want: "Restored an earlier version" },
  ];
  for (const c of cases) {
    it(c.name, () => assert.equal(restoreText(c.v, [c.v, source]), c.want));
  }
});

describe("isCurrent", () => {
  it("matches the current version", () => assert.equal(isCurrent(version(A, 4), 4), true));
  it("is false for an older one", () => assert.equal(isCurrent(version(A, 3), 4), false));
});

describe("midSentence", () => {
  const cases = [
    { name: "you", in: "You", want: "you" },
    { name: "a deleted account", in: "A deleted account", want: "a deleted account" },
    { name: "a person keeps their capitals", in: "Sara Lind", want: "Sara Lind" },
  ];
  for (const c of cases) {
    it(c.name, () => assert.equal(midSentence(c.in), c.want));
  }
});
