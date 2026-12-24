import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { firstParagraph } from "./description.ts";

describe("firstParagraph", () => {
  it("skips headings, empty lines and what is not text", () => {
    const blocks = [
      { type: "heading", content: [{ type: "text", text: "Who we are" }] },
      { type: "paragraph", content: [] },
      { type: "image", props: {} },
      { type: "paragraph", content: [{ type: "text", text: "A small " }, { type: "link", href: "x", content: [{ type: "text", text: "roastery" }] }, { type: "text", text: " in Oslo. " }] },
      { type: "paragraph", content: [{ type: "text", text: "Later" }] },
    ];
    assert.equal(firstParagraph(blocks), "A small roastery in Oslo.");
  });

  it("is empty for a description nobody wrote", () => {
    assert.equal(firstParagraph([]), "");
    assert.equal(firstParagraph([null, { type: "paragraph" }]), "");
  });
});
