"use client";

import { useEffect, useRef, useState } from "react";
import { GiftIcon, MinusIcon, PlusIcon, StampIcon, Undo2Icon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { UNDO_MS, mostStamps, problemTexts, untilAnswered, type DeskActions, type DeskAnswer, type DeskCard } from "@/lib/loyalty/desk";
import { cn } from "@/lib/utils";

import { Scanner } from "./scanner";

/** Something asked of the service and not answered yet. */
type Asked = { send: () => Promise<DeskAnswer>; said: (card: DeskCard) => string; undoable: boolean };
type Done = { text: string; /** The event that Undo takes back, while it can. */ undo: string | null };

const stampsText = (n: number) => (n === 1 ? "1 stamp" : `${n} stamps`);

/**
 * The counter: scan a card, add stamps or give a reward, undo a mistake.
 * Scanning only shows the card. Nothing counts as done before the service has
 * said so, and a request that got no answer is sent again as the same one.
 */
export function Desk({ actions }: { actions: DeskActions }) {
  const [card, setCard] = useState<DeskCard | null>(null);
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
      <div className="flex flex-col gap-6">
        <div>
          <h2 ref={heading} tabIndex={-1} className="text-2xl font-semibold tracking-tight outline-none">
            No connection
          </h2>
          <p className="mt-2 text-pretty text-muted-foreground">
            {asked.undoable
              ? "It is not known yet whether this was done. Trying again finds out, and never does it twice"
              : "Check the connection and try again"}
          </p>
        </div>
        <Button type="button" size="lg" className="h-14 w-full text-base" onClick={() => void ask(asked)}>
          Try again
        </Button>
        <Button type="button" variant="ghost" size="lg" className="h-12 w-full" onClick={next}>
          Leave it and scan another card
        </Button>
      </div>
    );
  }

  if (!card) {
    return (
      <div className="flex flex-col gap-4">
        {problem && (
          <p role="alert" className="text-sm text-destructive">
            {problem}
          </p>
        )}
        {busy ? (
          <p role="status" className="py-10 text-center text-muted-foreground">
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
  const undo = (event: string) => void ask({ send: () => actions.undo(event), said: () => `Undone for ${firstName}`, undoable: false });

  return (
    <div className="flex flex-col gap-8">
      <div className="flex flex-col gap-4">
        <h2 ref={heading} tabIndex={-1} className="text-3xl font-semibold tracking-tight text-balance outline-none">
          {done?.text ?? firstName}
        </h2>
        <div>
          <ul aria-hidden="true" className="flex flex-wrap gap-1.5">
            {Array.from({ length: card.stampsRequired }, (_, i) => (
              <li key={i} className={cn("size-5 rounded-full border-2 border-foreground/40", i < card.stamps && "border-foreground bg-foreground")} />
            ))}
          </ul>
          <p className="mt-2 tabular-nums">
            {card.stamps} of {card.stampsRequired} stamps
          </p>
          <p className="text-sm text-muted-foreground">A full card earns {card.reward}</p>
        </div>
      </div>

      {(problem || busy) && (
        <p role={problem ? "alert" : "status"} className={cn("text-sm", problem ? "text-destructive" : "text-muted-foreground")}>
          {problem ?? waiting}
        </p>
      )}

      <div className="flex flex-col gap-3">
        {done && (
          <Button type="button" size="lg" className="h-14 w-full text-base" disabled={busy} onClick={next}>
            Scan the next card
          </Button>
        )}
        {card.rewards.map((reward) => (
          <Button
            key={reward.id}
            type="button"
            size="lg"
            variant={done ? "outline" : "default"}
            className="h-14 w-full text-base"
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
              <div role="group" aria-label="How many stamps" className="flex items-center justify-between gap-4 py-1">
                <Button type="button" variant="outline" className="size-12" aria-label="One less" disabled={busy || amount <= 1} onClick={() => setCount(amount - 1)}>
                  <MinusIcon />
                </Button>
                <output className="text-2xl font-semibold tabular-nums">{amount}</output>
                <Button type="button" variant="outline" className="size-12" aria-label="One more" disabled={busy || amount >= most} onClick={() => setCount(amount + 1)}>
                  <PlusIcon />
                </Button>
              </div>
            )}
            <Button
              type="button"
              size="lg"
              variant={rewardsBefore > 0 ? "outline" : "default"}
              className="h-14 w-full text-base"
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
          <Button type="button" variant="ghost" size="lg" className="h-12 w-full" disabled={busy} onClick={() => undo(done.undo!)}>
            <Undo2Icon data-icon="inline-start" />
            Undo
          </Button>
        )}
        {!done && (
          <Button type="button" variant="ghost" size="lg" className="h-12 w-full" disabled={busy} onClick={next}>
            Scan another card
          </Button>
        )}
      </div>
    </div>
  );
}
