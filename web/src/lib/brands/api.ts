// Client for the brands service. Like the auth client, it is only used on the
// web server; the browser never calls the service.

import type { BrandFont } from "@/lib/brands/fonts";
import { serviceFile, serviceRequest, type RequestOptions, type Result } from "@/lib/http";

export const BRANDS_SERVICE_URL = process.env.BRANDS_SERVICE_URL ?? "http://localhost:8082";

/** Upload limits, kept in step with the service's defaults. */
export const MAX_RESOURCE_BYTES = 100 * 1024 * 1024;
export const MAX_LOGO_BYTES = 5 * 1024 * 1024;
export const MAX_COLORS = 12;
export const MAX_SHORT_DESCRIPTION = 280;

export type BrandRole = "owner" | "editor" | "viewer";

export type BrandColor = { name: string; hex: string };

export type BrandSummary = {
  id: string;
  name: string;
  short_description: string;
  has_logo: boolean;
  role: BrandRole;
  colors: BrandColor[];
  resource_count: number;
  collaborator_count: number;
  created_at: string;
  updated_at: string;
};

export type Brand = BrandSummary & {
  /** Font files from the library; files with the same name form a family. */
  fonts: BrandFont[];
  /** BlockNote blocks. */
  description: unknown[];
  storage_bytes: number;
  owner: { id: string; name: string; email: string };
};

export type Resource = {
  id: string;
  name: string;
  content_type: string;
  kind: "image" | "video" | "audio" | "document" | "other";
  size_bytes: number;
  /** Null at the top of the library. */
  folder_id: string | null;
  /** Lowercase, alphabetical. */
  tags: string[];
  uploaded_by: { id: string; name: string };
  created_at: string;
  /** What FFprobe found in a video, audio or image file; null when not probed or not applicable. */
  duration_ms: number | null;
  width: number | null;
  height: number | null;
  has_video: boolean | null;
  has_audio: boolean | null;
  /** Videos get a JPEG frame, served by the thumbnail route. */
  has_thumbnail: boolean;
};

export type Collaborator = {
  user: { id: string; name: string; email: string; avatar_url: string };
  role: BrandRole;
  added_at: string;
};

export type Stats = {
  brands: number;
  resources: number;
  storage_bytes: number;
  collaborators: number;
};

export async function brandsRequest<T>(path: string, options?: RequestOptions): Promise<Result<T>> {
  return serviceRequest<T>(BRANDS_SERVICE_URL, "brands", path, options);
}

/** Fetches a file from the service as is, for a Route Handler to pass on. */
export async function brandsFile(path: string, token: string, headers: Record<string, string> = {}): Promise<Response | null> {
  return serviceFile(BRANDS_SERVICE_URL, path, token, headers);
}

/** What a role may do. The service decides; this only hides controls that would be refused. */
export function can(role: BrandRole, isAdmin: boolean) {
  const owner = isAdmin || role === "owner";
  return { edit: owner || role === "editor", manage: owner };
}

export const roleNames: Record<BrandRole, string> = { owner: "Owner", editor: "Editor", viewer: "Viewer" };

const units = ["B", "KB", "MB", "GB", "TB"];

export function formatBytes(bytes: number) {
  let value = bytes;
  let unit = 0;
  // Never four figures: 1000 KB is written as 1 MB.
  while (value >= 999.5 && unit < units.length - 1) {
    value /= 1024;
    unit++;
  }
  const shown = unit === 0 ? String(value) : value.toFixed(value < 10 ? 1 : 0).replace(/\.0$/, "");
  return `${shown} ${units[unit]}`;
}

const dateFormat = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" });

export const formatDate = (iso: string) => dateFormat.format(new Date(iso));

export const HEX_COLOR = /^#[0-9a-fA-F]{6}$/;
