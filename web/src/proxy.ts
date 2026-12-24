import { NextResponse, type NextRequest } from "next/server";

import { ACCESS_COOKIE, REFRESH_COOKIE, authRequest, sessionCookie, type Session } from "@/lib/auth/api";
import { galleryRequest } from "@/lib/gallery/api";
import { hasMalformedId, publicLookup } from "@/lib/not-found";

// An optimistic check in front of the signed-in area, the landing page and the
// sign-in pages. It keeps signed-out visitors away from the dashboard and the
// apps, sends signed-in members past the landing page and the sign-in pages to
// their brands, and renews an expired access token, also on
// the public profile and gallery pages so a signed-in member is not shown them
// as a visitor. The real check is the auth service, on every data request.
// It is also the only place that can still answer 404: pages stream, so their
// status is sent before they know the thing is missing.

export const config = {
  matcher: ["/", "/dashboard/:path*", "/design/:path*", "/video/:path*", "/ai/:path*", "/loyalty/:path*", "/u/:path*", "/gallery", "/gallery/:path*", "/login", "/register"],
};

export async function proxy(request: NextRequest) {
  const access = request.cookies.get(ACCESS_COOKIE)?.value;
  const refresh = request.cookies.get(REFRESH_COOKIE)?.value;

  let signedIn = isFresh(access);
  let renewed: Session | null = null;
  let stale = false;

  if (!signedIn && refresh) {
    renewed = await renew(refresh);
    signedIn = renewed !== null;
    stale = renewed === null;
  } else if (!signedIn && access) {
    stale = true;
  }

  // Everything the matcher covers is signed-in only, except the pages for
  // visitors, and the profiles and the gallery, which both see.
  const path = request.nextUrl.pathname;
  const visitorPage = ["/", "/login", "/register"].includes(path);
  const publicPage = path.startsWith("/u/") || path === "/gallery" || path.startsWith("/gallery/");
  const signedInArea = !visitorPage && !publicPage;
  let response: NextResponse;
  if (signedInArea && !signedIn) {
    response = NextResponse.redirect(new URL("/login", request.url));
  } else if (visitorPage && signedIn) {
    response = NextResponse.redirect(new URL("/dashboard", request.url));
  } else if (hasMalformedId(path) || (await missingPublicPage(path))) {
    response = notFound(request);
  } else {
    if (renewed) {
      // Let this same request render with the new token.
      request.cookies.set(ACCESS_COOKIE, renewed.access_token);
      request.cookies.set(REFRESH_COOKIE, renewed.refresh_token);
    }
    response = NextResponse.next({ request: { headers: request.headers } });
  }

  if (renewed) {
    response.cookies.set(ACCESS_COOKIE, renewed.access_token, sessionCookie(renewed.access_expires_at));
    response.cookies.set(REFRESH_COOKIE, renewed.refresh_token, sessionCookie(renewed.refresh_expires_at));
  } else if (stale) {
    response.cookies.delete(ACCESS_COOKIE);
    response.cookies.delete(REFRESH_COOKIE);
  }
  return response;
}

/** Renders the site's not-found page with a 404 status. */
function notFound(request: NextRequest) {
  return NextResponse.rewrite(new URL("/_not-found", request.url), { status: 404 });
}

/**
 * Whether a template or profile page would only show its not-found page. Both
 * are open to visitors, so no token is needed. Unsure counts as no; the page
 * decides then.
 */
async function missingPublicPage(path: string) {
  const lookup = publicLookup(path);
  if (!lookup) return false;
  const result = lookup.service === "gallery" ? await galleryRequest(lookup.path) : await authRequest(lookup.path);
  return !result.ok && result.status === 404;
}

/** Reads the expiry out of the token without verifying it. */
function isFresh(token: string | undefined) {
  if (!token) return false;
  try {
    const payload = token.split(".")[1].replace(/-/g, "+").replace(/_/g, "/");
    const { exp } = JSON.parse(atob(payload)) as { exp?: number };
    return typeof exp === "number" && exp * 1000 > Date.now() + 10_000;
  } catch {
    return false;
  }
}

// A refresh token works once, and using it twice signs the member out
// everywhere. Requests that arrive together with the same token therefore
// share one renewal.
const renewals = new Map<string, Promise<Session | null>>();

function renew(refreshToken: string) {
  let pending = renewals.get(refreshToken);
  if (!pending) {
    pending = authRequest<Session>("/auth/refresh", { method: "POST", body: { refresh_token: refreshToken } }).then(
      (result) => (result.ok ? result.data : null),
    );
    renewals.set(refreshToken, pending);
    setTimeout(() => renewals.delete(refreshToken), 15_000);
  }
  return pending;
}
