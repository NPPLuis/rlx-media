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
export function WalletButtons({
  locale,
  google,
  apple,
}: {
  locale: Locale;
  /** Null for a phone or a service without Google Wallet. */
  google: (() => Promise<Answer>) | null;
  /** The badge and the address of the card's file, null without Apple Wallet. */
  apple: { badge: string; card: string } | null;
}) {
  const words = customerWords[locale];
  const [message, setMessage] = useState<string>();
  const [pending, start] = useTransition();

  const add = () =>
    start(async () => {
      setMessage(undefined);
      const answer = await google!().catch((): Answer => ({ message: words.walletFailed }));
      if ("url" in answer) window.location.assign(answer.url);
      else setMessage(answer.message);
    });

  return (
    <div className="flex flex-col items-center gap-3">
      {/* eslint-disable @next/next/no-img-element -- small drawings with a size of their own */}
      {apple && (
        <a href={apple.card} className="rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50">
          <img src={apple.badge} alt={words.apple} height={50} className="h-[50px] w-auto" />
        </a>
      )}
      {google && (
        <button
          type="button"
          disabled={pending}
          aria-busy={pending}
          onClick={add}
          className="rounded-full outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
          <img src={`/wallet/google-${locale}.svg`} alt={words.google} height={55} className="h-[55px] w-auto" />
        </button>
      )}
      {/* eslint-enable @next/next/no-img-element */}
      <p role="alert" className="text-center text-sm text-destructive empty:hidden">
        {message}
      </p>
    </div>
  );
}
