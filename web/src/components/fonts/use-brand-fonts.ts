"use client";

import { useEffect, useState } from "react";

import { fontKey, weightDescriptor, type BrandFont } from "@/lib/brands/fonts";

/** The URL a brand file is loaded from, through the web server. */
export const brandFileUrl = (brandId: string, resourceId: string) => `/dashboard/brands/${brandId}/files/${resourceId}`;

// Faces stay registered for the whole visit, so going back to a page does not
// download the files again.
const registered = new Map<string, FontFace>();

/**
 * Registers the brand's font files with the browser under their family keys
 * and loads them. Returns a number that grows each time a batch has loaded, so
 * text measured before can be measured again.
 */
export function useBrandFonts(brandId: string, fonts: Pick<BrandFont, "name" | "weight" | "resource_id">[]) {
  const [loaded, setLoaded] = useState(0);
  useEffect(() => {
    if (fonts.length === 0 || typeof FontFace === "undefined") return;
    let live = true;
    const faces = fonts.map((font) => {
      const family = fontKey(font.name);
      const id = `${brandId}/${font.resource_id}/${family}/${font.weight}`;
      let face = registered.get(id);
      if (!face) {
        face = new FontFace(family, `url(${brandFileUrl(brandId, font.resource_id)})`, { weight: weightDescriptor(font.weight) });
        registered.set(id, face);
        document.fonts.add(face);
      }
      return face;
    });
    // A file that fails to load leaves its text in the fallback font.
    void Promise.allSettled(faces.map((face) => face.load())).then(() => {
      if (live) setLoaded((n) => n + 1);
    });
    return () => {
      live = false;
    };
  }, [brandId, fonts]);
  return loaded;
}
