import type { NextRequest } from "next/server";

import { passThrough } from "@/lib/brands/pass-through";

export async function GET(request: NextRequest, { params }: RouteContext<"/dashboard/brands/[id]/files/[resourceId]/thumbnail">) {
  const { id, resourceId } = await params;
  return passThrough(request.cookies, `/brands/${encodeURIComponent(id)}/resources/${encodeURIComponent(resourceId)}/thumbnail`);
}
