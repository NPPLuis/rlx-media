"use client";

import { useBrandFonts } from "@/components/fonts/use-brand-fonts";
import type { BrandFont } from "@/lib/brands/fonts";

/** Loads the brand's fonts on a page that draws the brand's designs outside the editor. */
export function BrandFontFaces({ brandId, fonts }: { brandId: string; fonts: BrandFont[] }) {
  useBrandFonts(brandId, fonts);
  return null;
}
