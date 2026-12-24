// The phones of a brand's team, which scan cards without an rlx media account.
// No React or DOM imports, so `node --test` runs it.

import { formatWhen } from "./cards.ts";

/** A phone, or a link that nobody has opened yet. */
export type TeamDevice = {
  id: string;
  /** Who has it, such as "Ana" or "Counter". */
  name: string;
  created_at: string;
  /** Null until the link is opened, which has to be before `invite_expires_at`. */
  joined_at: string | null;
  invite_expires_at: string | null;
  last_used_at: string | null;
};

/** What a phone knows about itself. */
export type TeamPhone = { name: string; brand_name: string; program_name: string; program_status: "draft" | "active" | "paused" };

/** Holds the phone's token. It is only sent to the pages for scanning. */
export const PHONE_COOKIE = "loyalty_phone";
export const SCAN_PATH = "/scan";
/** As long as browsers keep a cookie at most. A phone that is still used then needs a new link. */
export const PHONE_SECONDS = 400 * 24 * 60 * 60;

export const MAX_PHONE_NAME = 40;

/** What the list says about a phone, with times where the shop is. */
export function phoneState(device: TeamDevice, timeZone: string): string {
  if (device.last_used_at) return `Last used ${formatWhen(device.last_used_at, timeZone)}`;
  return device.invite_expires_at ? `Its link can be opened until ${formatWhen(device.invite_expires_at, timeZone)}` : "Not used yet";
}
