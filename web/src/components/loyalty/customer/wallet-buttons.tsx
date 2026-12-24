"use client";

import { useState, useTransition } from "react";

import type { Locale } from "@/lib/loyalty/card";
import { customerWords } from "@/lib/loyalty/customer";

type Answer = { url: string } | { message: string };

/**
 * The buttons that put a card into the phone's wallet. They are the wallets'
 * own pictures in the card's language, which must be shown as they are: their
 * rules forbid any other button for this.
 */
export function WalletButtons({ locale, google }: { locale: Locale; google: () => Promise<Answer> }) {
  const words = customerWords[locale];
  const [message, setMessage] = useState<string>();
  const [pending, start] = useTransition();

  const add = () =>
    start(async () => {
      setMessage(undefined);
      const answer = await google().catch((): Answer => ({ message: words.walletFailed }));
      if ("url" in answer) window.location.assign(answer.url);
      else setMessage(answer.message);
    });

  return (
    <div className="flex flex-col items-center gap-3">
      <button
        type="button"
        disabled={pending}
        aria-busy={pending}
        onClick={add}
        className="rounded-full outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
      >
        {/* eslint-disable-next-line @next/next/no-img-element -- a small drawing with a size of its own */}
        <img src={`/wallet/google-${locale}.svg`} alt={words.google} height={55} className="h-[55px] w-auto" />
      </button>
      <p role="alert" className="text-center text-sm text-destructive empty:hidden">
        {message}
      </p>
    </div>
  );
}
