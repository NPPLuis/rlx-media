// Apple's "Add to Apple Wallet" badge. Apple only gives it out to those who
// accept its terms, so it is not in the repository. Without it there is no
// button: Apple allows no other.

import { existsSync } from "node:fs";
import { join } from "node:path";

import type { Locale } from "./card";

/** The address of the badge in a language, or null when its file is not there. */
export function appleBadge(locale: Locale): string | null {
  const file = `apple-${locale}.svg`;
  return existsSync(join(process.cwd(), "public", "wallet", file)) ? `/wallet/${file}` : null;
}
