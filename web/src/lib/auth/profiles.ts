// Profiles and follows as the auth service returns them, and the rules the
// profile pages use to decide what to show. No Next.js imports, so the tests
// can run it with node.

export type FollowStatus = "none" | "pending" | "accepted";

/**
 * A profile as `GET /users/:id` returns it. `bio` and `created_at` are present
 * only when the viewer may see the profile's details; `follow_status` only for
 * a signed-in viewer who is not the owner.
 */
export type Profile = {
  id: string;
  name: string;
  avatar_url: string;
  is_private: boolean;
  bio?: string;
  created_at?: string;
  followers_count: number;
  following_count: number;
  follow_status?: FollowStatus;
};

/** One entry of a followers, following or requests list. */
export type Person = {
  id: string;
  name: string;
  avatar_url: string;
  is_private: boolean;
  since: string;
};

export type PeopleList = "followers" | "following" | "requests";

export const PEOPLE_PER_PAGE = 20;

const USER_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** Whether the value looks like a user ID, so a typo never reaches the service. */
export function isUserId(value: string) {
  return USER_ID.test(value);
}

export const profilePath = (id: string) => `/u/${encodeURIComponent(id)}`;

/**
 * What the viewer can do about following this profile:
 * - `visitor`: not signed in;
 * - `owner`: their own profile;
 * - `follow` or `request`: not following yet, on a public or private profile;
 * - `requested`: a request is waiting on the owner;
 * - `following`: an accepted follow.
 */
export type Relation = "visitor" | "owner" | "follow" | "request" | "requested" | "following";

export function relation(profile: Profile, viewerId: string | null): Relation {
  if (viewerId === null) return "visitor";
  if (viewerId === profile.id) return "owner";
  switch (profile.follow_status) {
    case "accepted":
      return "following";
    case "pending":
      return "requested";
    default:
      return profile.is_private ? "request" : "follow";
  }
}

/** Whether the viewer may see the bio, the join date and the lists. */
export function showsDetails(profile: Profile) {
  return profile.created_at !== undefined;
}

/** The lists a viewer may open: the owner of a private profile also gets the requests. */
export function availableLists(profile: Profile, rel: Relation): PeopleList[] {
  if (!showsDetails(profile)) return [];
  return rel === "owner" && profile.is_private ? ["followers", "following", "requests"] : ["followers", "following"];
}

/** Reads the `list` query value, falling back to the first list the viewer may open. */
export function pickList(value: string | undefined, allowed: PeopleList[]): PeopleList | null {
  if (allowed.length === 0) return null;
  return allowed.find((list) => list === value) ?? allowed[0];
}

/** Reads a 1-based `page` query value. */
export function pickPage(value: string | undefined) {
  const page = Number.parseInt(value ?? "", 10);
  return Number.isFinite(page) && page >= 1 && page <= 10_000 ? page : 1;
}

/** The service path that pages a list. */
export function listPath(profileId: string, list: PeopleList, page: number) {
  const query = `?sort=-date&page=${page}&per_page=${PEOPLE_PER_PAGE}`;
  if (list === "requests") return `/users/me/follow-requests${query}`;
  return `/users/${encodeURIComponent(profileId)}/${list}${query}`;
}

/** The profile page showing a list at a page. The first page of the default list has no query. */
export function listHref(profileId: string, list: PeopleList, page = 1) {
  const params = new URLSearchParams();
  if (list !== "followers") params.set("list", list);
  if (page > 1) params.set("page", String(page));
  const query = params.toString();
  return query ? `${profilePath(profileId)}?${query}` : profilePath(profileId);
}

/** "1 follower", "12 followers". */
export function count(n: number, one: string, many: string) {
  return `${n.toLocaleString("en-GB")} ${n === 1 ? one : many}`;
}
