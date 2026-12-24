"use client";

import { useEffect, useState } from "react";

import type { Card } from "@/lib/loyalty/card";

import type { Picture, Pictures } from "./pictures";

/** The two bands the service draws. The card's web page shows Apple's. */
export type BandKind = "google" | "apple";

/** How long to wait after the last change before asking for a new drawing. */
const DELAY = 250;

type Request = { drawing: string; stamp: Picture | null; empty: Picture | null; background: Picture | null };
const same = (a: Request, b: Request) => a.drawing === b.drawing && a.stamp === b.stamp && a.empty === b.empty && a.background === b.background;

/**
 * The band of a card that is being edited, drawn by the service with the code
 * that draws the final one. Until a newer drawing arrives the last one stays,
 * marked as not current.
 */
export function useBand(brandId: string, card: Card, pictures: Pictures, stamps: number, kind: BandKind) {
  const [bands, setBands] = useState<Partial<Record<BandKind, { image: Blob; request: Request }>>>({});
  const [failed, setFailed] = useState<Request | null>(null);

  // Only what the band shows, so typing a text does not draw it again.
  const { style, stampsRequired } = card;
  const drawing = JSON.stringify({ band: kind, stamps, stampsRequired, style });
  const stamp = style.stamp === "logo" ? pictures.logo : style.stamp === "picture" ? pictures.stamp : null;
  const empty = style.empty === "picture" ? pictures.empty : null;
  const background = style.background === "color" ? null : pictures.background;

  useEffect(() => {
    const request = { drawing, stamp, empty, background };
    const controller = new AbortController();
    const timer = setTimeout(async () => {
      const body = new FormData();
      body.set("drawing", drawing);
      for (const [name, picture] of Object.entries({ stamp, empty, background })) if (picture) body.set(name, picture.png, `${name}.png`);
      try {
        const response = await fetch(`/loyalty/${brandId}/preview`, { method: "POST", body, signal: controller.signal });
        if (!response.ok) throw new Error(`The preview answered ${response.status}`);
        const image = await response.blob();
        setBands((current) => ({ ...current, [kind]: { image, request } }));
      } catch {
        if (!controller.signal.aborted) setFailed(request);
      }
    }, DELAY);
    return () => {
      clearTimeout(timer);
      controller.abort();
    };
  }, [brandId, drawing, stamp, empty, background, kind]);

  const now = { drawing, stamp, empty, background };
  const band = bands[kind];
  return { image: band?.image ?? null, current: !!band && same(band.request, now), failed: !!failed && same(failed, now) };
}
