import type { NextRequest } from "next/server";

import { passThrough } from "@/lib/brands/pass-through";
import { loyaltyFile } from "@/lib/loyalty/api";

/** An image the brand gave its loyalty card, for the editor. */
export async function GET(request: NextRequest, { params }: RouteContext<"/dashboard/loyalty/[brandId]/images/[kind]">) {
  const { brandId, kind } = await params;
  return passThrough(request.cookies, `/brands/${encodeURIComponent(brandId)}/program/images/${encodeURIComponent(kind)}`, undefined, loyaltyFile);
}
