// The rules of the admin area: which query values the users list accepts and
// how they map to the auth service's `GET /admin/users`. No Next.js imports, so
// the tests can run it with node.

import type { Role } from "./api";

export const ADMIN_PATH = "/dashboard/admin";

export const USERS_PER_PAGE = 25;

/** The longest search the page passes on; anything longer is cut. */
export const MAX_QUERY_LENGTH = 100;

/** The sorts the auth service accepts, in the order the page offers them. */
export const userSorts = [
  { value: "-created_at", label: "Newest first" },
  { value: "created_at", label: "Oldest first" },
  { value: "name", label: "Name, A to Z" },
  { value: "-name", label: "Name, Z to A" },
  { value: "email", label: "Email, A to Z" },
  { value: "-email", label: "Email, Z to A" },
] as const;

export type UserSort = (typeof userSorts)[number]["value"];

export const DEFAULT_SORT: UserSort = "-created_at";

export const roles: { value: Role; label: string }[] = [
  { value: "member", label: "Member" },
  { value: "admin", label: "Administrator" },
];

export type UserQuery = {
  q: string;
  role: Role | "";
  sort: UserSort;
  page: number;
};

export function isRole(value: unknown): value is Role {
  return value === "member" || value === "admin";
}

export function isUserSort(value: unknown): value is UserSort {
  return userSorts.some((s) => s.value === value);
}

/** Reads the page's query, dropping anything the service would refuse. */
export function parseUserQuery(params: {
  q?: string;
  role?: string;
  sort?: string;
  page?: string;
}): UserQuery {
  const page = Number.parseInt(params.page ?? "", 10);
  return {
    q: (params.q ?? "").trim().slice(0, MAX_QUERY_LENGTH),
    role: isRole(params.role) ? params.role : "",
    sort: isUserSort(params.sort) ? params.sort : DEFAULT_SORT,
    page: Number.isFinite(page) && page >= 1 && page <= 10_000 ? page : 1,
  };
}

/** The auth service path for one page of the list. */
export function usersPath(query: UserQuery) {
  const params = new URLSearchParams();
  if (query.q) params.set("q", query.q);
  if (query.role) params.set("role", query.role);
  params.set("sort", query.sort);
  params.set("page", String(query.page));
  params.set("per_page", String(USERS_PER_PAGE));
  return `/admin/users?${params}`;
}

/** The admin page for a query. Defaults are left out, so the plain page has no query. */
export function usersHref(query: Partial<UserQuery>) {
  const params = new URLSearchParams();
  if (query.q) params.set("q", query.q);
  if (query.role) params.set("role", query.role);
  if (query.sort && query.sort !== DEFAULT_SORT) params.set("sort", query.sort);
  if (query.page && query.page > 1) params.set("page", String(query.page));
  const search = params.toString();
  return search ? `${ADMIN_PATH}?${search}` : ADMIN_PATH;
}

export function roleLabel(role: Role) {
  return role === "admin" ? "Administrator" : "Member";
}
