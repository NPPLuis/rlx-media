"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";

const EVERY = 5000;

/**
 * Brings the page up to date soon after the card is scanned. It asks only
 * while someone looks at it. A lost connection changes nothing: the page stays
 * as it is and the next try may find it again.
 */
export function KeepFresh({ address, version }: { /** Answers with the card's version now. */ address: string; version: string }) {
  const router = useRouter();

  useEffect(() => {
    let live = true;
    const look = async () => {
      if (document.hidden) return;
      const response = await fetch(address, { cache: "no-store" }).catch(() => null);
      if (!live || !response?.ok) return;
      const now = (await response.json().catch(() => null)) as { version: string | null } | null;
      if (live && now && now.version !== version) router.refresh();
    };
    const timer = setInterval(() => void look(), EVERY);
    const onShow = () => void look();
    document.addEventListener("visibilitychange", onShow);
    return () => {
      live = false;
      clearInterval(timer);
      document.removeEventListener("visibilitychange", onShow);
    };
  }, [address, version, router]);

  return null;
}
