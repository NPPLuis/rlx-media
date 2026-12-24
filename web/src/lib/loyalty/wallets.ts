// Which wallet buttons a phone gets. No Next.js imports, so the tests can run
// it with node.

import type { Wallets } from "./customer.ts";

/**
 * The wallets worth offering on a device: Google's is not on iPhones and
 * Apple's is on nothing else that fits in a pocket. A computer gets both, as
 * the card then goes to the phone through the account.
 */
export function walletsFor(userAgent: string | null, { google, apple }: Wallets): Wallets {
  const iphone = /iPhone|iPod|iPad/.test(userAgent ?? "");
  const android = /Android/.test(userAgent ?? "");
  return { google: google && !iphone, apple: apple && !android };
}
