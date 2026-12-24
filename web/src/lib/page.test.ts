import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { pageOf } from "./page.ts";

describe("the page of a list", () => {
  it("is the number in the address", () => {
    assert.equal(pageOf("3"), 3);
    assert.equal(pageOf(["2", "9"]), 2);
  });

  it("is the first one when the address makes no sense", () => {
    for (const value of [undefined, "", "0", "-4", "abc"]) assert.equal(pageOf(value), 1, String(value));
  });

  it("has an end", () => {
    assert.equal(pageOf("99999999"), 10_000);
  });
});
