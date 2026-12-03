import type { NextRequest } from "next/server";

import { aiFile } from "@/lib/ai/api";
import { passThrough } from "@/lib/brands/pass-through";

export async function GET(request: NextRequest, { params }: RouteContext<"/dashboard/ai/jobs/[jobId]/file">) {
  const { jobId } = await params;
  return passThrough(request.cookies, `/jobs/${encodeURIComponent(jobId)}/file`, request.headers, aiFile);
}
