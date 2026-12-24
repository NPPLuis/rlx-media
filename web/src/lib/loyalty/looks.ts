// Color sets a brand can start its loyalty card from, made from its own colors
// and always readable. No React or DOM imports, so `node --test` runs it.

import type { BrandColor } from "@/lib/brands/api";

import type { CardColors } from "./card.ts";
import { STAMP_CONTRAST, TEXT_CONTRAST, checkContrast, mix, visiblePart, type Surface } from "./contrast.ts";

export type Look = { id: string; name: string; colors: CardColors };

const BLACK = "#111111";
const WHITE = "#ffffff";

/**
 * The looks for a brand, the one closest to it first. A brand without colors
 * gets a dark and a light one. `onStamp` is what shows of the picture on each
 * stamp, which the stamp color has to leave visible.
 */
export function looks(brandColors: BrandColor[], onStamp: string[] = []): Look[] {
  const palette = [...new Set(brandColors.map((c) => c.hex.toLowerCase()))];
  const all: Look[] = [
    ...palette.slice(0, 2).map((hex, i) => ({ id: `brand-${i + 1}`, name: brandColors.find((c) => c.hex.toLowerCase() === hex)!.name, colors: colorsOn(hex, palette, onStamp) })),
    { id: "dark", name: "Dark", colors: colorsOn(BLACK, palette, onStamp) },
    { id: "light", name: "Light", colors: colorsOn(WHITE, palette, onStamp) },
  ];
  return all.filter((look, i) => all.findIndex((l) => l.colors.background === look.colors.background) === i);
}

/** The black or white that is easier to read on a color. */
export const readableOn = (color: string) =>
  checkContrast(WHITE, 1, color).ratio >= checkContrast(BLACK, 1, color).ratio ? WHITE : BLACK;

/** The color of an icon on a stamp: the card's own, as if it was cut out, or else black or white. The service picks it the same way. */
export const iconOn = ({ stamp, background }: CardColors) => {
  if (checkContrast(background, STAMP_CONTRAST, stamp).enough) return background;
  return checkContrast("#000000", 1, stamp).ratio > checkContrast(WHITE, 1, stamp).ratio ? "#000000" : WHITE;
};

/**
 * What goes behind a logo with see-through parts: the card's own color when
 * most of the logo shows on it, or else the stamp color, white or black.
 */
export function behindLogo(logo: string[], colors: CardColors): string {
  const choices = [colors.background, colors.stamp, WHITE, BLACK].map((color) => ({ color, shows: visiblePart(logo, color) }));
  return (choices.find((c) => c.shows >= 0.75) ?? choices.reduce((best, c) => (c.shows > best.shows ? c : best))).color;
}

function colorsOn(background: string, palette: string[], onStamp: string[]): CardColors {
  const text = enough(readableOn(background), TEXT_CONTRAST, background);
  // The first of the brand's other colors that stands out as it is, or else the
  // first of them made to.
  const others = palette.filter((hex) => hex !== background);
  const stamp =
    others.find((hex) => checkContrast(hex, STAMP_CONTRAST, background, onStamp).enough) ??
    enough(others[0] ?? text, STAMP_CONTRAST, background, onStamp);
  return {
    background,
    text,
    label: enough(mix(text, background, 0.25), TEXT_CONTRAST, background),
    stamp,
    empty: mix(stamp, background, 0.45),
    overlay: background,
  };
}

const enough = (color: string, least: number, ...surfaces: Surface[]) => checkContrast(color, least, ...surfaces).suggestion ?? color;
