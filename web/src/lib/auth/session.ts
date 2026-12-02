// Reads and writes the session on the web server. The tokens live in
// http-only cookies, so browser JavaScript never sees them.

import { cache } from "react";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import { ACCESS_COOKIE, REFRESH_COOKIE, authRequest, sessionCookie, type Account, type Session } from "./api";

/** Where a request goes when its session is no longer valid. It clears the cookies. */
export const SESSION_EXPIRED_PATH = "/session/expired";

/** Stores a new session. Only callable from a Server Action or a Route Handler. */
export async function setSession(session: Session) {
  const store = await cookies();
  store.set(ACCESS_COOKIE, session.access_token, sessionCookie(session.access_expires_at));
  store.set(REFRESH_COOKIE, session.refresh_token, sessionCookie(session.refresh_expires_at));
}

/** Only callable from a Server Action or a Route Handler. */
export async function clearSession() {
  const store = await cookies();
  store.delete(ACCESS_COOKIE);
  store.delete(REFRESH_COOKIE);
}

export async function getAccessToken() {
  return (await cookies()).get(ACCESS_COOKIE)?.value;
}

export async function getRefreshToken() {
  return (await cookies()).get(REFRESH_COOKIE)?.value;
}

/**
 * The signed-in account, checked against the auth service. Sends the request
 * to the sign-in page when there is no valid session. Deduplicated within one
 * render, so several components can call it.
 */
export const requireAccount = cache(async (): Promise<{ account: Account; token: string }> => {
  const token = await getAccessToken();
  if (!token) {
    redirect("/login");
  }
  const result = await authRequest<Account>("/users/me", { token });
  if (result.ok) {
    return { account: result.data, token };
  }
  if (result.status === 401) {
    redirect(SESSION_EXPIRED_PATH);
  }
  throw new Error(result.error.message);
});

/**
 * The signed-in account, or null for a visitor, on pages that both can see.
 * A token the auth service no longer accepts counts as a visitor; the proxy
 * renews or clears it on the next request.
 */
export const optionalAccount = cache(async (): Promise<{ account: Account; token: string } | null> => {
  const token = await getAccessToken();
  if (!token) return null;
  const result = await authRequest<Account>("/users/me", { token });
  if (result.ok) return { account: result.data, token };
  if (result.status === 401) return null;
  throw new Error(result.error.message);
});
