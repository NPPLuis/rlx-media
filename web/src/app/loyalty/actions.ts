"use server";

import { requireAccount } from "@/lib/auth/session";
import { designsRequest, type Design, type DesignSummary } from "@/lib/designs/api";
import type { Page } from "@/lib/http";

/** The brand's designs, for the background of its card. Null when they could not be read. */
export async function listDesigns(brandId: string): Promise<DesignSummary[] | null> {
  const { token } = await requireAccount();
  const result = await designsRequest<Page<DesignSummary>>(
    `/brands/${encodeURIComponent(brandId)}/designs?sort=-updated_at&per_page=100`,
    { token },
  );
  return result.ok ? result.data.data : null;
}

/** One design of the brand with its document, to draw it. Null when it cannot be opened. */
export async function openDesign(brandId: string, designId: string): Promise<Design | null> {
  const { token } = await requireAccount();
  const result = await designsRequest<Design>(`/designs/${encodeURIComponent(designId)}`, { token });
  return result.ok && result.data.brand_id === brandId ? result.data : null;
}
