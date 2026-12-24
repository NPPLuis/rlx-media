import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { newCard, type Card } from "./card.ts";
import { editorField, toCard, toSettings, type Program } from "./program.ts";

const card: Card = {
  ...newCard({ colors: [{ name: "Roast", hex: "#3b2417" }], has_logo: true }),
  displayName: "Northwind",
  reward: "O cafea gratuită",
  dailyLimit: null,
};

/** What the service would store for a card. */
const stored = (saved: Card, more: Partial<Program> = {}): Program => ({
  ...toSettings(saved, 1, null),
  id: "",
  brand_id: "",
  slug: "northwind",
  join_url: "",
  images: { logo: true, stamp: false, empty: false, background: false },
  background_design: saved.design,
  design_version: 1,
  created_at: "",
  updated_at: "",
  ...more,
});

describe("toSettings and toCard", () => {
  it("bring back the card that was saved", () => {
    const design = { id: "d", version: 3 };
    const cards: Card[] = [
      card,
      { ...card, displayName: "", dailyLimit: 4, locale: "en", texts: { ...card.texts, terms: "One\ntwo", contact: "0268", operator: "Northwind SRL", links: [{ label: "Site", url: "https://a.example" }] } },
      { ...card, style: { ...card.style, stamp: "picture", empty: "picture", background: "picture" } },
      { ...card, design, style: { ...card.style, stamp: "icon", empty: "faded", background: "design" } },
      // The design's picture is kept while the card shows its color.
      { ...card, design, style: { ...card.style, background: "color" } },
    ];
    for (const c of cards) assert.deepEqual(toCard(stored(c)), c);
  });

  it("make a draft of a new program and keep the state of a saved one", () => {
    const first = toSettings(card, 0, null);
    assert.equal(first.status, "draft");
    assert.equal(first.timezone, "Europe/Bucharest");
    assert.equal(first.version, 0);
    const next = toSettings(card, 7, { status: "paused", timezone: "Europe/London" });
    assert.deepEqual([next.status, next.timezone, next.version], ["paused", "Europe/London", 7]);
  });

  it("trim the texts, and an empty name on the card is the brand's own", () => {
    const settings = toSettings({ ...card, displayName: "  ", name: " Card ", texts: { ...card.texts, links: [{ label: " Site ", url: " https://a.example " }] } }, 1, null);
    assert.equal(settings.display_name, null);
    assert.equal(settings.name, "Card");
    assert.deepEqual(settings.texts.links, [{ label: "Site", url: "https://a.example" }]);
  });

  it("send only the fields the service knows", () => {
    assert.deepEqual(Object.keys(toSettings(card, 1, null).style).sort(), [
      "align", "backdrop", "background", "empty", "empty_slot", "icon", "label", "logo_background", "overlay", "overlay_opacity",
      "rows", "shape", "size", "stamp", "stamp_mark", "text", "version",
    ]);
  });
});

describe("editorField", () => {
  it("names the field the editor shows the problem at", () => {
    const names: Record<string, string> = {
      name: "name",
      reward: "reward",
      display_name: "displayName",
      stamps_required: "stampsRequired",
      "style.background": "colors.background",
      "style.empty": "colors.empty",
      "style.empty_slot": "empty",
      "style.stamp_mark": "stamp",
      "texts.stamps_label": "texts.stamps",
      "texts.terms": "texts.terms",
      "texts.links[2].url": "texts.links.2",
      "texts.links": "texts.links",
    };
    for (const [field, want] of Object.entries(names)) assert.equal(editorField(field), want, field);
  });
});
