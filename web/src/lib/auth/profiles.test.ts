import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  availableLists,
  count,
  isUserId,
  listHref,
  listPath,
  pickList,
  pickPage,
  relation,
  showsDetails,
  type Profile,
} from "./profiles.ts";

const id = "01a23614-a48a-727a-9496-985ecd55f4ef";
const viewer = "01a23614-a604-732b-9d0a-fdf0c250ffa9";

function profile(overrides: Partial<Profile> = {}): Profile {
  return {
    id,
    name: "Ioana Stan",
    avatar_url: "",
    is_private: false,
    bio: "Editor",
    created_at: "2026-12-01T10:00:00Z",
    followers_count: 2,
    following_count: 1,
    ...overrides,
  };
}

describe("isUserId", () => {
  for (const [value, want] of [
    [id, true],
    [id.toUpperCase(), true],
    ["", false],
    ["me", false],
    [`${id}x`, false],
    ["01a23614-a48a-727a-9496-985ecd55f4e", false],
  ] as const) {
    it(`${JSON.stringify(value)} is ${want}`, () => assert.equal(isUserId(value), want));
  }
});

describe("relation", () => {
  const cases: { name: string; profile: Profile; viewer: string | null; want: string }[] = [
    { name: "visitor", profile: profile(), viewer: null, want: "visitor" },
    { name: "owner", profile: profile(), viewer: id, want: "owner" },
    { name: "public, not following", profile: profile({ follow_status: "none" }), viewer, want: "follow" },
    { name: "private, not following", profile: profile({ is_private: true, follow_status: "none" }), viewer, want: "request" },
    { name: "pending request", profile: profile({ is_private: true, follow_status: "pending" }), viewer, want: "requested" },
    { name: "accepted", profile: profile({ follow_status: "accepted" }), viewer, want: "following" },
    { name: "admin sees full account without a status", profile: profile(), viewer, want: "follow" },
  ];
  for (const c of cases) {
    it(c.name, () => assert.equal(relation(c.profile, c.viewer), c.want));
  }
});

describe("availableLists", () => {
  const hidden = profile({ is_private: true, bio: undefined, created_at: undefined });
  it("hides the lists without details", () => {
    assert.equal(showsDetails(hidden), false);
    assert.deepEqual(availableLists(hidden, "request"), []);
  });
  it("shows followers and following on a visible profile", () => {
    assert.deepEqual(availableLists(profile(), "visitor"), ["followers", "following"]);
    assert.deepEqual(availableLists(profile({ is_private: true }), "following"), ["followers", "following"]);
  });
  it("adds the requests for the owner of a private profile", () => {
    assert.deepEqual(availableLists(profile({ is_private: true }), "owner"), ["followers", "following", "requests"]);
    assert.deepEqual(availableLists(profile(), "owner"), ["followers", "following"]);
  });
});

describe("pickList", () => {
  const all = ["followers", "following", "requests"] as const;
  it("keeps an allowed list", () => assert.equal(pickList("following", [...all]), "following"));
  it("falls back to the first list", () => assert.equal(pickList("requests", ["followers", "following"]), "followers"));
  it("falls back when missing", () => assert.equal(pickList(undefined, [...all]), "followers"));
  it("returns null when nothing is allowed", () => assert.equal(pickList("followers", []), null));
});

describe("pickPage", () => {
  for (const [value, want] of [
    [undefined, 1],
    ["", 1],
    ["3", 3],
    ["0", 1],
    ["-2", 1],
    ["abc", 1],
    ["99999", 1],
  ] as const) {
    it(`${JSON.stringify(value)} is ${want}`, () => assert.equal(pickPage(value), want));
  }
});

describe("paths", () => {
  it("pages a profile's list", () => {
    assert.equal(listPath(id, "followers", 2), `/users/${id}/followers?sort=-date&page=2&per_page=20`);
    assert.equal(listPath(id, "following", 1), `/users/${id}/following?sort=-date&page=1&per_page=20`);
  });
  it("pages the caller's requests", () => {
    assert.equal(listPath(id, "requests", 1), "/users/me/follow-requests?sort=-date&page=1&per_page=20");
  });
  it("links to the profile with the list and page", () => {
    assert.equal(listHref(id, "followers"), `/u/${id}`);
    assert.equal(listHref(id, "followers", 2), `/u/${id}?page=2`);
    assert.equal(listHref(id, "following"), `/u/${id}?list=following`);
    assert.equal(listHref(id, "requests", 3), `/u/${id}?list=requests&page=3`);
  });
});

describe("count", () => {
  it("uses the singular for one", () => assert.equal(count(1, "follower", "followers"), "1 follower"));
  it("uses the plural otherwise", () => {
    assert.equal(count(0, "follower", "followers"), "0 followers");
    assert.equal(count(1200, "follower", "followers"), "1,200 followers");
  });
});
