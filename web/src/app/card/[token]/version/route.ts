import { NextResponse, type NextRequest } from "next/server";

import { cardVersion } from "@/lib/loyalty/customer";
import { findCustomerCard } from "@/lib/loyalty/customer-data";

/** Tells an open card whether there is something new to show. */
export async function GET(_request: NextRequest, { params }: RouteContext<"/card/[token]/version">) {
  const { token } = await params;
  const card = await findCustomerCard(token).catch(() => undefined);
  if (card === undefined) return new NextResponse(null, { status: 502 });
  return NextResponse.json({ version: card && cardVersion(card) }, { headers: { "cache-control": "no-store" } });
}
