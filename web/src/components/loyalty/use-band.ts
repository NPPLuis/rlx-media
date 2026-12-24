"use client";

import { useEffect, useState } from "react";

import type { Card, PictureKind } from "@/lib/loyalty/card";
import { toStyle } from "@/lib/loyalty/program";

import type { Picture, Pictures } from "./pictures";

/** The two bands the service draws. The card's web page shows Apple's. */
export type BandKind = "google" | "apple";

/** How long to wait after the last change before asking for a new drawing. */
const DELAY = 250;

/** The pictures that are not saved, or null for one taken away. A saved one is left out: the service has it. */
type Unsaved = Partial<Record<PictureKind, Picture | null>>;
type Request = Unsaved & { drawing: string };
const same = (a: Request, b: Request) =>
  a.drawing === b.drawing && a.logo === b.logo && a.stamp === b.stamp && a.empty === b.empty && a.background === b.background;

/**
 * The band of a card that is being edited, drawn by the service with the code
 * that draws the final one. Until a newer drawing arrives the last one stays,
 * marked as not current.
 */
export function useBand(brandId: string, card: Card, pictures: Pictures, saved: Pictures, stamps: number, kind: BandKind) {
  const [bands, setBands] = useState<Partial<Record<BandKind, { image: Blob; request: Request }>>>({});
  const [failed, setFailed] = useState<Request | null>(null);

  // Only what the band shows, so typing a text does not draw it again.
  const { style, stampsRequired } = card;
  const drawing = JSON.stringify({ band: kind, stamps, stamps_required: stampsRequired, style: toStyle(style) });
  const unsaved = (picture: PictureKind, used: boolean) => (used && pictures[picture] !== saved[picture] ? pictures[picture] : undefined);
  const logo = unsaved("logo", style.stamp === "logo");
  const stamp = unsaved("stamp", style.stamp === "picture");
  const empty = unsaved("empty", style.empty === "picture");
  const background = unsaved("background", style.background !== "color");

  useEffect(() => {
    const request = { drawing, logo, stamp, empty, background };
    const controller = new AbortController();
    const timer = setTimeout(async () => {
      const body = new FormData();
      body.set("drawing", drawing);
      for (const [name, picture] of Object.entries({ logo, stamp, empty, background })) {
        if (picture) body.set(name, picture.png, `${name}.png`);
        else if (picture === null) body.set(name, "");
      }
      try {
        const response = await fetch(`/dashboard/loyalty/${brandId}/preview`, { method: "POST", body, signal: controller.signal });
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
  }, [brandId, drawing, logo, stamp, empty, background, kind]);

  const now = { drawing, logo, stamp, empty, background };
  const band = bands[kind];
  return { image: band?.image ?? null, current: !!band && same(band.request, now), failed: !!failed && same(failed, now) };
}
