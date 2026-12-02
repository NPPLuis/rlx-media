// Client for the designs service. Used only on the web server.

import { serviceRequest, type RequestOptions, type Result } from "@/lib/http";

export const DESIGNS_SERVICE_URL = process.env.DESIGNS_SERVICE_URL ?? "http://localhost:8083";

export const MAX_ARTBOARD = 10000;

export type DesignSummary = {
  id: string;
  brand_id: string;
  name: string;
  width: number;
  height: number;
  version: number;
  created_by: string;
  updated_by: string;
  created_at: string;
  updated_at: string;
};

export type Design = DesignSummary & { document: Record<string, unknown> };

export async function designsRequest<T>(path: string, options?: RequestOptions): Promise<Result<T>> {
  return serviceRequest<T>(DESIGNS_SERVICE_URL, "designs", path, options);
}
