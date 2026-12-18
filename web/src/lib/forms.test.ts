import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { copyName, isEmail } from "./forms.ts";

describe("isEmail", () => {
  const cases: [string, boolean][] = [
    ["sara.lindqvist@example.com", true],
    ["a@b.co", true],
    ["not-an-email", false],
    ["missing@tld", false],
    ["two@@example.com", false],
    ["space in@example.com", false],
    ["ana.pop+news@mail.example.co.uk", true],
    ["ana@", false],
    ["@example.com", false],
    ["", false],
  ];
  for (const [value, want] of cases) {
    it(`${JSON.stringify(value)} is ${want ? "" : "not "}an email`, () => assert.equal(isEmail(value), want));
  }
});

describe("copyName", () => {
  it("adds the format", () => assert.equal(copyName("Autumn post", "Story"), "Autumn post, Story"));
  it("stays within 100 characters", () => assert.equal(copyName("x".repeat(100), "Story").length, 100));
});
