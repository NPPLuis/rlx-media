// The rules of a brand's media library page: which query values it accepts,
// how they map to the brands service's lists, and the folder tree. No Next.js
// imports, so the tests can run it with node.

export const FILES_PER_PAGE = 20;

/** The longest search the page passes on; anything longer is cut. */
export const MAX_QUERY_LENGTH = 100;
export const MAX_FOLDER_NAME = 100;
export const MAX_FILE_NAME_BYTES = 255;
export const MAX_TAG_LENGTH = 40;
export const MAX_TAGS_PER_FILE = 20;

export type Kind = "image" | "video" | "audio" | "document" | "other";

export const kinds: { value: Kind; label: string }[] = [
  { value: "image", label: "Images" },
  { value: "video", label: "Videos" },
  { value: "audio", label: "Audio" },
  { value: "document", label: "Documents" },
  { value: "other", label: "Other" },
];

export const kindNames: Record<Kind, string> = {
  image: "Image",
  video: "Video",
  audio: "Audio",
  document: "Document",
  other: "Other",
};

/** The sorts the brands service accepts for files, in the order the page offers them. */
export const fileSorts = [
  { value: "-created_at", label: "Newest first" },
  { value: "created_at", label: "Oldest first" },
  { value: "name", label: "Name, A to Z" },
  { value: "-name", label: "Name, Z to A" },
  { value: "-size", label: "Largest first" },
  { value: "size", label: "Smallest first" },
] as const;

export type FileSort = (typeof fileSorts)[number]["value"];

export const DEFAULT_SORT: FileSort = "-created_at";

export type Folder = {
  id: string;
  name: string;
  parent_id: string | null;
  folder_count: number;
  resource_count: number;
  created_at: string;
  updated_at: string;
};

export type Tag = { name: string; count: number };

export type LibraryQuery = {
  /** The folder being browsed, or null for the top of the library. */
  folder: string | null;
  q: string;
  type: Kind | "";
  tag: string;
  author: string;
  sort: FileSort;
  page: number;
};

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const isId = (value: unknown): value is string => typeof value === "string" && UUID.test(value);

export const isKind = (value: unknown): value is Kind => kinds.some((k) => k.value === value);

export const isFileSort = (value: unknown): value is FileSort => fileSorts.some((s) => s.value === value);

// Same rule as the service: starts with a letter or digit, then letters,
// digits, spaces, hyphens and underscores.
const TAG_PATTERN = /^[\p{L}\p{N}][\p{L}\p{N} _-]*$/u;

/** Lowercases a tag and collapses its spaces, like the service. Null when it is not a valid tag. */
export function normalizeTag(raw: string): string | null {
  const tag = raw.trim().split(/\s+/).join(" ").toLowerCase();
  if (!tag || [...tag].length > MAX_TAG_LENGTH || !TAG_PATTERN.test(tag)) return null;
  return tag;
}

/** Reads the page's query, dropping anything the service would refuse. */
export function parseLibraryQuery(params: {
  folder?: string;
  q?: string;
  type?: string;
  tag?: string;
  author?: string;
  sort?: string;
  page?: string;
}): LibraryQuery {
  const page = Number.parseInt(params.page ?? "", 10);
  return {
    folder: isId(params.folder) ? params.folder.toLowerCase() : null,
    q: (params.q ?? "").trim().slice(0, MAX_QUERY_LENGTH),
    type: isKind(params.type) ? params.type : "",
    tag: normalizeTag(params.tag ?? "") ?? "",
    author: isId(params.author) ? params.author.toLowerCase() : "",
    sort: isFileSort(params.sort) ? params.sort : DEFAULT_SORT,
    page: Number.isFinite(page) && page >= 1 && page <= 10_000 ? page : 1,
  };
}

/** A search or a filter covers the whole library instead of one folder. */
export const isFiltered = (query: LibraryQuery) => query.q !== "" || query.type !== "" || query.tag !== "" || query.author !== "";

/** The brands service path for one page of files. */
export function resourcesPath(brandId: string, query: LibraryQuery) {
  const params = new URLSearchParams();
  if (isFiltered(query)) {
    if (query.q) params.set("q", query.q);
    if (query.type) params.set("type", query.type);
    if (query.tag) params.set("tag", query.tag);
    if (query.author) params.set("author", query.author);
  } else {
    params.set("folder", query.folder ?? "root");
  }
  params.set("sort", query.sort);
  params.set("page", String(query.page));
  params.set("per_page", String(FILES_PER_PAGE));
  return `/brands/${encodeURIComponent(brandId)}/resources?${params}`;
}

export const libraryBase = (brandId: string) => `/dashboard/brands/${brandId}/files`;

/** The library page for a query. Defaults are left out, so the top of the library has no query. */
export function libraryHref(brandId: string, query: Partial<LibraryQuery>) {
  const params = new URLSearchParams();
  if (query.folder) params.set("folder", query.folder);
  if (query.q) params.set("q", query.q);
  if (query.type) params.set("type", query.type);
  if (query.tag) params.set("tag", query.tag);
  if (query.author) params.set("author", query.author);
  if (query.sort && query.sort !== DEFAULT_SORT) params.set("sort", query.sort);
  if (query.page && query.page > 1) params.set("page", String(query.page));
  const search = params.toString();
  return search ? `${libraryBase(brandId)}?${search}` : libraryBase(brandId);
}

/** The href for a change of search or filter: back to page one, across the whole library, keeping the sort. */
export function filterHref(brandId: string, query: LibraryQuery, change: Partial<LibraryQuery>) {
  const next = { ...query, ...change, page: 1 };
  return libraryHref(brandId, { ...next, folder: isFiltered(next) ? null : next.folder });
}

const byName = (a: Folder, b: Folder) => a.name.localeCompare(b.name, "en", { sensitivity: "base" }) || a.id.localeCompare(b.id);

/** The folders directly inside a folder (null for the top), by name. */
export function childFolders(folders: Folder[], parentId: string | null) {
  return folders.filter((f) => f.parent_id === parentId).sort(byName);
}

/** The folders from the top of the library down to and including this one, or null when it is not there. */
export function folderPath(folders: Folder[], id: string): Folder[] | null {
  const byId = new Map(folders.map((f) => [f.id, f]));
  const path: Folder[] = [];
  let current = byId.get(id);
  while (current) {
    // A broken parent chain must not loop forever.
    if (path.includes(current)) return null;
    path.unshift(current);
    current = current.parent_id ? byId.get(current.parent_id) : undefined;
  }
  return path.length > 0 && path[0].parent_id === null ? path : null;
}

/** The value a move dialog uses for the top of the library. */
export const ROOT = "root";

export type MoveTarget = { value: string; label: string; depth: number };

/**
 * The places a file or folder can be moved to: the top of the library and
 * every folder, depth first by name. Moving a folder leaves out the folder
 * itself and everything inside it, which the service would refuse as a cycle.
 */
export function moveTargets(folders: Folder[], moving?: string): MoveTarget[] {
  const targets: MoveTarget[] = [{ value: ROOT, label: "Top of the library", depth: 0 }];
  const visit = (parentId: string | null, prefix: string, depth: number) => {
    for (const folder of childFolders(folders, parentId)) {
      if (folder.id === moving) continue;
      const label = prefix ? `${prefix} / ${folder.name}` : folder.name;
      targets.push({ value: folder.id, label, depth });
      if (depth < 50) visit(folder.id, label, depth + 1);
    }
  };
  visit(null, "", 1);
  return targets;
}

/** The label of a folder for a file found by a search: its path, or the top of the library. */
export function folderLabel(folders: Folder[], id: string | null) {
  if (!id) return "Top of the library";
  const path = folderPath(folders, id);
  return path ? path.map((f) => f.name).join(" / ") : "A folder";
}

function plainName(name: string) {
  if (name === "" || name === "." || name === "..") return false;
  // Slashes, backslashes and control characters, as the service refuses them.
  return !/[/\\\p{Cc}]/u.test(name);
}

/** Checks a folder name; returns the problem, or undefined when it is fine. */
export function checkFolderName(raw: string) {
  const name = raw.trim();
  if (!name) return "Enter a name";
  if ([...name].length > MAX_FOLDER_NAME) return `Names are at most ${MAX_FOLDER_NAME} characters`;
  if (!plainName(name)) return "Names cannot contain slashes or be . or ..";
  return undefined;
}

/** Checks a new file name; returns the problem, or undefined when it is fine. */
export function checkFileName(raw: string) {
  const name = raw.trim();
  if (!name) return "Enter a name";
  if (new TextEncoder().encode(name).length > MAX_FILE_NAME_BYTES) return "The name is too long";
  if (!plainName(name)) return "Names cannot contain slashes or be . or ..";
  return undefined;
}

/** Checks a tag; returns the problem, or undefined when it is fine. */
export function checkTag(raw: string) {
  if (!raw.trim()) return "Enter a tag";
  if ([...raw.trim().split(/\s+/).join(" ")].length > MAX_TAG_LENGTH) return `Tags are at most ${MAX_TAG_LENGTH} characters`;
  if (!normalizeTag(raw)) return "Use letters, digits, spaces, hyphens and underscores, starting with a letter or digit";
  return undefined;
}

/** A media length as the library shows it: 0:07, 3:20 or 1:02:03. */
export function formatDuration(ms: number) {
  const total = Math.max(0, Math.round(ms / 1000));
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const seconds = String(total % 60).padStart(2, "0");
  return hours > 0 ? `${hours}:${String(minutes).padStart(2, "0")}:${seconds}` : `${minutes}:${seconds}`;
}

type MediaFields = { duration_ms: number | null; width: number | null; height: number | null; has_audio: boolean | null; has_video: boolean | null };

/** The length, size and silence of a probed file, for the line under its name. Empty when it was not probed. */
export function mediaDetails(file: MediaFields): string[] {
  const out: string[] = [];
  if (file.duration_ms !== null) out.push(formatDuration(file.duration_ms));
  if (file.width !== null && file.height !== null) out.push(`${file.width} × ${file.height}`);
  if (file.has_video === true && file.has_audio === false) out.push("no sound");
  return out;
}
