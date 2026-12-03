// Client for the AI service. Used only on the web server.

import { serviceFile, serviceRequest, type RequestOptions, type Result } from "@/lib/http";

export const AI_SERVICE_URL = process.env.AI_SERVICE_URL ?? "http://localhost:8087";

export type JobKind = "image" | "video" | "voice" | "subtitles" | "cutout";

export type JobStatus = "waiting" | "queued" | "running" | "done" | "failed";

/** A generation job, as the AI service shows it. */
export type Job = {
  id: string;
  brand_id: string;
  kind: JobKind;
  prompt: string;
  /** The prompt with the brand added, as sent to the provider. */
  full_prompt: string;
  options: {
    size?: string;
    orientation?: string;
    seconds?: number;
    voice?: string;
    format?: string;
    language?: string;
  };
  provider: string;
  status: JobStatus;
  /** 0 to 1. */
  progress: number;
  /** Why it failed, in words for the person who asked. */
  error: string | null;
  content_type: string | null;
  size_bytes: number | null;
  /** Set once the job is done. */
  file_name: string | null;
  /** The brand file the result was saved as. */
  resource_id: string | null;
  /** The brand file a subtitle job transcribes or a cutout job removes the background of. */
  source: { resource_id: string; name: string; size_bytes: number } | null;
  created_by: string;
  created_at: string;
  started_at: string | null;
  finished_at: string | null;
};

export type KindCapability = {
  kind: JobKind;
  configured: boolean;
  provider: string | null;
  voices?: string[];
  formats?: string[];
};

export type Capabilities = {
  assistant: { configured: boolean; model: string };
  kinds: KindCapability[];
};

export async function aiRequest<T>(path: string, options?: RequestOptions): Promise<Result<T>> {
  return serviceRequest<T>(AI_SERVICE_URL, "AI", path, options);
}

/** Fetches a job's result from the service as is. */
export async function aiFile(path: string, token: string, headers: Record<string, string> = {}): Promise<Response | null> {
  return serviceFile(AI_SERVICE_URL, path, token, headers);
}
