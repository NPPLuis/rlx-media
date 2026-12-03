// The version history of designs and video projects as their services return
// it, and the wording the history pages use. No Next.js imports, so the tests
// can run it with node.

/** One version in a list, without its document. Video projects add `fps` and `duration`. */
export type VersionSummary = {
  id: string;
  /** The design or project version its last save produced. */
  version: number;
  width: number;
  height: number;
  saved_by: string;
  /** The design or project version this one brought back, for a restore. */
  restored_from: number | null;
  created_at: string;
  saved_at: string;
};

/** The services keep the newest 50 versions, so one page holds the whole history. */
export const VERSIONS_PER_PAGE = 50;

const VERSION_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** The version the page shows: the one named in the address, or the newest. */
export function pickVersion<T extends VersionSummary>(versions: T[], param: string | string[] | undefined): T | null {
  const id = typeof param === "string" && VERSION_ID.test(param) ? param.toLowerCase() : null;
  return (id && versions.find((v) => v.id.toLowerCase() === id)) || versions[0] || null;
}

const day = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short", year: "numeric", timeZone: "UTC" });
const clock = new Intl.DateTimeFormat("en-GB", { hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone: "UTC" });

/**
 * When a version was saved: "3 Dec 2026, 14:02 UTC", or a stretch of saves
 * such as "3 Dec 2026, 14:02 to 14:09 UTC". Times are UTC, like every date in the app.
 */
export function savedText(version: Pick<VersionSummary, "created_at" | "saved_at">) {
  const from = new Date(version.created_at);
  const to = new Date(version.saved_at);
  const start = `${day.format(from)}, ${clock.format(from)}`;
  if (clock.format(from) === clock.format(to) && day.format(from) === day.format(to)) return `${start} UTC`;
  const end = day.format(from) === day.format(to) ? clock.format(to) : `${day.format(to)}, ${clock.format(to)}`;
  return `${start} to ${end} UTC`;
}

/** Who saved a version: "You", their name, or a deleted account. */
export function savedBy(userId: string, me: string, names: ReadonlyMap<string, string>) {
  if (userId === me) return "You";
  return names.get(userId) || "A deleted account";
}

/** A `savedBy` name for the middle of a sentence: "Saved by you", but "Saved by Sara Lind". */
export function midSentence(name: string) {
  return name === "You" || name === "A deleted account" ? name.toLowerCase() : name;
}

/**
 * What a restore brought back, named by the version that holds that state
 * when it is still in the history.
 */
export function restoreText(version: VersionSummary, versions: VersionSummary[]) {
  if (version.restored_from === null) return null;
  const source = versions.find((v) => v.version === version.restored_from);
  return source ? `Restored the version from ${savedText({ created_at: source.saved_at, saved_at: source.saved_at })}` : "Restored an earlier version";
}

/** Whether a version holds the state the design or project has now. */
export const isCurrent = (version: VersionSummary, current: number) => version.version === current;
