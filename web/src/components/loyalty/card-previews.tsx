import type { ReactNode } from "react";
import { QrCodeIcon } from "@/components/icons";

import { cardWords, type Card, type StampIcon } from "@/lib/loyalty/card";
import { iconOn, readableOn } from "@/lib/loyalty/looks";
import { cn } from "@/lib/utils";

import { BlobImage } from "./blob-image";
import type { Picture } from "./pictures";
import { stampIcons } from "./stamp-icon";
import { WebCard } from "./web-card";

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
const CODE = "K7MP 3XQA";
const words = { ro: { name: "Nume" }, en: { name: "Name" } };

const sheet = "w-[300px] shrink-0 overflow-hidden text-left";

/**
 * The logo as the service draws it. A cut-out logo sits inside a frame on the
 * color picked for it, or on the card itself when it shows there; any other
 * fills the frame. A brand without a logo gets the icon of its stamps.
 */
function Logo({ card, logo, className, round = false }: { card: Card; logo: Picture | null; className: string; round?: boolean }) {
  const { colors, icon, logoBackground } = card.style;
  if (!logo) {
    const Icon = stampIcons[icon as StampIcon]?.icon ?? stampIcons.star.icon;
    return (
      <span className={cn("flex aspect-square shrink-0 items-center justify-center", className)} style={{ backgroundColor: colors.stamp, color: iconOn(colors) }}>
        <Icon className="size-[62%]" />
      </span>
    );
  }
  const cutout = logo.cutout.length > 0;
  if (cutout && !round && logoBackground === colors.background) {
    return (
      <span className={cn("shrink-0", className)}>
        <BlobImage blob={logo.png} className="h-full w-auto max-w-28 object-contain object-left" />
      </span>
    );
  }
  return (
    <span className={cn("flex aspect-square shrink-0 items-center justify-center overflow-hidden", className)} style={{ backgroundColor: cutout ? logoBackground : undefined }}>
      <BlobImage blob={logo.png} className={cutout ? "size-[62%] object-contain" : "size-full object-cover"} />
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

/** The card's own page, the only one that follows every choice. */
export function WebPreview({ card, name, logo, stamps, band }: PreviewProps) {
  return (
    <div className="w-[300px] shrink-0">
      <WebCard
        colors={card.style.colors}
        brand={name}
        name={card.name}
        logo={<Logo card={card} logo={logo} className="h-10 rounded-lg" />}
        band={band}
        words={cardWords(card, stamps, stamps >= card.stampsRequired ? [card.reward] : [])}
        code={<Code />}
        written={CODE}
      />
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
        <Logo card={card} logo={logo} className="h-16 rounded-full" round />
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
          <Logo card={card} logo={logo} className="h-8 rounded-sm" />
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
