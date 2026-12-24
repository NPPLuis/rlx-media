import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { clientIp } from "./client-ip.ts";
import { cardVersion, customerWords, firstNameProblem, pictureUrl, placesFilled, type CustomerCard } from "./customer.ts";
import { newCard } from "./card.ts";
import { toSettings } from "./program.ts";

const settings = toSettings({ ...newCard({ colors: [], has_logo: false }), reward: "O cafea" }, 1, null);
const card: CustomerCard = {
  code: "K7P4QX2M", first_name: "Maria", stamps: 3, stamps_required: 8, reward: "O cafea", rewards: [], created_at: "a", updated_at: "b",
  program: { ...settings, status: "active", slug: "northwind", brand_name: "Northwind", has_logo: false, wallets: { google: false, apple: false }, design_version: 4 },
};
const reward = { id: "r", title: "O cafea" };

describe("placesFilled", () => {
  it("shows the full round while its reward waits, until the next one starts", () => {
    assert.equal(placesFilled(card), 3);
    assert.equal(placesFilled({ ...card, stamps: 0 }), 0);
    assert.equal(placesFilled({ ...card, stamps: 0, rewards: [reward] }), 8);
    assert.equal(placesFilled({ ...card, stamps: 1, rewards: [reward] }), 1);
  });
});

describe("pictureUrl", () => {
  it("names the design it shows", () => assert.equal(pictureUrl(card.program, "strip-3-of-8.png"), "/join/northwind/images/4/strip-3-of-8.png"));
});

describe("cardVersion", () => {
  it("changes with everything the page shows", () => {
    const changes: CustomerCard[] = [
      { ...card, updated_at: "c" },
      { ...card, stamps_required: 9 },
      { ...card, reward: "Un ceai" },
      { ...card, program: { ...card.program, status: "paused" } },
      { ...card, program: { ...card.program, design_version: 5 } },
    ];
    assert.equal(new Set([card, ...changes].map(cardVersion)).size, changes.length + 1);
    assert.equal(cardVersion({ ...card }), cardVersion(card));
  });
});

describe("firstNameProblem", () => {
  for (const name of ["Ana", " Ana Maria ", "Ștefan-Țuțu", "D'Angelo", "O’Neil", "J. R.", "Zoe\u0308", "明"]) {
    it(`takes ${name}`, () => assert.equal(firstNameProblem(name, "ro"), undefined));
  }
  for (const [name, want] of [["  ", "Scrie-ți prenumele"], ["Ana1", "Folosește doar litere"], ["ana@example.com", "Folosește doar litere"], ["ă".repeat(41), "Folosește cel mult 40 de litere"]]) {
    it(`refuses ${name.slice(0, 20)}`, () => assert.equal(firstNameProblem(name, "ro"), want));
  }
});

describe("the words", () => {
  it("count stamps in both languages", () => {
    assert.equal(customerWords.ro.rule(8, "O cafea"), "La 8 ștampile primești: O cafea");
    assert.equal(customerWords.ro.limit(1), "Cel mult 1 ștampilă pe zi");
    assert.equal(customerWords.en.limit(1), "At most 1 stamp a day");
    assert.equal(customerWords.en.limit(3), "At most 3 stamps a day");
  });
});

describe("clientIp", () => {
  const cases: [string | null, number, string | undefined][] = [
    ["203.0.113.7", 1, "203.0.113.7"],
    // Only what our own proxy added counts, not what the visitor sent.
    ["198.51.100.1, 203.0.113.7", 1, "203.0.113.7"],
    ["198.51.100.1, 203.0.113.7, 10.0.0.2", 2, "203.0.113.7"],
    ["203.0.113.7", 2, undefined],
    ["2001:db8::1", 1, "2001:db8::1"],
    ["[2001:db8::1]:443", 1, "2001:db8::1"],
    ["203.0.113.7:51234", 1, "203.0.113.7"],
    ["", 1, undefined],
    [null, 1, undefined],
  ];
  for (const [header, proxies, want] of cases) {
    it(`${header} behind ${proxies} → ${want}`, () => assert.equal(clientIp(header, proxies), want));
  }
});
