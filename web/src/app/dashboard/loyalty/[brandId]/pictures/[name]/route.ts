import type { NextRequest } from "next/server";

import { passThrough } from "@/lib/brands/pass-through";
import { loyaltyFile } from "@/lib/loyalty/api";

/** A picture of the brand's loyalty card as it looks now, also of a draft. */
export async function GET(request: NextRequest, { params }: RouteContext<"/dashboard/loyalty/[brandId]/pictures/[name]">) {
  const { brandId, name } = await params;
  return passThrough(request.cookies, `/brands/${encodeURIComponent(brandId)}/program/pictures/${encodeURIComponent(name)}`, undefined, loyaltyFile);
}
