"use client";

import { useEffect, useRef, useState } from "react";
import { GiftIcon, MinusIcon, PlusIcon, StampIcon, UndoIcon } from "@/components/icons";

import { Button } from "@/components/ui/button";
import { UNDO_MS, mostStamps, problemTexts, undoing, untilAnswered, type DeskActions, type DeskAnswer, type DeskCard } from "@/lib/loyalty/desk";
import { cn } from "@/lib/utils";

import { Scanner } from "./scanner";
import { StampDots } from "./stamp-dots";

/** Something asked of the service and not answered yet. */
type Asked = { send: () => Promise<DeskAnswer>; said: (card: DeskCard) => string; undoable: boolean };
type Done = { text: string; /** The event that Undo takes back, while it can. */ undo: string | null };

/** The buttons of the counter are pressed in a hurry. */
const large = "h-14 w-full rounded-xl text-base";

const stampsText = (n: number) => (n === 1 ? "1 stamp" : `${n} stamps`);

/**
 * The counter: scan a card, add stamps or give a reward, undo a mistake.
 * Scanning only shows the card. Nothing counts as done before the service has
 * said so, and a request that got no answer is sent again as the same one.
 */
export function Desk({ actions, open = null }: { actions: DeskActions; /** A card found some other way, to start with. */ open?: DeskCard | null }) {
  const [card, setCard] = useState(open);
  const [done, setDone] = useState<Done | null>(null);
  const [problem, setProblem] = useState<string>();
  const [asked, setAsked] = useState<Asked | null>(null);
  const [connection, setConnection] = useState<"fine" | "retrying" | "lost">("fine");
  const [count, setCount] = useState(1);
  // The first scan waits for a tap; after a customer the camera opens by itself.
  const [again, setAgain] = useState(false);
  const heading = useRef<HTMLHeadingElement>(null);

  // Undo goes away when its time is up. The service keeps the time that counts.
  const undoable = done?.undo;
  useEffect(() => {
    if (!undoable) return;
    const timer = setTimeout(() => setDone((d) => d && { ...d, undo: null }), UNDO_MS);
    return () => clearTimeout(timer);
  }, [undoable]);

  // A new card or result is what a screen reader should read next.
  useEffect(() => {
    heading.current?.focus();
  }, [card?.code, done?.text]);

  const ask = async (next: Asked) => {
    setAsked(next);
    setProblem(undefined);
    setConnection("fine");
    const answer = await untilAnswered(next.send, { onRetry: () => setConnection("retrying") });
    if (!answer.ok && answer.problem === "unreachable") {
      setConnection("lost");
      return;
    }
    setAsked(null);
    setConnection("fine");
    if (!answer.ok) {
      setProblem(problemTexts[answer.problem]);
      return;
    }
    setCard(answer.card);
    setCount(1);
    const text = next.said(answer.card);
    setDone(text ? { text, undo: next.undoable ? answer.event : null } : null);
  };

  const find = (code: string) => void ask({ send: () => actions.find(code), said: () => "", undoable: false });

  const next = () => {
    setCard(null);
    setDone(null);
    setProblem(undefined);
    setAsked(null);
    setConnection("fine");
    setAgain(true);
  };

  const busy = asked !== null;
  const waiting = connection === "retrying" ? "No connection. Trying again" : "One moment";

  if (connection === "lost" && asked) {
    return (
      <div className="flex flex-1 flex-col gap-8">
        <div>
          <h2 ref={heading} tabIndex={-1} className="text-3xl font-semibold outline-none">
            No connection
          </h2>
          <p className="mt-2 text-pretty text-muted-foreground">
            {asked.undoable
              ? "It is not known yet whether this was done. Trying again finds out, and never does it twice"
              : "Check the connection and try again"}
          </p>
        </div>
        <div className="mt-auto flex flex-col gap-3 sm:mt-0">
          <Button type="button" size="lg" className={large} onClick={() => void ask(asked)}>
            Try again
          </Button>
          <Button type="button" variant="ghost" size="lg" className={large} onClick={next}>
            Leave it and scan another card
          </Button>
        </div>
      </div>
    );
  }

  if (!card) {
    return (
      <div className="flex flex-1 flex-col gap-4">
        {problem && (
          <p role="alert" className="text-center text-sm text-pretty text-destructive">
            {problem}
          </p>
        )}
        {busy ? (
          <p role="status" className="surface flex aspect-square w-full items-center justify-center rounded-3xl text-muted-foreground">
            {waiting}
          </p>
        ) : (
          <Scanner onCode={find} startWithCamera={again} />
        )}
      </div>
    );
  }

  const most = mostStamps(card);
  const amount = Math.min(count, Math.max(most, 1));
  const { code, firstName } = card;
  const rewardsBefore = card.rewards.length;

  const stamp = () => {
    const key = crypto.randomUUID();
    void ask({
      send: () => actions.stamp(code, amount, key),
      said: (after) =>
        after.rewards.length > rewardsBefore
          ? `${firstName} earned ${after.rewards[after.rewards.length - 1].title}`
          : `${stampsText(amount)} added for ${firstName}`,
      undoable: true,
    });
  };
  const give = (reward: { id: string; title: string }) => {
    const key = crypto.randomUUID();
    void ask({ send: () => actions.give(code, reward.id, key), said: () => `${reward.title} given to ${firstName}`, undoable: true });
  };
  const undo = (event: string) => void ask({ send: undoing(actions, event, code), said: () => `Undone for ${firstName}`, undoable: false });

  return (
    <div className="flex flex-1 flex-col gap-8">
      <div className="flex flex-col gap-6">
        <h2 ref={heading} tabIndex={-1} className="text-4xl font-semibold text-balance break-words outline-none">
          {done?.text ?? firstName}
        </h2>
        <div className="flex flex-col gap-3">
          <StampDots stamps={card.stamps} required={card.stampsRequired} />
          <p className="tabular-nums">
            {card.stamps} of {card.stampsRequired} stamps
            <span className="block text-sm text-muted-foreground">A full card earns {card.reward}</span>
          </p>
        </div>
      </div>

      {(problem || busy) && (
        <p role={problem ? "alert" : "status"} className={cn("text-sm", problem ? "text-destructive" : "text-muted-foreground")}>
          {problem ?? waiting}
        </p>
      )}

      {/* At the bottom of a phone, under the thumb. */}
      <div className="mt-auto flex flex-col gap-3 sm:mt-0">
        {done && (
          <Button type="button" size="lg" className={large} disabled={busy} onClick={next}>
            Scan the next card
          </Button>
        )}
        {card.rewards.map((reward) => (
          <Button
            key={reward.id}
            type="button"
            size="lg"
            variant={done ? "outline" : "default"}
            className={large}
            disabled={busy}
            onClick={() => give(reward)}
          >
            <GiftIcon data-icon="inline-start" />
            <span className="truncate">Give {reward.title}</span>
          </Button>
        ))}
        {!done && (
          <>
            {most > 1 && (
              <div role="group" aria-label="How many stamps" className="surface flex items-center justify-between gap-4 p-1.5">
                <Button type="button" variant="outline" className="size-12 rounded-xl" aria-label="One less" disabled={busy || amount <= 1} onClick={() => setCount(amount - 1)}>
                  <MinusIcon />
                </Button>
                <output className="text-2xl font-semibold tabular-nums" aria-live="polite">{amount}</output>
                <Button type="button" variant="outline" className="size-12 rounded-xl" aria-label="One more" disabled={busy || amount >= most} onClick={() => setCount(amount + 1)}>
                  <PlusIcon />
                </Button>
              </div>
            )}
            <Button
              type="button"
              size="lg"
              variant={rewardsBefore > 0 ? "outline" : "default"}
              className={large}
              disabled={busy || most === 0}
              onClick={stamp}
            >
              <StampIcon data-icon="inline-start" />
              Add {stampsText(amount)}
            </Button>
            {most === 0 && <p className="text-center text-sm text-muted-foreground">{problemTexts.daily_limit}</p>}
          </>
        )}
        {done?.undo && (
          <Button type="button" variant="ghost" size="lg" className={large} disabled={busy} onClick={() => undo(done.undo!)}>
            <UndoIcon data-icon="inline-start" />
            Undo
          </Button>
        )}
        {!done && (
          <Button type="button" variant="ghost" size="lg" className={large} disabled={busy} onClick={next}>
            Scan another card
          </Button>
        )}
      </div>
    </div>
  );
}
