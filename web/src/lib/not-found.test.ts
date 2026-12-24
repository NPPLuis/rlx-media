import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { hasMalformedId, publicLookup } from "./not-found.ts";

const ID = "0190c0de-1234-7abc-8def-0123456789ab";

describe("hasMalformedId", () => {
  const cases: [string, boolean][] = [
    ["/", false],
    ["/gallery", false],
    [`/gallery/${ID}`, false],
    ["/gallery/bad", true],
    [`/u/${ID.toUpperCase()}`, false],
    ["/u/123", true],
    ["/ai/x", true],
    [`/ai/${ID}`, false],
    [`/design/${ID}`, false],
    ["/design/nope", true],
    [`/design/${ID}/nope`, true],
    [`/design/${ID}/${ID}/history`, false],
    [`/video/${ID}/${ID}/exports`, false],
    [`/video/${ID}/bad/exports`, true],
    [`/loyalty/${ID}/edit`, false],
    ["/loyalty/bad/edit", true],
    ["/dashboard", false],
    ["/dashboard/account", false],
    ["/dashboard/brands", false],
    ["/dashboard/brands/bad/files", true],
    [`/dashboard/brands/${ID}/files/${ID}`, false],
    ["/dashboard/ai/jobs/x/file", true],
    ["/dashboard/video/exports/x/file", true],
    ["/dashboard/loyalty/x/preview", true],
    [`/dashboard/loyalty/${ID}/pictures/logo.png`, false],
    ["/dashboard/brands/%E0%A4%A", true],
    ["/login", false],
  ];
  for (const [path, want] of cases) {
    it(`${path} → ${want}`, () => assert.equal(hasMalformedId(path), want));
  }
});

describe("publicLookup", () => {
  it("checks a template", () => {
    assert.deepEqual(publicLookup(`/gallery/${ID.toUpperCase()}`), { service: "gallery", path: `/templates/${ID}` });
  });
  it("checks a profile", () => {
    assert.deepEqual(publicLookup(`/u/${ID}/`), { service: "auth", path: `/users/${ID}` });
  });
  it("skips everything else", () => {
    for (const path of ["/gallery", "/gallery/bad", `/design/${ID}`, `/u/${ID}/more`, `/ai/${ID}`]) {
      assert.equal(publicLookup(path), null, path);
    }
  });
});
