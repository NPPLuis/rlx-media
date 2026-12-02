import assert from "node:assert/strict";
import { describe, it } from "node:test";

import {
  formatDuration,
  mediaDetails,
  DEFAULT_SORT,
  FILES_PER_PAGE,
  MAX_QUERY_LENGTH,
  ROOT,
  checkFileName,
  checkFolderName,
  checkTag,
  childFolders,
  filterHref,
  folderLabel,
  folderPath,
  isFiltered,
  libraryHref,
  moveTargets,
  normalizeTag,
  parseLibraryQuery,
  resourcesPath,
  type Folder,
  type LibraryQuery,
} from "./library.ts";

const BRAND = "0193a000-0000-7000-8000-000000000001";
const A = "0193a000-0000-7000-8000-00000000000a";
const B = "0193a000-0000-7000-8000-00000000000b";
const C = "0193a000-0000-7000-8000-00000000000c";
const D = "0193a000-0000-7000-8000-00000000000d";
const USER = "0193a000-0000-7000-8000-0000000000ff";

const base: LibraryQuery = { folder: null, q: "", type: "", tag: "", author: "", sort: DEFAULT_SORT, page: 1 };

function folder(id: string, name: string, parent: string | null): Folder {
  return { id, name, parent_id: parent, folder_count: 0, resource_count: 0, created_at: "", updated_at: "" };
}

// Photos (A) > 2026 (B) > Spring (C); Logos (D) at the top.
const tree = [folder(C, "Spring", B), folder(A, "Photos", null), folder(B, "2026", A), folder(D, "logos", null)];

describe("parseLibraryQuery", () => {
  const cases: { name: string; params: Parameters<typeof parseLibraryQuery>[0]; want: LibraryQuery }[] = [
    { name: "empty", params: {}, want: base },
    {
      name: "everything valid",
      params: { folder: A, q: "  logo ", type: "image", tag: " Print  Ready ", author: USER, sort: "-size", page: "2" },
      want: { folder: A, q: "logo", type: "image", tag: "print ready", author: USER, sort: "-size", page: 2 },
    },
    { name: "folder not an ID", params: { folder: "root" }, want: base },
    { name: "folder uppercase", params: { folder: A.toUpperCase() }, want: { ...base, folder: A } },
    { name: "unknown type", params: { type: "spreadsheet" }, want: base },
    { name: "bad tag", params: { tag: "-draft" }, want: base },
    { name: "tag with punctuation", params: { tag: "a,b" }, want: base },
    { name: "author not an ID", params: { author: "sara" }, want: base },
    { name: "sort injection", params: { sort: "name; drop table resources" }, want: base },
    { name: "sort not offered", params: { sort: "updated_at" }, want: base },
    { name: "page zero", params: { page: "0" }, want: base },
    { name: "page too large", params: { page: "99999999" }, want: base },
    { name: "page not a number", params: { page: "two" }, want: base },
  ];
  for (const c of cases) {
    it(c.name, () => assert.deepEqual(parseLibraryQuery(c.params), c.want));
  }

  it("cuts a long search", () => {
    assert.equal(parseLibraryQuery({ q: "x".repeat(500) }).q.length, MAX_QUERY_LENGTH);
  });
});

describe("normalizeTag", () => {
  const cases: [string, string | null][] = [
    ["Print  Ready", "print ready"],
    ["  logo ", "logo"],
    ["2026_spring-launch", "2026_spring-launch"],
    ["Ärger", "ärger"],
    ["", null],
    ["   ", null],
    ["_draft", null],
    ["a/b", null],
    ["x".repeat(40), "x".repeat(40)],
    ["x".repeat(41), null],
  ];
  for (const [raw, want] of cases) {
    it(JSON.stringify(raw), () => assert.equal(normalizeTag(raw), want));
  }
});

describe("resourcesPath", () => {
  it("browses the top of the library", () => {
    assert.equal(
      resourcesPath(BRAND, base),
      `/brands/${BRAND}/resources?folder=root&sort=-created_at&page=1&per_page=${FILES_PER_PAGE}`,
    );
  });
  it("browses a folder", () => {
    assert.match(resourcesPath(BRAND, { ...base, folder: A, sort: "name", page: 3 }), new RegExp(`\\?folder=${A}&sort=name&page=3&`));
  });
  it("searches the whole library and drops the folder", () => {
    const path = resourcesPath(BRAND, { ...base, folder: A, q: "a&b", type: "video", tag: "print ready", author: USER });
    const params = new URL(path, "http://x").searchParams;
    assert.equal(params.get("folder"), null);
    assert.equal(params.get("q"), "a&b");
    assert.equal(params.get("type"), "video");
    assert.equal(params.get("tag"), "print ready");
    assert.equal(params.get("author"), USER);
  });
});

describe("libraryHref and filterHref", () => {
  it("leaves out the defaults", () => {
    assert.equal(libraryHref(BRAND, base), `/dashboard/brands/${BRAND}/files`);
  });
  it("keeps everything else", () => {
    assert.equal(
      libraryHref(BRAND, { folder: A, sort: "name", page: 2 }),
      `/dashboard/brands/${BRAND}/files?folder=${A}&sort=name&page=2`,
    );
  });
  it("a filter starts at page one across the library", () => {
    assert.equal(
      filterHref(BRAND, { ...base, folder: A, page: 4, sort: "name" }, { type: "image" }),
      `/dashboard/brands/${BRAND}/files?type=image&sort=name`,
    );
  });
  it("a sort change keeps the folder while browsing", () => {
    assert.equal(filterHref(BRAND, { ...base, folder: A, page: 4 }, { sort: "-size" }), `/dashboard/brands/${BRAND}/files?folder=${A}&sort=-size`);
  });
  it("isFiltered", () => {
    assert.equal(isFiltered(base), false);
    assert.equal(isFiltered({ ...base, folder: A, sort: "name" }), false);
    assert.equal(isFiltered({ ...base, author: USER }), true);
  });
});

describe("folder tree", () => {
  it("children by name, case-insensitive", () => {
    assert.deepEqual(
      childFolders(tree, null).map((f) => f.name),
      ["logos", "Photos"],
    );
    assert.deepEqual(
      childFolders(tree, A).map((f) => f.id),
      [B],
    );
  });
  it("path from the top", () => {
    assert.deepEqual(
      folderPath(tree, C)?.map((f) => f.name),
      ["Photos", "2026", "Spring"],
    );
    assert.equal(folderPath(tree, USER), null);
  });
  it("a broken chain is no path", () => {
    assert.equal(folderPath([folder(A, "x", B), folder(B, "y", A)], A), null);
    assert.equal(folderPath([folder(A, "x", USER)], A), null);
  });
  it("move targets for a file", () => {
    assert.deepEqual(
      moveTargets(tree).map((t) => [t.value, t.label]),
      [
        [ROOT, "Top of the library"],
        [D, "logos"],
        [A, "Photos"],
        [B, "Photos / 2026"],
        [C, "Photos / 2026 / Spring"],
      ],
    );
  });
  it("a folder cannot move into itself or below", () => {
    assert.deepEqual(
      moveTargets(tree, B).map((t) => t.value),
      [ROOT, D, A],
    );
  });
  it("folder labels", () => {
    assert.equal(folderLabel(tree, null), "Top of the library");
    assert.equal(folderLabel(tree, C), "Photos / 2026 / Spring");
  });
});

describe("name checks", () => {
  const folderCases: [string, boolean][] = [
    ["Photos", true],
    ["  Photos  ", true],
    ["", false],
    ["   ", false],
    ["a/b", false],
    ["a\\b", false],
    ["..", false],
    ["tab\there", false],
    ["x".repeat(100), true],
    ["x".repeat(101), false],
  ];
  for (const [name, ok] of folderCases) {
    it(`folder ${JSON.stringify(name)}`, () => assert.equal(checkFolderName(name) === undefined, ok));
  }

  const fileCases: [string, boolean][] = [
    ["logo.svg", true],
    ["", false],
    ["a/b.png", false],
    ["x".repeat(255), true],
    ["x".repeat(256), false],
    // 128 two-byte letters are 256 bytes.
    ["é".repeat(128), false],
  ];
  for (const [name, ok] of fileCases) {
    it(`file ${JSON.stringify(name.slice(0, 20))} (${name.length})`, () => assert.equal(checkFileName(name) === undefined, ok));
  }

  it("tags", () => {
    assert.equal(checkTag("print ready"), undefined);
    assert.equal(checkTag(""), "Enter a tag");
    assert.match(checkTag("x".repeat(41)) ?? "", /at most/);
    assert.match(checkTag("#hash") ?? "", /letters/);
  });
});

describe("media details", () => {
  it("formats durations", () => {
    const cases: [number, string][] = [
      [0, "0:00"],
      [499, "0:00"],
      [7_400, "0:07"],
      [12_500, "0:13"],
      [200_100, "3:20"],
      [3_723_000, "1:02:03"],
      [-5, "0:00"],
    ];
    for (const [ms, want] of cases) assert.equal(formatDuration(ms), want);
  });

  it("lists what was probed", () => {
    const none = { duration_ms: null, width: null, height: null, has_audio: null, has_video: null };
    assert.deepEqual(mediaDetails(none), []);
    assert.deepEqual(mediaDetails({ ...none, width: 40, height: 30 }), ["40 × 30"]);
    assert.deepEqual(mediaDetails({ ...none, duration_ms: 200_100, has_audio: true, has_video: false }), ["3:20"]);
    assert.deepEqual(mediaDetails({ duration_ms: 12_500, width: 1080, height: 1920, has_audio: true, has_video: true }), ["0:13", "1080 × 1920"]);
    assert.deepEqual(mediaDetails({ duration_ms: 400, width: 640, height: 360, has_audio: false, has_video: true }), ["0:00", "640 × 360", "no sound"]);
  });
});
