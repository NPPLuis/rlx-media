import type { ReactNode } from "react";

import { cardWords } from "@/lib/loyalty/card";
import { codeToScan, writtenCode } from "@/lib/loyalty/codes";
import { customerWords, pictureUrl, placesFilled, type CustomerCard, type PublicProgram } from "@/lib/loyalty/customer";
import { qrPath } from "@/lib/loyalty/qr";

import { BAND_RATIO, WebCard } from "../web-card";
import { FollowingPicture } from "./follow";

type Shown = Pick<CustomerCard, "stamps" | "stamps_required" | "reward" | "rewards"> & { code?: string };

/** A program's card on the pages of its customers: an empty one to take, or their own with its code. */
export function CustomerWebCard({ program, card }: { program: PublicProgram; card?: CustomerCard }) {
  const { style, texts, locale } = program;
  const shown: Shown = card ?? { stamps: 0, stamps_required: program.stamps_required, reward: program.reward, rewards: [] };
  const filled = placesFilled(shown);
  const words = cardWords(
    { locale, reward: shown.reward, stampsRequired: shown.stamps_required, texts: { stamps: texts.stamps_label, rewards: texts.rewards_label, earned: texts.reward_message } },
    filled,
    shown.rewards.map((reward) => reward.title),
  );
  return (
    <WebCard
      colors={style}
      brand={program.brand_name}
      name={program.name}
      /* eslint-disable @next/next/no-img-element -- the service draws these at the size they are shown */
      logo={<img src={pictureUrl(program, "wide-logo.png")} alt="" className="h-10 w-auto max-w-28 shrink-0 object-contain object-left" />}
      /* eslint-enable @next/next/no-img-element */
      band={
        <FollowingPicture
          src={pictureUrl(program, `strip-${filled}-of-${shown.stamps_required}.png`)}
          alt={customerWords[locale].stamps(filled, shown.stamps_required)}
          ratio={BAND_RATIO}
          className="w-full"
        />
      }
      words={words}
      code={shown.code && <Code label={customerWords[locale].qr} code={shown.code} />}
      written={shown.code && writtenCode(shown.code)}
    />
  );
}

/** The code the counter scans. Black on white whatever the card's colors are, or phones cannot read it. */
function Code({ code, label }: { code: string; label: string }): ReactNode {
  const { side, path } = qrPath(codeToScan(code));
  return (
    <svg role="img" aria-label={label} viewBox={`0 0 ${side} ${side}`} className="size-52 rounded-xl bg-white">
      <path d={path} fill="#000000" />
    </svg>
  );
}
