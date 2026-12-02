import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { DEFAULT_SORT, MAX_QUERY_LENGTH, USERS_PER_PAGE, parseUserQuery, usersHref, usersPath } from "./admin.ts";

describe("parseUserQuery", () => {
  const cases: { name: string; params: Parameters<typeof parseUserQuery>[0]; want: ReturnType<typeof parseUserQuery> }[] = [
    { name: "empty", params: {}, want: { q: "", role: "", sort: DEFAULT_SORT, page: 1 } },
    {
      name: "everything valid",
      params: { q: "  sara ", role: "admin", sort: "email", page: "3" },
      want: { q: "sara", role: "admin", sort: "email", page: 3 },
    },
    {
      name: "unknown role and sort fall back",
      params: { role: "owner", sort: "password_hash", page: "2" },
      want: { q: "", role: "", sort: DEFAULT_SORT, page: 2 },
    },
    { name: "sort injection", params: { sort: "name; drop table users" }, want: { q: "", role: "", sort: DEFAULT_SORT, page: 1 } },
    { name: "page zero", params: { page: "0" }, want: { q: "", role: "", sort: DEFAULT_SORT, page: 1 } },
    { name: "page negative", params: { page: "-4" }, want: { q: "", role: "", sort: DEFAULT_SORT, page: 1 } },
    { name: "page not a number", params: { page: "two" }, want: { q: "", role: "", sort: DEFAULT_SORT, page: 1 } },
    { name: "page too large", params: { page: "99999999" }, want: { q: "", role: "", sort: DEFAULT_SORT, page: 1 } },
    { name: "descending name", params: { sort: "-name" }, want: { q: "", role: "", sort: "-name", page: 1 } },
  ];
  for (const c of cases) {
    it(c.name, () => assert.deepEqual(parseUserQuery(c.params), c.want));
  }

  it("cuts a long search", () => {
    assert.equal(parseUserQuery({ q: "a".repeat(500) }).q.length, MAX_QUERY_LENGTH);
  });
});

describe("usersPath", () => {
  it("always sends the sort, page and page size", () => {
    assert.equal(
      usersPath({ q: "", role: "", sort: DEFAULT_SORT, page: 1 }),
      `/admin/users?sort=-created_at&page=1&per_page=${USERS_PER_PAGE}`,
    );
  });

  it("encodes the search", () => {
    assert.equal(
      usersPath({ q: "a&b=c", role: "member", sort: "name", page: 2 }),
      `/admin/users?q=a%26b%3Dc&role=member&sort=name&page=2&per_page=${USERS_PER_PAGE}`,
    );
  });
});

describe("usersHref", () => {
  const cases: { name: string; query: Parameters<typeof usersHref>[0]; want: string }[] = [
    { name: "defaults", query: { q: "", role: "", sort: DEFAULT_SORT, page: 1 }, want: "/dashboard/admin" },
    { name: "nothing", query: {}, want: "/dashboard/admin" },
    {
      name: "everything",
      query: { q: "ioana stan", role: "member", sort: "-email", page: 4 },
      want: "/dashboard/admin?q=ioana+stan&role=member&sort=-email&page=4",
    },
    { name: "only a page", query: { page: 2 }, want: "/dashboard/admin?page=2" },
  ];
  for (const c of cases) {
    it(c.name, () => assert.equal(usersHref(c.query), c.want));
  }
});
