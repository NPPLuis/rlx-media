import { NextResponse, type NextRequest } from "next/server";

import { loyaltyApple } from "@/lib/loyalty/api";
import { appleRequest } from "@/lib/loyalty/apple-service";

/** What a phone looks at in the answer. */
const answered = ["content-type", "last-modified"];

/**
 * Where devices with a card in Apple Wallet register and fetch its changes. The
 * address is written into every card there, so it must not change.
 */
async function handle(request: NextRequest, { params }: RouteContext<"/wallet/apple/[...path]">) {
  const { path } = await params;
  const asked = appleRequest(request.method, path, request.nextUrl.searchParams, request.headers);
  if (typeof asked === "number") return new NextResponse(null, { status: asked });

  const body = request.method === "POST" ? await request.text() : undefined;
  const response = await loyaltyApple(asked.path, { method: request.method, headers: asked.headers, body });
  if (!response) return new NextResponse(null, { status: 502 });
  const headers = new Headers({ "cache-control": "no-store" });
  for (const name of answered) {
    const value = response.headers.get(name);
    if (value) headers.set(name, value);
  }
  const empty = response.status === 204 || response.status === 304;
  return new NextResponse(empty ? null : response.body, { status: response.status, headers });
}

export { handle as DELETE, handle as GET, handle as POST };
