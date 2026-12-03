import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { isEmail } from "./forms.ts";

describe("isEmail", () => {
  const cases: [string, boolean][] = [
    ["ana@example.com", true],
    ["ana.pop+news@mail.example.co.uk", true],
    ["", false],
    ["sFSDFSFSFD", false],
    ["ana@", false],
    ["@example.com", false],
    ["ana@example", false],
    ["ana@@example.com", false],
    ["ana pop@example.com", false],
  ];
  for (const [value, want] of cases) {
    it(`${JSON.stringify(value)} is ${want ? "an email" : "not an email"}`, () => {
      assert.equal(isEmail(value), want);
    });
  }
});
