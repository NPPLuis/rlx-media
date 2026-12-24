// Which addresses the proxy answers with a real 404. Pages stream with Cache
// Components, so a notFound() inside a page comes after the 200 status was
// sent; only the proxy, which runs before rendering, can still set the status.
// No Next.js imports, so the tests can run it with node.

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** For each section, how many path segments after its prefix are IDs. */
const idSegments: { prefix: string[]; ids: number }[] = [
  { prefix: ["gallery"], ids: 1 },
  { prefix: ["u"], ids: 1 },
  { prefix: ["ai"], ids: 1 },
  { prefix: ["design"], ids: 2 },
  { prefix: ["video"], ids: 2 },
  { prefix: ["loyalty"], ids: 1 },
  { prefix: ["dashboard", "brands"], ids: 1 },
  { prefix: ["dashboard", "ai", "jobs"], ids: 1 },
  { prefix: ["dashboard", "video", "exports"], ids: 1 },
  { prefix: ["dashboard", "loyalty"], ids: 1 },
];

function segments(pathname: string) {
  return pathname.split("/").filter(Boolean);
}

/** True when a path segment that holds an ID is not one, so no service could find it. */
export function hasMalformedId(pathname: string) {
  const parts = segments(pathname);
  for (const { prefix, ids } of idSegments) {
    if (!prefix.every((part, i) => parts[i] === part)) continue;
    const values = parts.slice(prefix.length, prefix.length + ids);
    return values.some((value) => !UUID.test(safeDecode(value)));
  }
  return false;
}

export type PublicLookup = { service: "gallery" | "auth"; path: string };

/**
 * The service request that tells whether a public page exists: a template or a
 * profile. Null for every other address. The signed-in pages are left to their
 * own not-found page, since the proxy would have to repeat their access rules.
 */
export function publicLookup(pathname: string): PublicLookup | null {
  const parts = segments(pathname);
  if (parts.length !== 2 || !UUID.test(parts[1])) return null;
  if (parts[0] === "gallery") return { service: "gallery", path: `/templates/${parts[1].toLowerCase()}` };
  if (parts[0] === "u") return { service: "auth", path: `/users/${parts[1].toLowerCase()}` };
  return null;
}

function safeDecode(value: string) {
  try {
    return decodeURIComponent(value);
  } catch {
    return value;
  }
}
