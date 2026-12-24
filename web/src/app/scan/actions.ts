"use server";

import { cookies } from "next/headers";
import { redirect } from "next/navigation";

import { cookieIsSecure } from "@/lib/auth/api";
import { UNREACHABLE, done, type FormState } from "@/lib/forms";
import type { RequestOptions } from "@/lib/http";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { refusal, toDeskCard, type CardAction, type CardView } from "@/lib/loyalty/cards";
import type { DeskAnswer } from "@/lib/loyalty/desk";
import { phoneAuthorization } from "@/lib/loyalty/phone";
import { PHONE_COOKIE, PHONE_SECONDS, SCAN_PATH } from "@/lib/loyalty/team";

/** Opens the link of a phone, once, and remembers on it that it may scan. */
export async function joinTeam(code: string): Promise<FormState> {
  const result = await loyaltyRequest<{ token: string }>("/public/team-devices", { method: "POST", body: { code } });
  if (!result.ok) return { message: result.status === 0 || result.status >= 500 ? UNREACHABLE : "This link does not work any more. Ask for a new one" };
  (await cookies()).set(PHONE_COOKIE, result.data.token, {
    httpOnly: true,
    sameSite: "lax",
    secure: cookieIsSecure(),
    path: SCAN_PATH,
    maxAge: PHONE_SECONDS,
  });
  redirect(SCAN_PATH);
}

/** Takes this phone off the team. */
export async function leaveTeam(): Promise<FormState> {
  const result = await loyaltyRequest("/team", { method: "DELETE", headers: await phoneAuthorization() });
  if (!result.ok && result.status !== 401) return { message: UNREACHABLE };
  (await cookies()).delete({ name: PHONE_COOKIE, path: SCAN_PATH });
  return done();
}

/** Finds a customer's card by its code. */
export async function findCard(code: string): Promise<DeskAnswer> {
  const result = await loyaltyRequest<CardView>(cardPath(code), { headers: await phoneAuthorization() });
  return result.ok ? { ok: true, card: toDeskCard(result.data), event: null } : refusal(result);
}

/** Adds stamps. The same key again does nothing twice and answers the same. */
export async function stampCard(code: string, count: number, key: string): Promise<DeskAnswer> {
  return act(`${cardPath(code)}/stamps`, { body: { count }, headers: { "Idempotency-Key": key } });
}

/** Gives one of the rewards the card earned. The key works as in `stampCard`. */
export async function giveReward(code: string, reward: string, key: string): Promise<DeskAnswer> {
  return act(`${cardPath(code)}/claims`, { body: { reward_id: reward }, headers: { "Idempotency-Key": key } });
}

/** Takes back the last thing this phone did to a card. */
export async function undoEvent(event: string): Promise<DeskAnswer> {
  return act(`/team/card-events/${encodeURIComponent(event)}/undo`, {});
}

const cardPath = (code: string) => `/team/cards/${encodeURIComponent(code)}`;

async function act(path: string, { body, headers }: RequestOptions): Promise<DeskAnswer> {
  const result = await loyaltyRequest<CardAction>(path, { method: "POST", body, headers: { ...headers, ...(await phoneAuthorization()) } });
  return result.ok ? { ok: true, card: toDeskCard(result.data.card), event: result.data.event.id } : refusal(result);
}
