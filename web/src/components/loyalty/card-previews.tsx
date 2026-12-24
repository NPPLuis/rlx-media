import type { ReactNode } from "react";
import { QrCodeIcon } from "lucide-react";

import { initials } from "@/lib/initials";
import type { Card } from "@/lib/loyalty/card";
import { readableOn } from "@/lib/loyalty/looks";
import { cn } from "@/lib/utils";

import { BlobImage } from "./blob-image";
import type { Picture } from "./pictures";

export type PreviewProps = {
  card: Card;
  /** The name shown: the card's own or else the brand's. */
  name: string;
  logo: Picture | null;
  /** How many stamps the card in the preview has. */
  stamps: number;
  band: ReactNode;
};

// A customer who does not exist, the same in every preview.
const CUSTOMER = "Ana";
const CODE = "K7MP3XQA";
const words = {
  ro: { name: "Nume", of: "din" },
  en: { name: "Name", of: "of" },
};

const sheet = "w-[300px] shrink-0 overflow-hidden text-left";

/**
 * The logo in a frame. A cut-out logo sits inside it on the color picked for
 * it, or on the card itself when it shows there; any other fills the frame.
 */
function Logo({ card, logo, name, className, round = false }: { card: Card; logo: Picture | null; name: string; className: string; round?: boolean }) {
  if (!logo) {
    return (
      <span className={cn("flex items-center justify-center overflow-hidden bg-current/15 text-sm font-medium", className)}>
        <span>{initials(name)}</span>
      </span>
    );
  }
  const { logoBackground, colors } = card.style;
  const framed = logo.cutout.length > 0 && logoBackground !== colors.background;
  return (
    <span className={cn("flex items-center justify-center overflow-hidden", className)} style={{ backgroundColor: framed ? logoBackground : undefined }}>
      <BlobImage
        blob={logo.png}
        className={cn(logo.cutout.length === 0 && round ? "size-full object-cover" : framed || round ? "size-[66%] object-contain" : "size-full object-contain")}
      />
    </span>
  );
}

/** Stands for the code: a real one would open a card that does not exist. */
function Code({ className }: { className?: string }) {
  return (
    <span className={cn("flex size-28 items-center justify-center rounded-xl bg-white text-black", className)}>
      <QrCodeIcon className="size-20" strokeWidth={1.25} />
    </span>
  );
}

function Value({ label, value, labelColor, end = false }: { label: string; value: string; labelColor?: string; end?: boolean }) {
  return (
    <span className={cn("flex min-w-0 flex-col", end && "items-end text-right")}>
      <span className="max-w-full truncate text-xs" style={{ color: labelColor }}>
        {label}
      </span>
      <span className="max-w-full truncate text-base tabular-nums">{value}</span>
    </span>
  );
}

const count = (card: Card, stamps: number) => `${stamps}/${card.stampsRequired}`;
const rewards = (card: Card, stamps: number) => (stamps >= card.stampsRequired ? "1" : "0");

/**
 * The card's own page. The same pieces make the page customers open, so the
 * brand decides everything on it.
 */
export function WebCard({ card, name, logo, stamps, band }: PreviewProps) {
  const { background, text, label } = card.style.colors;
  const full = stamps >= card.stampsRequired;
  return (
    <div className={cn(sheet, "rounded-3xl")} style={{ backgroundColor: background, color: text }}>
      <div className="flex items-center gap-3 px-5 pt-5 pb-4">
        <Logo card={card} logo={logo} name={name} className="size-10 shrink-0 rounded-lg" />
        <div className="min-w-0">
          <p className="truncate text-sm" style={{ color: label }}>
            {name}
          </p>
          <p className="truncate font-medium">{card.name}</p>
        </div>
      </div>
      {band}
      <div className="flex flex-col items-center gap-4 px-5 pt-4 pb-6 text-center">
        <div>
          <p className="font-medium tabular-nums">
            {full ? card.texts.earned : `${stamps} ${words[card.locale].of} ${card.stampsRequired}`}
          </p>
          <p className="text-sm" style={{ color: label }}>
            {card.reward}
          </p>
        </div>
        <Code />
        <p className="font-mono text-xs" style={{ color: label }}>
          {CODE}
        </p>
      </div>
    </div>
  );
}

/** Google Wallet's default layout for loyalty cards. Google picks the text color, cuts the logo to a circle and rounds the picture's edges. */
export function GoogleCard({ card, name, logo, stamps, band }: PreviewProps) {
  const { background } = card.style.colors;
  const color = { backgroundColor: background, color: readableOn(background) };
  return (
    <div className={cn(sheet, "rounded-[28px]")} style={color}>
      <div className="relative z-10 flex flex-col items-center rounded-b-[18px] px-5 pt-6 pb-4 text-center" style={color}>
        <Logo card={card} logo={logo} name={name} className="size-16 rounded-full" round />
        <p className="mt-3 w-full truncate text-sm">{name}</p>
        <p className="line-clamp-2 w-full text-xl leading-tight">{card.name}</p>
        <Code className="mt-4" />
        <p className="mt-2 text-xs">{CODE}</p>
        <div className="mt-4 flex w-full justify-between gap-4 text-left">
          <Value label={card.texts.stamps} value={count(card, stamps)} />
          <Value label={card.texts.rewards} value={rewards(card, stamps)} end />
        </div>
      </div>
      <div className="-my-[18px]">{band}</div>
      <div className="relative z-10 rounded-t-[18px] px-5 pt-4 pb-6" style={color}>
        <Value label={words[card.locale].name} value={CUSTOMER} />
      </div>
    </div>
  );
}

/** Apple Wallet's layout for store cards: a header, the strip, one row of fields and the code. */
export function AppleCard({ card, name, logo, stamps, band }: PreviewProps) {
  const { background, text, label } = card.style.colors;
  return (
    <div className={cn(sheet, "rounded-xl")} style={{ backgroundColor: background, color: text }}>
      <div className="flex items-center justify-between gap-3 px-3 py-2.5">
        <span className="flex min-w-0 items-center gap-2">
          <Logo card={card} logo={logo} name={name} className="size-8 shrink-0 rounded-sm" />
          <span className="truncate text-sm font-medium">{name}</span>
        </span>
        <Value label={card.texts.stamps} value={count(card, stamps)} labelColor={label} end />
      </div>
      {band}
      <div className="flex justify-between gap-4 px-3 pt-2.5">
        <Value label={card.texts.rewards} value={rewards(card, stamps)} labelColor={label} />
        <Value label={words[card.locale].name} value={CUSTOMER} labelColor={label} end />
      </div>
      <div className="flex justify-center pt-10 pb-4">
        <Code className="rounded-md" />
      </div>
    </div>
  );
}
