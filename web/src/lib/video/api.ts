// Client for the video service. Used only on the web server.

import { serviceRequest, type Page, type RequestOptions, type Result } from "@/lib/http";

export const VIDEO_SERVICE_URL = process.env.VIDEO_SERVICE_URL ?? "http://localhost:8086";

export type ProjectSummary = {
  id: string;
  brand_id: string;
  name: string;
  width: number;
  height: number;
  fps: number;
  /** Where the last item ends, in milliseconds. */
  duration: number;
  version: number;
  created_by: string;
  updated_by: string;
  created_at: string;
  updated_at: string;
};

export type Project = ProjectSummary & { document: Record<string, unknown> };

/** A brand file a timeline can use, as the video service lists it. */
export type Media = {
  id: string;
  brand_id: string;
  name: string;
  content_type: string;
  kind: "video" | "audio" | "image";
  size_bytes: number;
  duration_ms: number | null;
  width: number | null;
  height: number | null;
  has_video: boolean | null;
  has_audio: boolean | null;
  has_thumbnail: boolean;
  added_at: string;
};

export async function videoRequest<T>(path: string, options?: RequestOptions): Promise<Result<T>> {
  return serviceRequest<T>(VIDEO_SERVICE_URL, "video", path, options);
}

/** The brand's files a timeline can use, newest first. Null when the service cannot be reached. */
export async function readMedia(brandId: string, token: string): Promise<Media[] | null> {
  const media: Media[] = [];
  for (let page = 1; page <= 10; page++) {
    const result = await videoRequest<Page<Media>>(
      `/brands/${encodeURIComponent(brandId)}/media?sort=-added_at&page=${page}&per_page=100`,
      { token },
    );
    if (!result.ok) return null;
    media.push(...result.data.data);
    if (page * 100 >= result.data.meta.total) break;
  }
  return media;
}
