// What the exports page shows about an export and when it saves one to the
// brand. No Next.js imports, so the tests can run it with node.

import type { Export, ExportStatus } from "./api.ts";

/** The brands service takes uploads of up to 100 MiB; kept in step with MAX_RESOURCE_BYTES. */
export const MAX_SAVE_BYTES = 100 * 1024 * 1024;

/** How long the page waits before it asks again about an export that is not finished. */
export const POLL_MS = 1500;

export const EXPORTS_PER_PAGE = 20;

export function isUnfinished(status: ExportStatus) {
  return status === "waiting" || status === "queued" || status === "rendering";
}

/** The export's status in words; progress as whole percent while rendering. */
export function statusText(e: Pick<Export, "status" | "progress">) {
  switch (e.status) {
    case "waiting":
      return "Waiting for the files";
    case "queued":
      return "Waiting to render";
    case "rendering":
      return `Rendering, ${percent(e.progress)} %`;
    case "done":
      return "Done";
    case "failed":
      return "Failed";
  }
}

export function percent(progress: number) {
  return Math.min(100, Math.max(0, Math.floor(progress * 100)));
}

export type SaveOption = "saved" | "save" | "too-large" | "none";

/** What the page offers for keeping the video in the brand's files. */
export function saveOption(e: Pick<Export, "status" | "size_bytes" | "resource_id">, canEdit: boolean): SaveOption {
  if (e.status !== "done") return "none";
  if (e.resource_id) return "saved";
  if (!canEdit) return "none";
  if (e.size_bytes !== null && e.size_bytes > MAX_SAVE_BYTES) return "too-large";
  return "save";
}

/**
 * Whether the page saves the export to the brand on its own: only exports it
 * watched finish, and only once. An export whose saved file was deleted later
 * also has no file, and saving it again then is the member's choice.
 */
export function shouldAutoSave(
  e: Pick<Export, "id" | "status" | "size_bytes" | "resource_id">,
  canEdit: boolean,
  watched: ReadonlySet<string>,
  tried: ReadonlySet<string>,
) {
  return watched.has(e.id) && !tried.has(e.id) && saveOption(e, canEdit) === "save";
}

/** The brand file name for an export: its name with the characters a file name cannot hold replaced, and .mp4. */
export function exportFileName(name: string) {
  const cleaned = name.replace(/[\u0000-\u001f\u007f/\\]/g, "-").trim();
  const base = cleaned === "" || cleaned === "." || cleaned === ".." ? "video" : cleaned;
  return `${base}.mp4`;
}

/** The page of the project's exports. */
export function exportsPath(brandId: string, projectId: string, page = 1) {
  const base = `/video/${brandId}/${projectId}/exports`;
  return page > 1 ? `${base}?page=${page}` : base;
}

/** Where the browser downloads an export's video. */
export function exportFilePath(exportId: string) {
  return `/dashboard/video/exports/${exportId}/file`;
}

const dateTime = new Intl.DateTimeFormat("en-GB", {
  day: "numeric",
  month: "short",
  year: "numeric",
  hour: "2-digit",
  minute: "2-digit",
  timeZone: "UTC",
});

/** A date and time in UTC, the same on the server and in the browser. */
export const formatDateTime = (iso: string) => `${dateTime.format(new Date(iso))} UTC`;
