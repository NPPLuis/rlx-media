// Which requests of Apple Wallet pass through the web app to the loyalty
// service. The paths are Apple's:
// https://developer.apple.com/documentation/walletpasses/adding-a-web-service-to-update-passes.
// No Next.js imports, so the tests can run it with node.

const NAME = "[A-Za-z0-9._-]{1,200}";
const routes: { method: string; path: RegExp; /** Whether the card has to prove itself. */ signed: boolean }[] = [
  { method: "POST", path: new RegExp(`^v1/devices/${NAME}/registrations/${NAME}/${NAME}$`), signed: true },
  { method: "DELETE", path: new RegExp(`^v1/devices/${NAME}/registrations/${NAME}/${NAME}$`), signed: true },
  { method: "GET", path: new RegExp(`^v1/devices/${NAME}/registrations/${NAME}$`), signed: false },
  { method: "GET", path: new RegExp(`^v1/passes/${NAME}/${NAME}$`), signed: true },
  { method: "POST", path: /^v1\/log$/, signed: false },
];

/** What Apple Wallet can send with a request. Anything else, such as a session's cookies, stays here. */
const passed = ["content-type", "if-modified-since"];

/** The most a request holds, in bytes: a push token, or what went wrong on a phone. The service takes no more either. */
const MAX_BODY = 64 * 1024;

export type AppleRequest = { path: string; headers: Record<string, string> };

/**
 * The request to make to the service for one that came from Apple Wallet, or
 * the status to answer with when it is none of its requests.
 */
export function appleRequest(method: string, segments: string[], query: URLSearchParams, incoming: Headers): AppleRequest | 401 | 404 {
  const path = segments.join("/");
  const route = routes.find((r) => r.method === method && r.path.test(path));
  if (!route || segments.some((s) => s === "." || s === "..")) return 404;

  const headers: Record<string, string> = {};
  const authorization = incoming.get("authorization");
  if (route.signed) {
    if (!authorization?.startsWith("ApplePass ")) return 401;
    headers.authorization = authorization;
  }
  for (const name of passed) {
    const value = incoming.get(name);
    if (value) headers[name] = value;
  }
  const since = query.get("passesUpdatedSince");
  return { path: `/apple/${path}${since ? `?passesUpdatedSince=${encodeURIComponent(since)}` : ""}`, headers };
}

/**
 * What a request says, or null when it is more than Apple Wallet ever sends.
 * Nothing after that is read: anyone can send something to this address.
 */
export async function appleBody(body: ReadableStream<Uint8Array> | null): Promise<string | null> {
  const chunks: Uint8Array[] = [];
  const reader = body?.getReader();
  let size = 0;
  for (let next = await reader?.read(); next?.value; next = await reader?.read()) {
    size += next.value.byteLength;
    if (size > MAX_BODY) {
      await reader?.cancel();
      return null;
    }
    chunks.push(next.value);
  }
  return Buffer.concat(chunks).toString();
}
