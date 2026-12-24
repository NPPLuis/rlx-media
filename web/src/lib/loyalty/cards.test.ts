import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { cardsHref, cardsPath, eventText, formatWhen, parseCardQuery, refusal, toDeskCard, type CardView } from "./cards.ts";

const card: CardView = {
  code: "K7P4QX2M", first_name: "Maria", stamps: 3, stamps_required: 8, reward: "O cafea", visits: 12, unused_rewards: 1,
  created_at: "2026-11-04T09:00:00Z", updated_at: "2026-12-20T07:41:12.300411Z", rewards: [{ id: "r", title: "Un ceai" }], remaining_today: 2,
};

describe("toDeskCard", () => {
  it("keeps what the counter shows", () => {
    assert.deepEqual(toDeskCard(card), { code: "K7P4QX2M", firstName: "Maria", stamps: 3, stampsRequired: 8, reward: "O cafea", rewards: card.rewards, leftToday: 2 });
    assert.equal(toDeskCard({ ...card, remaining_today: null }).leftToday, null);
  });
});

describe("refusal", () => {
  const cases: [number, string, string][] = [
    [0, "unreachable", "unreachable"],
    [502, "unknown", "unreachable"],
    [504, "unknown", "unreachable"],
    [500, "internal_error", "failed"],
    [404, "card_not_found", "not_found"],
    [429, "too_many_lookups", "too_many"],
    [409, "daily_limit_reached", "daily_limit"],
    [409, "program_not_active", "paused"],
    [404, "reward_not_found", "no_reward"],
    [409, "not_latest", "not_latest"],
    [403, "forbidden", "forbidden"],
    [404, "brand_not_found", "forbidden"],
    [401, "invalid_token", "forbidden"],
    [409, "idempotency_conflict", "failed"],
  ];
  for (const [status, code, problem] of cases) {
    it(`${status} ${code} → ${problem}`, () => assert.deepEqual(refusal({ status, error: { code, message: "" } }), { ok: false, problem }));
  }
});

describe("the list of cards", () => {
  it("drops what the service would refuse", () => {
    assert.deepEqual(parseCardQuery({}), { q: "", sort: "-updated_at", page: 1 });
    assert.deepEqual(parseCardQuery({ q: "  mar ", sort: "stamps;drop", page: "-3" }), { q: "mar", sort: "-updated_at", page: 1 });
    assert.equal(parseCardQuery({ q: "a".repeat(200) }).q.length, 100);
    assert.deepEqual(parseCardQuery({ sort: "first_name", page: "4" }), { q: "", sort: "first_name", page: 4 });
  });
  it("asks for a page and links to it", () => {
    assert.equal(cardsPath("b", { q: "a&b", sort: "-visits", page: 2 }), "/brands/b/cards?sort=-visits&page=2&per_page=25&q=a%26b");
    assert.equal(cardsHref("b"), "/loyalty/b/customers");
    assert.equal(cardsHref("b", { q: "", sort: "-updated_at", page: 1 }), "/loyalty/b/customers");
    assert.equal(cardsHref("b", { q: "ana", sort: "-visits", page: 2 }), "/loyalty/b/customers?q=ana&sort=-visits&page=2");
  });
});

describe("eventText", () => {
  it("says what was done", () => {
    assert.equal(eventText({ type: "stamp", count: 1, rewards: [] }), "1 stamp");
    assert.equal(eventText({ type: "stamp", count: 3, rewards: [{ id: "r", title: "O cafea" }] }), "3 stamps, earned O cafea");
    assert.equal(eventText({ type: "claim", count: 1, rewards: [{ id: "r", title: "O cafea" }] }), "Gave O cafea");
    // An undone action has no rewards left.
    assert.equal(eventText({ type: "claim", count: 1, rewards: [] }), "Gave a reward");
  });
});

describe("formatWhen", () => {
  it("shows the shop's own time", () => {
    assert.equal(formatWhen("2026-12-24T22:30:00Z", "Europe/Bucharest"), "25 Dec 2026, 00:30");
    assert.equal(formatWhen("2026-07-01T08:05:00Z", "Europe/London"), "1 Jul 2026, 09:05");
  });
});
