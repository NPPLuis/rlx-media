// What happens at the counter: a card is found, gets stamps or gives a reward,
// and the last of these can be undone. No React or DOM imports, so
// `node --test` runs it.

/** A customer's card as the person at the counter sees it. */
export type DeskCard = {
  code: string;
  firstName: string;
  stamps: number;
  stampsRequired: number;
  /** What the round under way earns. */
  reward: string;
  /** Rewards earned and not given yet, the oldest first. */
  rewards: { id: string; title: string }[];
  /** How many stamps the card can still get today, or null when there is no limit. */
  leftToday: number | null;
};

export type Problem =
  | "unreachable"
  | "not_found"
  | "too_many"
  | "daily_limit"
  | "no_reward"
  | "paused"
  | "undo_expired"
  | "not_latest"
  | "already_undone"
  | "forbidden"
  | "failed";

/** The card after what was asked, with the event that undoes it, or why nothing was done. */
export type DeskAnswer = { ok: true; card: DeskCard; event: string | null } | { ok: false; problem: Problem };

/**
 * What the counter asks of the service. `key` is made when the person
 * confirms and stays the same for every try, so a request that arrives twice
 * is carried out once.
 */
export type DeskActions = {
  find: (code: string) => Promise<DeskAnswer>;
  stamp: (code: string, count: number, key: string) => Promise<DeskAnswer>;
  give: (code: string, reward: string, key: string) => Promise<DeskAnswer>;
  undo: (event: string) => Promise<DeskAnswer>;
};

export const problemTexts: Record<Problem, string> = {
  unreachable: "There is no connection",
  not_found: "No card of this brand has this code",
  too_many: "Too many codes without a card were tried. Wait a few minutes",
  daily_limit: "This card has all the stamps it can get today",
  no_reward: "This card has no reward to give",
  paused: "The card is paused, so it gets no stamps. Rewards already earned can still be given",
  undo_expired: "It can only be undone in the first 2 minutes",
  not_latest: "The card was used again since, so this can no longer be undone",
  already_undone: "This was already undone",
  forbidden: "You can no longer work with this brand's cards",
  failed: "Something went wrong. Try again in a moment",
};

/** How long the last thing done to a card can be undone. */
export const UNDO_MS = 2 * 60 * 1000;

/** The most stamps one tap can add. */
export const MAX_AT_ONCE = 10;

/** How many stamps can be added to a card at once now. */
export const mostStamps = (card: DeskCard) => Math.min(card.leftToday ?? MAX_AT_ONCE, MAX_AT_ONCE);

/**
 * Undoes an event, for untilAnswered. An undo has no key, so when an answer
 * was lost on the way and the next try finds it undone already, that is the
 * first try's doing and not a problem.
 */
export function undoing({ undo, find }: Pick<DeskActions, "undo" | "find">, event: string, code: string): () => Promise<DeskAnswer> {
  let lost = false;
  return async () => {
    const answer = await undo(event).catch((): DeskAnswer => ({ ok: false, problem: "unreachable" }));
    if (answer.ok) return answer;
    if (answer.problem === "already_undone" && lost) return find(code);
    lost ||= answer.problem === "unreachable";
    return answer;
  };
}

const pause = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms));

/**
 * Sends a request until the service answers it, waiting a little longer after
 * each try without a connection. The last answer may still be "unreachable".
 */
export async function untilAnswered(
  send: () => Promise<DeskAnswer>,
  { waits = [1000, 2000, 4000], sleep = pause, onRetry }: { waits?: number[]; sleep?: (ms: number) => Promise<void>; onRetry?: () => void } = {},
): Promise<DeskAnswer> {
  for (let tries = 0; ; tries++) {
    // A Server Action that does not reach the web server throws.
    const answer = await send().catch((): DeskAnswer => ({ ok: false, problem: "unreachable" }));
    if (answer.ok || answer.problem !== "unreachable" || tries === waits.length) return answer;
    onRetry?.();
    await sleep(waits[tries]);
  }
}
