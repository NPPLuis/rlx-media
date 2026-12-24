import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { formatOf, formats } from "./formats.ts";

describe("formats", () => {
  it("have their own ids", () => {
    assert.equal(new Set(formats.map((f) => f.id)).size, formats.length);
  });

  it("are found by the artboard's size", () => {
    assert.equal(formatOf(1080, 1920)?.id, "story");
    assert.equal(formatOf(1125, 885)?.id, "loyalty");
    assert.equal(formatOf(885, 1125), undefined);
  });

  it("fit a loyalty card to Google's picture and mark what Apple's strip shows of it", () => {
    const { width, height, safeZone } = formatOf(1125, 885)!;
    // Google's picture is 1032 by 812, and Apple's 1125 by 432.
    assert.equal(height, Math.round((width * 812) / 1032));
    assert.equal(safeZone!.top, Math.ceil((height - 432) / 2));
    assert.equal(safeZone!.bottom, Math.floor((height + 432) / 2));
  });
});
