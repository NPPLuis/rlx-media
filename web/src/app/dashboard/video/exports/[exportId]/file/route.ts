import type { NextRequest } from "next/server";

import { passThrough } from "@/lib/brands/pass-through";
import { videoFile } from "@/lib/video/api";

export async function GET(request: NextRequest, { params }: RouteContext<"/dashboard/video/exports/[exportId]/file">) {
  const { exportId } = await params;
  return passThrough(request.cookies, `/exports/${encodeURIComponent(exportId)}/file`, request.headers, videoFile);
}
