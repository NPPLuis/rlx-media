// The cards of a brand's customers as the loyalty service lists and changes
// them. No React or DOM imports, so `node --test` runs it.

import type { ApiError } from "@/lib/http";

import type { DeskAnswer, DeskCard, Problem } from "./desk.ts";

export type Reward = { id: string; title: string };

/** A card in a list. */
export type CardRow = {
  code: string;
  first_name: string;
  stamps: number;
  /** Those of the round the card is in. */
  stamps_required: number;
  reward: string;
  /** How many times it was stamped. */
  visits: number;
  unused_rewards: number;
  created_at: string;
  /** When it was last used. */
  updated_at: string;
};

export type CardView = CardRow & {
  rewards: Reward[];
  /** Null when the program has no daily limit. */
  remaining_today: number | null;
};

/** One thing done to a card. */
export type CardEvent = {
  id: string;
  type: "stamp" | "claim";
  count: number;
  actor_id: string;
  /** The name of the team's phone that did it, null for a member of the brand. */
  actor_name: string | null;
  /** The rewards a stamp earned or a claim gave. */
  rewards: Reward[];
  created_at: string;
  undone_at: string | null;
};

export type CardDetails = CardView & { events: CardEvent[] };

export type CardAction = { event: CardEvent; card: CardView };

export const toDeskCard = (card: CardView): DeskCard => ({
  code: card.code,
  firstName: card.first_name,
  stamps: card.stamps,
  stampsRequired: card.stamps_required,
  reward: card.reward,
  rewards: card.rewards,
  leftToday: card.remaining_today,
});

const problems: Record<string, Problem> = {
  card_not_found: "not_found",
  too_many_lookups: "too_many",
  daily_limit_reached: "daily_limit",
  no_reward: "no_reward",
  reward_not_found: "no_reward",
  program_not_active: "paused",
  undo_expired: "undo_expired",
  not_latest: "not_latest",
  already_undone: "already_undone",
  event_not_found: "not_found",
  forbidden: "forbidden",
  brand_not_found: "forbidden",
  // A phone that was taken off the team.
  invalid_token: "forbidden",
  unauthenticated: "forbidden",
};

/** Why the service did nothing. A status of 0, or a gateway's, means it may still have: asking again with the same key finds out. */
export function refusal(result: { status: number; error: ApiError }): DeskAnswer {
  if (result.status === 0 || (result.status >= 502 && result.status <= 504)) return { ok: false, problem: "unreachable" };
  return { ok: false, problem: problems[result.error.code] ?? "failed" };
}

export const CARDS_PER_PAGE = 25;
export const MAX_QUERY_LENGTH = 100;

/** The sorts the service accepts, in the order the page offers them. */
export const cardSorts = [
  { value: "-updated_at", label: "Last used first" },
  { value: "-created_at", label: "Newest first" },
  { value: "-visits", label: "Most visits first" },
  { value: "first_name", label: "Name, A to Z" },
] as const;
export type CardSort = (typeof cardSorts)[number]["value"];
const DEFAULT_SORT: CardSort = "-updated_at";

export const isCardSort = (value: unknown): value is CardSort => cardSorts.some((s) => s.value === value);

export type CardQuery = { q: string; sort: CardSort; page: number };

/** Reads the page's query, dropping anything the service would refuse. */
export function parseCardQuery(params: { q?: string; sort?: string; page?: string }): CardQuery {
  const page = Number.parseInt(params.page ?? "", 10);
  return {
    q: (params.q ?? "").trim().slice(0, MAX_QUERY_LENGTH),
    sort: isCardSort(params.sort) ? params.sort : DEFAULT_SORT,
    page: Number.isFinite(page) && page >= 1 && page <= 10_000 ? page : 1,
  };
}

/** The service's path for one page of the list. */
export function cardsPath(brandId: string, { q, sort, page }: CardQuery) {
  const params = new URLSearchParams({ sort, page: String(page), per_page: String(CARDS_PER_PAGE) });
  if (q) params.set("q", q);
  return `/brands/${encodeURIComponent(brandId)}/cards?${params}`;
}

/** The customers page for a query. Defaults are left out, so the plain page has no query. */
export function cardsHref(brandId: string, { q, sort, page }: Partial<CardQuery> = {}) {
  const params = new URLSearchParams();
  if (q) params.set("q", q);
  if (sort && sort !== DEFAULT_SORT) params.set("sort", sort);
  if (page && page > 1) params.set("page", String(page));
  return `/loyalty/${brandId}/customers${params.size > 0 ? `?${params}` : ""}`;
}

/** What an action did, such as "3 stamps, earned O cafea gratuită". */
export function eventText(event: Pick<CardEvent, "type" | "count" | "rewards">): string {
  const titles = event.rewards.map((r) => r.title).join(", ");
  if (event.type === "claim") return titles ? `Gave ${titles}` : "Gave a reward";
  const stamps = event.count === 1 ? "1 stamp" : `${event.count} stamps`;
  return titles ? `${stamps}, earned ${titles}` : stamps;
}

const formats = new Map<string, Intl.DateTimeFormat>();

/** A time where the shop is, such as "24 Dec 2026, 10:12". */
export function formatWhen(iso: string, timeZone: string): string {
  let format = formats.get(timeZone);
  if (!format) {
    format = new Intl.DateTimeFormat("en-GB", { day: "numeric", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit", hourCycle: "h23", timeZone });
    formats.set(timeZone, format);
  }
  return format.format(new Date(iso));
}
