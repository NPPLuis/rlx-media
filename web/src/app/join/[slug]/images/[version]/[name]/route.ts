import { NextResponse, type NextRequest } from "next/server";

import { loyaltyPicture } from "@/lib/loyalty/api";

/** A picture of a loyalty card, for customers' phones and for the wallets that show the card. */
export async function GET(_request: NextRequest, { params }: RouteContext<"/join/[slug]/images/[version]/[name]">) {
  const { slug, version, name } = await params;
  const picture = await loyaltyPicture(slug, version, name);
  if (!picture) return new NextResponse(null, { status: 502 });
  if (!picture.ok) return new NextResponse(null, { status: picture.status === 404 ? 404 : 502 });
  return new NextResponse(picture.body, {
    headers: {
      "content-type": "image/png",
      // The service knows whether this address will always show this picture.
      "cache-control": picture.headers.get("cache-control") ?? "no-cache",
      "x-content-type-options": "nosniff",
    },
  });
}
