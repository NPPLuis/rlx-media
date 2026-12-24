import assert from "node:assert/strict";
import { readdirSync } from "node:fs";
import { describe, it } from "node:test";

import { MAX_LINKS, checkCard, icons, inLocale, newCard, type Card } from "./card.ts";

const brand = { colors: [{ name: "Roast", hex: "#3b2417" }, { name: "Crema", hex: "#F3D9A4" }], has_logo: true };
const pictures = { logo: true, stamp: false, empty: false, background: false };
const ready = (): Card => ({ ...newCard(brand), reward: "O cafea gratuită" });

describe("newCard", () => {
  it("takes the brand's colors and logo, and only waits for the reward", () => {
    const card = newCard(brand);
    assert.equal(card.style.colors.background, "#3b2417");
    assert.equal(card.style.colors.stamp, "#f3d9a4");
    assert.equal(card.style.stamp, "logo");
    assert.deepEqual(checkCard(card, pictures), { reward: "Enter the reward" });
    assert.deepEqual(checkCard(ready(), pictures), {});
  });

  it("starts a brand without a logo or colors with an icon", () => {
    const card = { ...newCard({ colors: [], has_logo: false }), reward: "A free coffee" };
    assert.equal(card.style.stamp, "icon");
    assert.ok((icons as readonly string[]).includes(card.style.icon));
    assert.deepEqual(checkCard(card, { ...pictures, logo: false }), {});
  });
});

describe("icons", () => {
  it("are the ones the service draws", () => {
    const files = readdirSync(new URL("../../../../services/loyalty/internal/band/icons", import.meta.url)).filter((file) => file.endsWith(".png"));
    assert.deepEqual(files.map((file) => file.replace(".png", "")).sort(), [...icons].sort());
  });
});

describe("inLocale", () => {
  it("translates the texts a card starts with and keeps the brand's own", () => {
    const card = ready();
    const english = inLocale({ ...card, texts: { ...card.texts, rewards: "Cafele" } }, "en");
    assert.deepEqual([english.locale, english.name, english.texts.stamps, english.texts.rewards], ["en", "Loyalty card", "Stamps", "Cafele"]);
    assert.deepEqual(inLocale(inLocale(card, "en"), "ro"), card);
  });
});

describe("checkCard", () => {
  const change = (update: (card: Card) => void) => {
    const card = ready();
    update(card);
    return card;
  };
  const cases: { name: string; card: Card; want: string[] }[] = [
    { name: "blank name", card: change((c) => (c.name = "  ")), want: ["name"] },
    { name: "a name of 60 letters with marks", card: change((c) => (c.name = "ț".repeat(60))), want: [] },
    { name: "a longer name", card: change((c) => (c.name = "ț".repeat(61))), want: ["name"] },
    { name: "too few stamps", card: change((c) => (c.stampsRequired = 2)), want: ["stampsRequired"] },
    { name: "too many stamps", card: change((c) => (c.stampsRequired = 13)), want: ["stampsRequired"] },
    { name: "half a stamp", card: change((c) => (c.stampsRequired = 7.5)), want: ["stampsRequired"] },
    { name: "no daily limit", card: change((c) => (c.dailyLimit = null)), want: [] },
    { name: "a daily limit of none", card: change((c) => (c.dailyLimit = 0)), want: ["dailyLimit"] },
    { name: "a color that is not one", card: change((c) => (c.style.colors.stamp = "red")), want: ["colors.stamp"] },
    { name: "opacity over 100", card: change((c) => (c.style.overlayOpacity = 101)), want: ["overlayOpacity"] },
    { name: "stamps too small", card: change((c) => (c.style.size = 10)), want: ["size"] },
    { name: "an unknown icon", card: change((c) => Object.assign(c.style, { stamp: "icon", icon: "rocket" })), want: ["stamp"] },
    { name: "missing pictures", card: change((c) => Object.assign(c.style, { stamp: "picture", empty: "picture", background: "design" })), want: ["stamp", "empty", "background"] },
    { name: "a link that is not secure", card: change((c) => (c.texts.links = [{ label: "Meniu", url: "http://example.com" }])), want: ["texts.links.0"] },
    { name: "a script for a link", card: change((c) => (c.texts.links = [{ label: "Meniu", url: "javascript:alert(1)" }])), want: ["texts.links.0"] },
    { name: "a good link", card: change((c) => (c.texts.links = [{ label: "Meniu", url: "https://example.com/meniu" }])), want: [] },
    { name: "too many links", card: change((c) => (c.texts.links = Array(MAX_LINKS + 1).fill({ label: "Meniu", url: "https://example.com" }))), want: ["texts.links"] },
  ];
  for (const { name, card, want } of cases) {
    it(name, () => assert.deepEqual(Object.keys(checkCard(card, pictures)), want));
  }

  it("needs a logo when the logo is the stamp", () => {
    assert.deepEqual(Object.keys(checkCard(ready(), { ...pictures, logo: false })), ["stamp"]);
  });
});
