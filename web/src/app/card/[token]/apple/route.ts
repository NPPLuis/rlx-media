import { NextResponse, type NextRequest } from "next/server";

import { loyaltyApple } from "@/lib/loyalty/api";

/** A customer's card as a file. An iPhone that opens it offers to add it to Apple Wallet. */
export async function GET(_request: NextRequest, { params }: RouteContext<"/card/[token]/apple">) {
  const { token } = await params;
  const pass = await loyaltyApple(`/public/cards/${encodeURIComponent(token)}/apple`);
  if (!pass) return new NextResponse(null, { status: 502 });
  if (!pass.ok) return new NextResponse(null, { status: pass.status === 404 ? 404 : 503 });
  return new NextResponse(pass.body, {
    headers: {
      "content-type": pass.headers.get("content-type") ?? "application/vnd.apple.pkpass",
      "content-disposition": 'attachment; filename="card.pkpass"',
      "cache-control": "no-store",
    },
  });
}
