// The poster that invites customers to take a card: an A4 page in the card's
// colors, as SVG. No React or DOM imports, so `node --test` runs it.

import { wrapText, type FontWeight, type Measure } from "../design/scene.ts";
import type { Card, Locale } from "./card.ts";
import { qrPath } from "./qr.ts";

/** A4 with ten units to a millimeter. */
export const POSTER = { width: 2100, height: 2970 };

const words: Record<Locale, { every: (stamps: number) => string; scan: string; browser: string }> = {
  ro: { every: (n) => `la ${n} ștampile`, scan: "Scanează codul și ia-ți cardul", browser: "Se deschide în browser, fără aplicație" },
  en: { every: (n) => `for every ${n} stamps`, scan: "Scan the code and take your card", browser: "It opens in the browser, without an app" },
};

const CENTER = POSTER.width / 2;
const TEXT_WIDTH = 1740;
const QR = { side: 1040, top: 1290 };
/** The room above the QR code, for the brand and what a full card earns. */
const TOP = { from: 150, to: QR.top - 110 };
const LOGO = 280;

export type PosterParts = {
  card: Card;
  brandName: string;
  /** Where the QR code leads. */
  address: string;
  /** The logo as a data URL, and whether it sits on the color picked for it rather than filling its frame. */
  logo: { url: string; framed: boolean } | null;
  /** The Geist font as a data URL, so the file looks the same anywhere. */
  font: string;
  measure: Measure;
};

/** The poster as a standalone SVG file. */
export function posterSvg({ card, brandName, address, logo, font, measure }: PosterParts): string {
  const { colors, logoBackground } = card.style;
  const text = words[card.locale];
  const lines = (content: string, fontSize: number, fontWeight: FontWeight) =>
    wrapText({ text: content, width: TEXT_WIDTH, fontSize, fontWeight, fontFamily: "sans" }, measure);
  const line = (content: string, y: number, size: number, weight: FontWeight, fill: string) =>
    `<text x="${CENTER}" y="${round(y)}" font-size="${size}" font-weight="${weight}" fill="${fill}" text-anchor="middle">${escape(content)}</text>`;

  // The brand's name is on one line, however long it is.
  let brandSize = 72;
  while (brandSize > 40 && lines(brandName, brandSize, 500).length > 1) brandSize -= 4;

  // The reward is as large as leaves room for the rest.
  const above = (logo ? LOGO + 60 : 0) + 72 + 70;
  const below = 50 + 84;
  let size = 180;
  let reward = lines(card.reward, size, 600);
  while (size > 60 && above + reward.length * size * 1.1 + below > TOP.to - TOP.from) {
    size -= 10;
    reward = lines(card.reward, size, 600);
  }

  const parts: string[] = [];
  let y = TOP.from + (TOP.to - TOP.from - above - reward.length * size * 1.1 - below) / 2;
  if (logo) {
    const x = CENTER - LOGO / 2;
    const inset = logo.framed ? LOGO * 0.18 : 0;
    parts.push(
      `<clipPath id="logo"><rect x="${x}" y="${round(y)}" width="${LOGO}" height="${LOGO}" rx="${LOGO * 0.24}"/></clipPath>`,
      logo.framed ? `<rect x="${x}" y="${round(y)}" width="${LOGO}" height="${LOGO}" rx="${LOGO * 0.24}" fill="${logoBackground}"/>` : "",
      `<image href="${escape(logo.url)}" x="${x + inset}" y="${round(y + inset)}" width="${LOGO - 2 * inset}" height="${LOGO - 2 * inset}" clip-path="url(#logo)"/>`,
    );
    y += LOGO + 60;
  }
  // Text is placed by its baseline, about four fifths down its line.
  parts.push(line(lines(brandName, brandSize, 500)[0], y + 58, brandSize, 500, colors.label));
  y += 72 + 70;
  for (const row of reward) {
    parts.push(line(row, y + size * 0.86, size, 600, colors.text));
    y += size * 1.1;
  }
  parts.push(line(text.every(card.stampsRequired), y + 50 + 67, 84, 500, colors.text));

  const { side, path } = qrPath(address);
  parts.push(
    // Black on white whatever the card's colors are, or phones cannot read it.
    `<rect x="${CENTER - QR.side / 2}" y="${QR.top}" width="${QR.side}" height="${QR.side}" rx="64" fill="#ffffff"/>`,
    `<svg x="${CENTER - QR.side / 2}" y="${QR.top}" width="${QR.side}" height="${QR.side}" viewBox="0 0 ${side} ${side}"><path d="${path}" fill="#000000"/></svg>`,
    line(text.scan, 2510, 92, 600, colors.text),
    line(text.browser, 2610, 56, 400, colors.label),
    line(address.replace(/^https?:\/\//, ""), 2820, 50, 400, colors.label),
  );

  return [
    `<svg xmlns="http://www.w3.org/2000/svg" width="210mm" height="297mm" viewBox="0 0 ${POSTER.width} ${POSTER.height}" font-family="Geist Design, sans-serif">`,
    `<style>@font-face{font-family:"Geist Design";src:url(${font}) format("woff2");font-weight:100 900}</style>`,
    `<rect width="${POSTER.width}" height="${POSTER.height}" fill="${colors.background}"/>`,
    ...parts,
    "</svg>",
  ].join("");
}

const round = (n: number) => Math.round(n * 10) / 10;
const escape = (text: string) => text.replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]!);
