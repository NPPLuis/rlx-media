// The brand files a subtitle job can transcribe and a cutout job can remove the
// background of. Used only on the web server.

import { canCutOut } from "@/lib/ai/jobs";
import { brandsRequest, type Resource } from "@/lib/brands/api";
import type { Page } from "@/lib/http";

/** How many of the newest files of each type the forms offer. */
export const SOURCES_PER_KIND = 100;

/**
 * The brand's videos and sound files that have sound, newest first. A video
 * the brands service found silent is left out; one it could not probe stays,
 * and the AI service says so if it holds no sound. Null when the brands
 * service cannot be reached.
 */
export async function readSources(brandId: string, token: string): Promise<Resource[] | null> {
  const lists = await Promise.all(
    (["video", "audio"] as const).map((type) =>
      brandsRequest<Page<Resource>>(
        `/brands/${encodeURIComponent(brandId)}/resources?type=${type}&sort=-created_at&per_page=${SOURCES_PER_KIND}`,
        { token },
      ),
    ),
  );
  const files: Resource[] = [];
  for (const list of lists) {
    if (!list.ok) return null;
    files.push(...list.data.data.filter((r) => r.has_audio !== false));
  }
  return files.sort((a, b) => b.created_at.localeCompare(a.created_at));
}

/**
 * The brand's newest images a cutout can be made from: PNG, JPEG or WebP of at
 * most 20 MiB, newest first. Null when the brands service cannot be reached.
 */
export async function readImages(brandId: string, token: string): Promise<Resource[] | null> {
  const list = await brandsRequest<Page<Resource>>(
    `/brands/${encodeURIComponent(brandId)}/resources?type=image&sort=-created_at&per_page=${SOURCES_PER_KIND}`,
    { token },
  );
  if (!list.ok) return null;
  return list.data.data.filter(canCutOut);
}
