import assert from "node:assert/strict";
import { describe, it } from "node:test";

import { mostStamps, undoing, untilAnswered, type DeskAnswer, type DeskCard } from "./desk.ts";

const card: DeskCard = { code: "K7MP3XQA", firstName: "Ana", stamps: 5, stampsRequired: 8, reward: "O cafea", rewards: [], leftToday: 1 };
const done: DeskAnswer = { ok: true, card, event: "event-1" };
const lost: DeskAnswer = { ok: false, problem: "unreachable" };

describe("untilAnswered", () => {
  /** Answers in turn; an Error is thrown, as when the web server cannot be reached. */
  const run = async (answers: (DeskAnswer | Error)[]) => {
    const slept: number[] = [];
    let tries = 0;
    let retries = 0;
    const answer = await untilAnswered(
      async () => {
        const next = answers[tries++];
        if (next instanceof Error) throw next;
        return next;
      },
      { waits: [10, 20], sleep: async (ms) => void slept.push(ms), onRetry: () => retries++ },
    );
    return { answer, tries, slept, retries };
  };

  it("takes the first answer", async () => assert.deepEqual(await run([done]), { answer: done, tries: 1, slept: [], retries: 0 }));
  it("tries again without a connection, a little later each time", async () =>
    assert.deepEqual(await run([lost, new Error("offline"), done]), { answer: done, tries: 3, slept: [10, 20], retries: 2 }));
  it("gives up after the last wait", async () => assert.deepEqual(await run([lost, lost, lost, done]), { answer: lost, tries: 3, slept: [10, 20], retries: 2 }));
  it("does not repeat what the service refused", async () => {
    const refused: DeskAnswer = { ok: false, problem: "daily_limit" };
    assert.deepEqual(await run([refused, done]), { answer: refused, tries: 1, slept: [], retries: 0 });
  });
});

describe("undoing", () => {
  const found: DeskAnswer = { ok: true, card: { ...card, stamps: 4 }, event: null };
  const already: DeskAnswer = { ok: false, problem: "already_undone" };
  const send = (answers: (DeskAnswer | Error)[]) =>
    undoing(
      {
        undo: async () => {
          const next = answers.shift()!;
          if (next instanceof Error) throw next;
          return next;
        },
        find: async () => found,
      },
      "event-1",
      card.code,
    );

  it("is done when an answer was lost and the next says it was already undone", async () => {
    const undo = send([new Error("offline"), already]);
    assert.deepEqual(await undo(), lost);
    assert.deepEqual(await undo(), found);
  });
  it("says so when someone else undid it", async () => assert.deepEqual(await send([already])(), already));
  it("passes on the usual answers", async () => assert.deepEqual(await send([done])(), done));
});

describe("mostStamps", () => {
  for (const [leftToday, want] of [[null, 10], [0, 0], [1, 1], [4, 4], [30, 10]] as const) {
    it(`is ${want} with ${leftToday ?? "no limit"} left today`, () => assert.equal(mostStamps({ ...card, leftToday }), want));
  }
});
