import type { ReactNode } from "react";

import type { CardColors, cardWords } from "@/lib/loyalty/card";
import { cn } from "@/lib/utils";

/** The size of the band the card's web page shows, the same as Apple Wallet's. */
export const BAND_RATIO = "1125 / 432";

/**
 * A card as its own web page shows it. The editor's preview is made of the
 * same pieces, so the brand sees what its customers get.
 */
export function WebCard({
  colors,
  brand,
  name,
  logo,
  band,
  words,
  code,
  written,
}: {
  colors: Pick<CardColors, "background" | "text" | "label">;
  /** The brand's name on the card. */
  brand: string;
  name: string;
  /** 40 pixels high. */
  logo: ReactNode;
  /** As wide as the card, in BAND_RATIO. */
  band: ReactNode;
  words: ReturnType<typeof cardWords>;
  /** The QR code, and the code written under it. */
  code?: ReactNode;
  written?: string;
}) {
  const { background, text, label } = colors;
  return (
    <div className="w-full overflow-hidden rounded-3xl text-left" style={{ backgroundColor: background, color: text }}>
      <div className="flex items-center gap-3 px-6 pt-6 pb-5">
        {logo}
        <div className="min-w-0">
          <p className="truncate text-sm" style={{ color: label }}>
            {brand}
          </p>
          <p className="truncate font-semibold">{name}</p>
        </div>
      </div>
      {band}
      <div className="flex justify-between gap-4 px-6 pt-5">
        {[words.stamps, words.rewards].map(({ label: title, value }, i) => (
          <p key={title} className={cn("flex min-w-0 flex-col", i > 0 && "items-end text-right")}>
            <span className="max-w-full truncate text-xs" style={{ color: label }}>
              {title}
            </span>
            <span className="text-xl font-semibold tabular-nums">{value}</span>
          </p>
        ))}
      </div>
      <div className="flex flex-col items-center gap-5 px-6 pt-4 pb-6 text-center">
        <div>
          <p className="font-semibold text-balance">{words.message}</p>
          {words.detail && (
            <p className="text-sm text-balance" style={{ color: label }}>
              {words.detail}
            </p>
          )}
        </div>
        {code}
        {written && (
          <p className="-mt-1 text-sm tracking-[0.12em] tabular-nums" style={{ color: label }}>
            {written}
          </p>
        )}
      </div>
    </div>
  );
}
