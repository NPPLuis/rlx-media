// How a phone of a brand's team proves itself to the loyalty service. The token
// is in an http-only cookie, so scripts on the page never see it.

import { cookies } from "next/headers";

import { PHONE_COOKIE } from "./team";

/** The header for a request of this phone, empty for a phone that is on no team. */
export async function phoneAuthorization(): Promise<Record<string, string>> {
  const token = (await cookies()).get(PHONE_COOKIE)?.value;
  return token ? { Authorization: `Device ${token}` } : {};
}
