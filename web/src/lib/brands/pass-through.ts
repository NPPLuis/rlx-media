// Hands a file from the brands service to the browser. The browser never
// talks to the service, so logos and downloads come through the web server
// with the member's token attached here.

import { NextResponse } from "next/server";

import { ACCESS_COOKIE } from "@/lib/auth/api";
import { brandsFile } from "@/lib/brands/api";

// Headers the service sets for safety (no sniffing, a sandbox for SVG) and
// for the download name. Everything else is dropped.
const forwarded = [
  "content-type",
  "content-length",
  "content-disposition",
  "content-security-policy",
  "x-content-type-options",
  "cache-control",
];

export async function passThrough(cookies: { get(name: string): { value: string } | undefined }, path: string) {
  const token = cookies.get(ACCESS_COOKIE)?.value;
  if (!token) return new NextResponse(null, { status: 401 });

  const upstream = await brandsFile(path, token);
  if (!upstream) return new NextResponse(null, { status: 502 });
  if (!upstream.ok) return new NextResponse(null, { status: upstream.status === 401 ? 401 : 404 });

  const headers = new Headers();
  for (const name of forwarded) {
    const value = upstream.headers.get(name);
    if (value) headers.set(name, value);
  }
  headers.set("x-content-type-options", "nosniff");
  return new NextResponse(upstream.body, { status: 200, headers });
}
