// The rules of the Generate page: what each form sends, how a job is shown and
// when its result is saved to the brand. No Next.js imports, so the tests can
// run it with node.

import type { Job, JobKind, JobStatus } from "./api.ts";

export const kinds: JobKind[] = ["image", "video", "voice", "subtitles", "cutout"];

export const kindNames: Record<JobKind, string> = {
  image: "Image",
  video: "Video",
  voice: "Voice",
  subtitles: "Subtitles",
  cutout: "Cutout",
};

/** What a kind makes, for the "not configured" notes and the list filter. */
export const kindPlurals: Record<JobKind, string> = {
  image: "Images",
  video: "Videos",
  voice: "Voice",
  subtitles: "Subtitles",
  cutout: "Cutouts",
};

/** The longest prompt per kind, in characters, as the AI service counts them. A cutout takes none. */
export const promptLimits: Record<JobKind, number> = { image: 2000, video: 2000, voice: 4096, subtitles: 500, cutout: 0 };

/** The image types a cutout can be made from. */
export const CUTOUT_TYPES = ["image/png", "image/jpeg", "image/webp"];

/** The largest image a cutout can be made from, as the AI service allows (20 MiB). */
export const MAX_CUTOUT_BYTES = 20 * 1024 * 1024;

export const imageSizes = [
  { value: "square", label: "Square, 1024 × 1024" },
  { value: "portrait", label: "Portrait, 1024 × 1536" },
  { value: "landscape", label: "Landscape, 1536 × 1024" },
] as const;

export const videoOrientations = [
  { value: "landscape", label: "Landscape, 1280 × 720" },
  { value: "portrait", label: "Portrait, 720 × 1280" },
] as const;

export const videoSeconds = ["4", "8", "12"] as const;

export const subtitleFormats = [
  { value: "srt", label: "SubRip (.srt)" },
  { value: "vtt", label: "WebVTT (.vtt)" },
] as const;

/** The brands service takes uploads of up to 100 MiB; kept in step with MAX_RESOURCE_BYTES. */
export const MAX_SAVE_BYTES = 100 * 1024 * 1024;

/** How long the page waits before it asks again about a job that is not finished. */
export const POLL_MS = 2000;

export const JOBS_PER_PAGE = 20;

/** Characters as the AI service counts them (code points, not UTF-16 units). */
export const length = (s: string) => [...s].length;

export type JobRequest = {
  /** The JSON body for POST /brands/:id/jobs, without the subtitle source. */
  body: Record<string, string | number>;
  /** The brand file a subtitle job transcribes or a cutout job cuts out. */
  sourceId?: string;
};

export type Checked = { ok: true; request: JobRequest } | { ok: false; fields: Record<string, string> };

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

const oneOf = (value: string, allowed: readonly string[]) => allowed.includes(value);

/**
 * Checks a generation form before it goes to the AI service, with the same
 * rules the service applies. `voices` are the provider's voices from the
 * capabilities; values come straight from the form.
 */
export function checkJob(kind: JobKind, values: Record<string, string>, voices: readonly string[] = []): Checked {
  const fields: Record<string, string> = {};
  const prompt = (values.prompt ?? "").trim();
  const body: Record<string, string | number> = { kind };

  if (kind === "cutout") {
    // The form has no prompt; nothing is sent.
  } else if (kind === "subtitles") {
    if (prompt !== "") body.prompt = prompt;
    if (length(prompt) > promptLimits.subtitles) fields.prompt = `Words to spell can be at most ${promptLimits.subtitles} characters`;
  } else {
    body.prompt = prompt;
    const what = kind === "voice" ? "the text to read" : "what to make";
    if (prompt === "") fields.prompt = `Describe ${what}`;
    else if (length(prompt) > promptLimits[kind]) fields.prompt = `The prompt can be at most ${promptLimits[kind]} characters`;
  }

  let sourceId: string | undefined;
  switch (kind) {
    case "image": {
      const size = values.size || "square";
      if (oneOf(size, imageSizes.map((s) => s.value))) body.size = size;
      else fields.size = "Pick one of the sizes";
      break;
    }
    case "video": {
      const orientation = values.orientation || "landscape";
      if (oneOf(orientation, videoOrientations.map((o) => o.value))) body.orientation = orientation;
      else fields.orientation = "Pick one of the orientations";
      const seconds = values.seconds || "4";
      if (oneOf(seconds, videoSeconds)) body.seconds = Number(seconds);
      else fields.seconds = "Pick 4, 8 or 12 seconds";
      break;
    }
    case "voice": {
      const voice = values.voice || voices[0] || "";
      if (voice !== "" && oneOf(voice, voices)) body.voice = voice;
      else fields.voice = "Pick one of the voices";
      break;
    }
    case "subtitles": {
      sourceId = (values.source ?? "").trim();
      if (!UUID.test(sourceId)) {
        fields.source = "Pick the video or sound file to transcribe";
      }
      const format = values.format || "srt";
      if (oneOf(format, subtitleFormats.map((f) => f.value))) body.format = format;
      else fields.format = "Pick SubRip or WebVTT";
      const language = (values.language ?? "").trim().toLowerCase();
      if (language !== "") {
        if (/^[a-z]{2}$/.test(language)) body.language = language;
        else fields.language = "Use a two-letter language code, such as en, or leave it empty";
      }
      break;
    }
    case "cutout": {
      sourceId = (values.source ?? "").trim();
      if (!UUID.test(sourceId)) fields.source = "Pick the image to cut out";
      break;
    }
  }

  if (Object.keys(fields).length > 0) return { ok: false, fields };
  return { ok: true, request: { body, sourceId } };
}

/** Whether a brand file is an image a cutout can be made from: PNG, JPEG or WebP, at most 20 MiB. */
export function canCutOut(file: { content_type: string; size_bytes: number }) {
  const type = file.content_type.split(";")[0].trim().toLowerCase();
  return CUTOUT_TYPES.includes(type) && file.size_bytes > 0 && file.size_bytes <= MAX_CUTOUT_BYTES;
}

export function isUnfinished(status: JobStatus) {
  return status === "waiting" || status === "queued" || status === "running";
}

export function percent(progress: number) {
  return Math.min(100, Math.max(0, Math.floor(progress * 100)));
}

/** The job's status in words. Progress is shown only when the provider reports some. */
export function statusText(job: Pick<Job, "kind" | "status" | "progress">) {
  switch (job.status) {
    case "waiting":
      return "Waiting for the file";
    case "queued":
      return "Waiting to start";
    case "running":
      if (job.kind === "subtitles") return "Transcribing";
      if (job.kind === "cutout") return "Removing the background";
      return job.progress > 0 ? `Generating, ${percent(job.progress)} %` : "Generating";
    case "done":
      return "Done";
    case "failed":
      return "Failed";
  }
}

/** The settings a job was made with, in words. */
export function optionsText(job: Pick<Job, "kind" | "options">) {
  const o = job.options;
  switch (job.kind) {
    case "image":
      return imageSizes.find((s) => s.value === o.size)?.label ?? "";
    case "video": {
      const orientation = videoOrientations.find((v) => v.value === o.orientation)?.label;
      return [orientation, o.seconds ? `${o.seconds} seconds` : undefined].filter(Boolean).join(", ");
    }
    case "voice":
      return o.voice ? `Voice ${o.voice}` : "";
    case "subtitles": {
      const format = subtitleFormats.find((f) => f.value === o.format)?.label;
      return [format, o.language ? `language ${o.language}` : undefined].filter(Boolean).join(", ");
    }
    case "cutout":
      return "Transparent background";
  }
}

export type SaveOption = "saved" | "save" | "too-large" | "none";

/** What the page offers for keeping the result in the brand's files. */
export function saveOption(job: Pick<Job, "status" | "size_bytes" | "resource_id">, canEdit: boolean): SaveOption {
  if (job.status !== "done") return "none";
  if (job.resource_id) return "saved";
  if (!canEdit) return "none";
  if (job.size_bytes !== null && job.size_bytes > MAX_SAVE_BYTES) return "too-large";
  return "save";
}

/**
 * Whether the page saves the result to the brand on its own: only jobs it
 * watched finish, and only once. A result whose saved file was deleted later
 * has no file either, and saving it again then is the member's choice.
 */
export function shouldAutoSave(
  job: Pick<Job, "id" | "status" | "size_bytes" | "resource_id">,
  canEdit: boolean,
  watched: ReadonlySet<string>,
  tried: ReadonlySet<string>,
) {
  return watched.has(job.id) && !tried.has(job.id) && saveOption(job, canEdit) === "save";
}

/** Leeway for the clocks of the browser and the AI service when telling whether a job is new. */
export const CLOCK_SLACK_MS = 60_000;

/**
 * Whether a job the page sees for the first time was started while the page
 * was open. Images and voice often finish before the page first shows them,
 * so they count as watched too; older jobs on another page of the list do not.
 */
export function startedWhileOpen(job: Pick<Job, "created_at">, openedAt: number) {
  const created = Date.parse(job.created_at);
  return Number.isFinite(created) && created >= openedAt - CLOCK_SLACK_MS;
}

/** How the page shows a finished result: drawn, played, or only downloaded. */
export function previewKind(job: Pick<Job, "kind" | "status">): "image" | "video" | "audio" | null {
  if (job.status !== "done") return null;
  if (job.kind === "image" || job.kind === "cutout") return "image";
  if (job.kind === "video") return "video";
  if (job.kind === "voice") return "audio";
  return null;
}

const extensions: Record<JobKind, string> = { image: ".png", video: ".mp4", voice: ".mp3", subtitles: ".srt", cutout: ".png" };

/** The brand file name for a result: the service's name with the characters a file name cannot hold replaced. */
export function resultFileName(job: Pick<Job, "kind" | "file_name" | "options">) {
  const fallback = `${job.kind}${job.kind === "subtitles" && job.options.format === "vtt" ? ".vtt" : extensions[job.kind]}`;
  const cleaned = (job.file_name ?? "").replace(/[\u0000-\u001f\u007f/\\]/g, "-").trim();
  if (cleaned === "" || /^\.+$/.test(cleaned)) return fallback;
  return cleaned;
}

/** Reads the list filters from the page's query: a known kind and a page number. */
export function readJobQuery(query: Record<string, string | string[] | undefined>) {
  const first = (v: string | string[] | undefined) => (Array.isArray(v) ? v[0] : v);
  const rawKind = first(query.kind);
  const kind = rawKind && (kinds as string[]).includes(rawKind) ? (rawKind as JobKind) : undefined;
  const page = Math.max(1, Math.min(10_000, Number.parseInt(first(query.page) ?? "1", 10) || 1));
  return { kind, page };
}

/** The Generate page with its list filters. */
export function generatePath(brandId: string, { kind, page = 1 }: { kind?: JobKind; page?: number } = {}) {
  const params = new URLSearchParams();
  if (kind) params.set("kind", kind);
  if (page > 1) params.set("page", String(page));
  const query = params.toString();
  return `/ai/${brandId}${query ? `?${query}` : ""}`;
}

/** Where the browser loads a job's result. */
export function jobFilePath(jobId: string) {
  return `/dashboard/ai/jobs/${jobId}/file`;
}
