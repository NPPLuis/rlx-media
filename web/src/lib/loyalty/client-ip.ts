// The address of the customer's phone, for the loyalty service's limit on new
// cards. No Next.js imports, so the tests can run it with node.

/**
 * Picks the visitor's address out of an X-Forwarded-For header. Every proxy
 * adds the address it was called from at the end, and a visitor can put
 * anything before that. So with `proxies` of our own in front of the web app,
 * the visitor's is that many from the end.
 */
export function clientIp(forwarded: string | null, proxies = 1): string | undefined {
  const addresses = (forwarded ?? "").split(",").map((address) => address.trim());
  const found = addresses.at(-Math.max(1, proxies));
  // Some proxies add the port.
  return found?.replace(/^\[(.+)\](:\d+)?$/, "$1").replace(/^(\d+\.\d+\.\d+\.\d+):\d+$/, "$1") || undefined;
}
