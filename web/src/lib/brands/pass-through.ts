// Hands a file from the brands service to the browser. The browser never
// talks to the service, so logos and downloads come through the web server
// with the member's token attached here.

import { NextResponse } from "next/server";

import { ACCESS_COOKIE } from "@/lib/auth/api";
import { brandsFile } from "@/lib/brands/api";

// Headers the service sets for safety (no sniffing, a sandbox for SVG), for
// the download name, and for range requests, which let the video editor seek
// in a clip. Everything else is dropped.
const forwarded = [
  "content-type",
  "content-length",
  "content-disposition",
  "content-security-policy",
  "x-content-type-options",
  "cache-control",
  "accept-ranges",
  "content-range",
  "last-modified",
];

// Request headers passed on so the browser's range and revalidation requests work.
const requestHeaders = ["range", "if-range", "if-modified-since"];

// Statuses passed on as they are; any other failure becomes a 404.
const passed = new Set([200, 206, 304, 416]);

export async function passThrough(
  cookies: { get(name: string): { value: string } | undefined },
  path: string,
  incoming?: Headers,
) {
  const token = cookies.get(ACCESS_COOKIE)?.value;
  if (!token) return new NextResponse(null, { status: 401 });

  const headers: Record<string, string> = {};
  for (const name of requestHeaders) {
    const value = incoming?.get(name);
    if (value) headers[name] = value;
  }
  const upstream = await brandsFile(path, token, headers);
  if (!upstream) return new NextResponse(null, { status: 502 });
  if (!passed.has(upstream.status)) return new NextResponse(null, { status: upstream.status === 401 ? 401 : 404 });

  const out = new Headers();
  for (const name of forwarded) {
    const value = upstream.headers.get(name);
    if (value) out.set(name, value);
  }
  out.set("x-content-type-options", "nosniff");
  const empty = upstream.status === 304 || upstream.status === 416;
  return new NextResponse(empty ? null : upstream.body, { status: upstream.status, headers: out });
}
