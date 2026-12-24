import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { formatOf, formats } from "./formats.ts";

describe("formats", () => {
  it("have their own ids", () => {
    assert.equal(new Set(formats.map((f) => f.id)).size, formats.length);
  });

  it("are found by the artboard's size", () => {
    assert.equal(formatOf(1080, 1920)?.id, "story");
    assert.equal(formatOf(1125, 432)?.id, "loyalty");
    assert.equal(formatOf(432, 1125), undefined);
  });

  it("keep what Google Wallet shows of a loyalty card inside the safe zone", () => {
    const { width, height, safeZone } = formatOf(1125, 432)!;
    // Google's picture is 1032 by 336: as wide as the artboard, it is this high.
    const shown = (width * 336) / 1032;
    assert.equal(safeZone!.top, Math.ceil((height - shown) / 2));
    assert.equal(safeZone!.bottom, Math.floor((height + shown) / 2));
  });
});
