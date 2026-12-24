// The loyalty service's program, and how it becomes the card the editor works
// with and back. No React or DOM imports, so `node --test` runs it.

import type { Card, CardStyle, Locale, PictureKind } from "./card.ts";

export type ProgramStatus = "draft" | "active" | "paused";

/** How a program's card looks, the way the service stores it. */
export type ProgramStyle = {
  version: 1;
  background: string;
  text: string;
  label: string;
  stamp: string;
  empty: string;
  overlay: string;
  overlay_opacity: number;
  logo_background: string;
  backdrop: "color" | "image";
  stamp_mark: "icon" | "logo" | "image";
  icon: string;
  shape: CardStyle["shape"];
  empty_slot: "outline" | "faded" | "image";
  rows: CardStyle["rows"];
  align: CardStyle["align"];
  size: number;
};

export type ProgramTexts = {
  version: 1;
  stamps_label: string;
  rewards_label: string;
  reward_message: string;
  terms: string;
  contact: string;
  operator: string;
  links: { label: string; url: string }[];
};

export type Program = {
  id: string;
  brand_id: string;
  /** Names the program in the address customers open. */
  slug: string;
  /** Where customers get a card, the address on the posters. */
  join_url: string;
  status: ProgramStatus;
  name: string;
  /** Null for the name the brand has. */
  display_name: string | null;
  reward: string;
  stamps_required: number;
  daily_limit: number | null;
  timezone: string;
  locale: Locale;
  style: ProgramStyle;
  texts: ProgramTexts;
  images: Record<PictureKind, boolean>;
  background_design: { id: string; version: number } | null;
  /** Grows with every change that shows on the card. */
  design_version: number;
  /** Grows with every change. */
  version: number;
  created_at: string;
  updated_at: string;
};

/** What the service takes to create a program or replace its settings. */
export type ProgramSettings = Pick<
  Program,
  "status" | "name" | "display_name" | "reward" | "stamps_required" | "daily_limit" | "timezone" | "locale" | "style" | "texts"
> & { version: number };

export function toStyle(style: CardStyle): ProgramStyle {
  const { colors } = style;
  return {
    version: 1,
    ...colors,
    overlay_opacity: style.overlayOpacity,
    logo_background: style.logoBackground,
    backdrop: style.background === "color" ? "color" : "image",
    stamp_mark: style.stamp === "picture" ? "image" : style.stamp,
    icon: style.icon,
    shape: style.shape,
    empty_slot: style.empty === "picture" ? "image" : style.empty,
    rows: style.rows,
    align: style.align,
    size: style.size,
  };
}

/** The settings that save a card. The rest of the program, such as its state, comes from the stored one. */
export function toSettings(card: Card, version: number, stored: Pick<Program, "status" | "timezone"> | null): ProgramSettings {
  const { texts } = card;
  return {
    version,
    status: stored?.status ?? "draft",
    name: card.name.trim(),
    display_name: card.displayName.trim() || null,
    reward: card.reward.trim(),
    stamps_required: card.stampsRequired,
    daily_limit: card.dailyLimit,
    timezone: stored?.timezone ?? "Europe/Bucharest",
    locale: card.locale,
    style: toStyle(card.style),
    texts: {
      version: 1,
      stamps_label: texts.stamps.trim(),
      rewards_label: texts.rewards.trim(),
      reward_message: texts.earned.trim(),
      terms: texts.terms.trim(),
      contact: texts.contact.trim(),
      operator: texts.operator.trim(),
      links: texts.links.map((link) => ({ label: link.label.trim(), url: link.url.trim() })),
    },
  };
}

export function toCard(program: Pick<Program, "name" | "display_name" | "reward" | "stamps_required" | "daily_limit" | "locale" | "style" | "texts" | "background_design">): Card {
  const { style, texts } = program;
  const { background, text, label, stamp, empty, overlay } = style;
  return {
    displayName: program.display_name ?? "",
    name: program.name,
    reward: program.reward,
    stampsRequired: program.stamps_required,
    dailyLimit: program.daily_limit,
    locale: program.locale,
    style: {
      colors: { background, text, label, stamp, empty, overlay },
      logoBackground: style.logo_background,
      overlayOpacity: style.overlay_opacity,
      background: style.backdrop === "color" ? "color" : program.background_design ? "design" : "picture",
      shape: style.shape,
      stamp: style.stamp_mark === "image" ? "picture" : style.stamp_mark,
      icon: style.icon,
      empty: style.empty_slot === "image" ? "picture" : style.empty_slot,
      rows: style.rows,
      align: style.align,
      size: style.size,
    },
    design: program.background_design,
    texts: {
      stamps: texts.stamps_label,
      rewards: texts.rewards_label,
      earned: texts.reward_message,
      terms: texts.terms,
      contact: texts.contact,
      operator: texts.operator,
      links: texts.links,
    },
  };
}

const editorFields: Record<string, string> = {
  display_name: "displayName",
  stamps_required: "stampsRequired",
  daily_limit: "dailyLimit",
  "style.logo_background": "colors.logo",
  "style.overlay_opacity": "overlayOpacity",
  "style.backdrop": "background",
  "style.stamp_mark": "stamp",
  "style.icon": "stamp",
  "style.empty_slot": "empty",
  "style.size": "size",
  "texts.stamps_label": "texts.stamps",
  "texts.rewards_label": "texts.rewards",
  "texts.reward_message": "texts.earned",
};

/** The editor's name for a field the service refused, such as "colors.stamp" for "style.stamp". */
export function editorField(field: string): string {
  return (
    editorFields[field] ??
    field.replace(/^texts\.links\[(\d+)\].*$/, "texts.links.$1").replace(/^style\.(background|text|label|stamp|empty|overlay)$/, "colors.$1")
  );
}
