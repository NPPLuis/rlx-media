"use server";

import { requireAccount } from "@/lib/auth/session";
import type { RequestOptions } from "@/lib/http";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { refusal, toDeskCard, type CardAction, type CardView } from "@/lib/loyalty/cards";
import type { DeskAnswer } from "@/lib/loyalty/desk";

const brandPath = (brandId: string) => `/brands/${encodeURIComponent(brandId)}`;
const cardPath = (brandId: string, code: string) => `${brandPath(brandId)}/cards/${encodeURIComponent(code)}`;

/** Finds a customer's card by its code. */
export async function findCard(brandId: string, code: string): Promise<DeskAnswer> {
  const { token } = await requireAccount();
  const result = await loyaltyRequest<CardView>(cardPath(brandId, code), { token });
  return result.ok ? { ok: true, card: toDeskCard(result.data), event: null } : refusal(result);
}

/** Adds stamps. The same key again does nothing twice and answers the same. */
export async function stampCard(brandId: string, code: string, count: number, key: string): Promise<DeskAnswer> {
  return act(`${cardPath(brandId, code)}/stamps`, { body: { count }, headers: { "Idempotency-Key": key } });
}

/** Gives one of the rewards the card earned. The key works as in `stampCard`. */
export async function giveReward(brandId: string, code: string, reward: string, key: string): Promise<DeskAnswer> {
  return act(`${cardPath(brandId, code)}/claims`, { body: { reward_id: reward }, headers: { "Idempotency-Key": key } });
}

/** Takes back the last thing done to a card. */
export async function undoEvent(brandId: string, event: string): Promise<DeskAnswer> {
  return act(`${brandPath(brandId)}/card-events/${encodeURIComponent(event)}/undo`, {});
}

async function act(path: string, options: RequestOptions): Promise<DeskAnswer> {
  const { token } = await requireAccount();
  const result = await loyaltyRequest<CardAction>(path, { method: "POST", ...options, token });
  return result.ok ? { ok: true, card: toDeskCard(result.data.card), event: result.data.event.id } : refusal(result);
}
