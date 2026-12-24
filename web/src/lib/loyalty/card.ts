// A loyalty card as the brand edits it: what each part may hold, what a new
// card starts with and what has to be right before it is saved. No React or
// DOM imports, so `node --test` runs it.

import type { BrandColor } from "@/lib/brands/api";

import { looks } from "./looks.ts";

export type Locale = "ro" | "en";

export type CardColors = {
  /** The card, and the band where no picture covers it. */
  background: string;
  text: string;
  label: string;
  stamp: string;
  /** The outline of a place without a stamp. */
  empty: string;
  /** Laid over the background picture so stamps stay readable. */
  overlay: string;
};

export type CardStyle = {
  colors: CardColors;
  /** Behind a logo with see-through parts. The editor picks it so the logo shows. */
  logoBackground: string;
  /** How much the overlay hides of the picture, in percent. */
  overlayOpacity: number;
  background: "color" | "picture" | "design";
  shape: "circle" | "rounded" | "square" | "none";
  stamp: "icon" | "logo" | "picture";
  icon: string;
  empty: "outline" | "faded" | "picture";
  rows: "auto" | "one" | "two";
  align: "left" | "center" | "right";
  /** The stamps' size, in percent of the largest that fits. */
  size: number;
};

export type CardTexts = {
  stamps: string;
  rewards: string;
  earned: string;
  terms: string;
  contact: string;
  /** Who answers for the customers' data and how to reach them. */
  operator: string;
  links: { label: string; url: string }[];
};

export type Card = {
  /** The brand's name on the card; empty for the name the brand has. */
  displayName: string;
  name: string;
  reward: string;
  stampsRequired: number;
  /** Stamps a card can get in a day; null for no limit. */
  dailyLimit: number | null;
  locale: Locale;
  style: CardStyle;
  /** The design the background picture was made from, and the version it had then. */
  design: { id: string; version: number } | null;
  texts: CardTexts;
};

/** The pictures a card can have of its own. */
export const pictureKinds = ["logo", "stamp", "empty", "background"] as const;
export type PictureKind = (typeof pictureKinds)[number];

export const MIN_STAMPS = 3;
export const MAX_STAMPS = 12;
export const MAX_DAILY = 10;
export const MIN_SIZE = 50;
export const MAX_LINKS = 5;

/** The most characters a text may have, kept in step with the loyalty service. */
export const limits = { displayName: 60, name: 60, reward: 80, label: 20, earned: 120, terms: 2000, contact: 300, operator: 300, linkLabel: 40, url: 500 };
/** Where Google Wallet may cut a text short on a small phone, from its API reference. */
export const googleLimits = { displayName: 20, name: 20, label: 9 };

/** The ready-made stamps. The service draws them, so its list has the same names. */
export const icons = [
  "star", "heart", "check", "gift", "crown", "coffee", "cup-soda", "croissant", "cookie", "ice-cream-cone", "pizza",
  "sandwich", "utensils", "beer", "wine", "scissors", "flower", "paw-print", "dumbbell", "shopping-bag", "book",
] as const;
export type StampIcon = (typeof icons)[number];

const words: Record<Locale, { name: string; stamps: string; rewards: string; earned: string }> = {
  ro: { name: "Card de fidelitate", stamps: "Ștampile", rewards: "Premii", earned: "Ai câștigat un premiu" },
  en: { name: "Loyalty card", stamps: "Stamps", rewards: "Rewards", earned: "You earned a reward" },
};

/** The brand's first card, filled in from the brand. */
export function newCard(brand: { colors: BrandColor[]; has_logo: boolean }, locale: Locale = "ro"): Card {
  const { name, ...texts } = words[locale];
  const { colors } = looks(brand.colors)[0];
  return {
    displayName: "",
    name,
    reward: "",
    stampsRequired: 8,
    dailyLimit: 1,
    locale,
    style: {
      colors,
      logoBackground: colors.background,
      overlayOpacity: 40,
      background: "color",
      shape: "circle",
      stamp: brand.has_logo ? "logo" : "icon",
      icon: "star",
      empty: "outline",
      rows: "auto",
      align: "center",
      size: 100,
    },
    design: null,
    texts: { ...texts, terms: "", contact: "", operator: "", links: [] },
  };
}

/** The card in another language. Texts the brand wrote stay; the ones a new card starts with are translated. */
export function inLocale(card: Card, locale: Locale): Card {
  const from = words[card.locale];
  const to = words[locale];
  const swap = (key: keyof typeof from, value: string) => (value === from[key] ? to[key] : value);
  return {
    ...card,
    locale,
    name: swap("name", card.name),
    texts: {
      ...card.texts,
      stamps: swap("stamps", card.texts.stamps),
      rewards: swap("rewards", card.texts.rewards),
      earned: swap("earned", card.texts.earned),
    },
  };
}

/**
 * The words under the stamps of a card: how far the round is, how many rewards
 * wait, and what the round earns or, when it is full, that it was earned.
 * `rewards` are the ones earned and not used yet.
 */
export function cardWords(
  card: Pick<Card, "locale" | "reward" | "stampsRequired"> & { texts: Pick<CardTexts, "stamps" | "rewards" | "earned"> },
  stamps: number,
  rewards: string[],
) {
  const { texts } = card;
  const earned = rewards.length > 0 && stamps % card.stampsRequired === 0;
  return {
    stamps: { label: texts.stamps, value: `${stamps} ${card.locale === "ro" ? "din" : "of"} ${card.stampsRequired}` },
    rewards: { label: texts.rewards, value: String(rewards.length) },
    message: earned ? texts.earned : card.reward,
    detail: earned ? rewards[0] : undefined,
  };
}

const HEX = /^#[0-9a-f]{6}$/;

/** The problems that keep a card from being saved, by field. */
export function checkCard(card: Card, pictures: Record<PictureKind, boolean>): Record<string, string> {
  const problems: Record<string, string> = {};
  const text = (field: string, label: string, value: string, most: number, required = true) => {
    if (required && !value.trim()) problems[field] = `Enter ${label}`;
    else if ([...value.trim()].length > most) problems[field] = `Use at most ${most} characters`;
  };
  const between = (field: string, value: number, least: number, most: number) => {
    if (!Number.isInteger(value) || value < least || value > most) problems[field] = `Choose a number from ${least} to ${most}`;
  };

  text("displayName", "a name", card.displayName, limits.displayName, false);
  text("name", "a name for the card", card.name, limits.name);
  text("reward", "the reward", card.reward, limits.reward);
  between("stampsRequired", card.stampsRequired, MIN_STAMPS, MAX_STAMPS);
  if (card.dailyLimit !== null) between("dailyLimit", card.dailyLimit, 1, MAX_DAILY);

  const { style, texts } = card;
  for (const [name, color] of Object.entries({ ...style.colors, logo: style.logoBackground })) {
    if (!HEX.test(color)) problems[`colors.${name}`] = "Enter a color as #rrggbb";
  }
  between("overlayOpacity", style.overlayOpacity, 0, 100);
  between("size", style.size, MIN_SIZE, 100);
  if (style.stamp === "icon" && !(icons as readonly string[]).includes(style.icon)) problems.stamp = "Choose an icon";
  if (style.stamp === "logo" && !pictures.logo) problems.stamp = "Add a logo or choose another stamp";
  if (style.stamp === "picture" && !pictures.stamp) problems.stamp = "Choose a picture for the stamp";
  if (style.empty === "picture" && !pictures.empty) problems.empty = "Choose a picture for the empty places";
  if (style.background === "picture" && !pictures.background) problems.background = "Choose a picture for the background";
  if (style.background === "design" && !(card.design && pictures.background)) problems.background = "Choose a design";

  text("texts.stamps", "a label", texts.stamps, limits.label);
  text("texts.rewards", "a label", texts.rewards, limits.label);
  text("texts.earned", "a message", texts.earned, limits.earned);
  text("texts.terms", "the terms", texts.terms, limits.terms, false);
  text("texts.contact", "the contact details", texts.contact, limits.contact, false);
  text("texts.operator", "who answers for the data", texts.operator, limits.operator, false);
  if (texts.links.length > MAX_LINKS) problems["texts.links"] = `A card can have at most ${MAX_LINKS} links`;
  texts.links.forEach((link, i) => {
    text(`texts.links.${i}`, "a name for the link", link.label, limits.linkLabel);
    if (!problems[`texts.links.${i}`] && !isWebAddress(link.url)) problems[`texts.links.${i}`] = "Enter an address that starts with http:// or https://";
  });
  return problems;
}

function isWebAddress(value: string) {
  try {
    return ["http:", "https:"].includes(new URL(value.trim()).protocol) && value.trim().length <= limits.url;
  } catch {
    return false;
  }
}
