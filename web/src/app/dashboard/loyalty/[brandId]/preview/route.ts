import { NextResponse, type NextRequest } from "next/server";

import { ACCESS_COOKIE } from "@/lib/auth/api";
import { drawPreview } from "@/lib/loyalty/api";

/** Draws the stamps of a card that is being edited. The form goes to the loyalty service as it is. */
export async function POST(request: NextRequest, { params }: RouteContext<"/dashboard/loyalty/[brandId]/preview">) {
  const token = request.cookies.get(ACCESS_COOKIE)?.value;
  if (!token) return new NextResponse(null, { status: 401 });
  const { brandId } = await params;
  const drawn = await drawPreview(brandId, await request.arrayBuffer(), request.headers.get("content-type") ?? "", token);
  if (!drawn) return new NextResponse(null, { status: 502 });
  if (!drawn.ok) return new NextResponse(null, { status: drawn.status });
  return new NextResponse(drawn.body, { headers: { "content-type": "image/png", "cache-control": "no-store", "x-content-type-options": "nosniff" } });
}
