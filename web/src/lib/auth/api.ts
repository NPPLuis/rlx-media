// Client for the auth service. It has no Next.js imports, so both the proxy
// and the server components can use it.

import { serviceRequest, type RequestOptions, type Result } from "@/lib/http";

export type { ApiError, Page, Result } from "@/lib/http";

export const AUTH_SERVICE_URL = process.env.AUTH_SERVICE_URL ?? "http://localhost:8081";

export const ACCESS_COOKIE = "rlx_access";
export const REFRESH_COOKIE = "rlx_refresh";

export type Role = "member" | "admin";

export type Account = {
  id: string;
  email: string;
  name: string;
  bio: string;
  avatar_url: string;
  is_private: boolean;
  role: Role;
  created_at: string;
  updated_at: string;
};

export type Session = {
  user: Account;
  access_token: string;
  access_expires_at: string;
  refresh_token: string;
  refresh_expires_at: string;
};

export async function authRequest<T>(path: string, options?: RequestOptions): Promise<Result<T>> {
  return serviceRequest<T>(AUTH_SERVICE_URL, "auth", path, options);
}

/** Whether cookies are only sent over https, which a local stack does not have. */
export const cookieIsSecure = () =>
  process.env.SESSION_COOKIE_SECURE ? process.env.SESSION_COOKIE_SECURE === "true" : process.env.NODE_ENV === "production";

/** Cookie settings shared by everything that writes the session. */
export function sessionCookie(expiresAt: string) {
  return {
    httpOnly: true,
    sameSite: "lax" as const,
    secure: cookieIsSecure(),
    path: "/",
    expires: new Date(expiresAt),
  };
}
