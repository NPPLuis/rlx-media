// Client for the loyalty service. Used only on the web server.

import { serviceFile, serviceRequest, type RequestOptions, type Result } from "@/lib/http";

export const LOYALTY_SERVICE_URL = process.env.LOYALTY_SERVICE_URL ?? "http://localhost:8088";

/** What happened on the cards that still exist. */
export type LoyaltyStats = {
  cards: number;
  /** Cards with at least one stamp, which keep the round they are in when the rules change. */
  cards_in_round: number;
  stamps: number;
  rewards_earned: number;
  rewards_claimed: number;
};

/** How a phone wallet does with the cards of a program. */
export type WalletState = {
  configured: boolean;
  /** When Apple's certificate stops working. */
  expires_at?: string;
  /** Why some of the last changes did not get through: of the program itself, or of so many cards. */
  problems: { about: "program" | "cards"; count: number; error: string }[];
};
export type WalletStates = { google: WalletState; apple: WalletState };

export async function loyaltyRequest<T>(path: string, options?: RequestOptions): Promise<Result<T>> {
  return serviceRequest<T>(LOYALTY_SERVICE_URL, "loyalty", path, options);
}

/** Fetches a picture from the service as is, for a Route Handler to pass on. */
export async function loyaltyFile(path: string, token: string, headers?: Record<string, string>): Promise<Response | null> {
  return serviceFile(LOYALTY_SERVICE_URL, path, token, headers);
}

/** Fetches a picture anyone may see, for a Route Handler to pass on. Null when the service cannot be reached. */
export async function loyaltyPicture(slug: string, version: string, name: string): Promise<Response | null> {
  try {
    return await fetch(`${LOYALTY_SERVICE_URL}/public/programs/${encodeURIComponent(slug)}/images/${encodeURIComponent(version)}/${encodeURIComponent(name)}`, { cache: "no-store" });
  } catch {
    return null;
  }
}

/** Passes on a request that has to do with Apple Wallet and answers with the service's response as it is. Null when the service cannot be reached. */
export async function loyaltyApple(path: string, init: { method?: string; headers?: Record<string, string>; body?: string } = {}): Promise<Response | null> {
  try {
    return await fetch(`${LOYALTY_SERVICE_URL}${path}`, { ...init, cache: "no-store" });
  } catch {
    return null;
  }
}

/** Asks for a drawing of a card that is not saved, with the form the editor made. Null when the service cannot be reached. */
export async function drawPreview(brandId: string, form: ArrayBuffer, contentType: string, token: string): Promise<Response | null> {
  try {
    return await fetch(`${LOYALTY_SERVICE_URL}/brands/${encodeURIComponent(brandId)}/program/preview`, {
      method: "POST",
      cache: "no-store",
      headers: { "Content-Type": contentType, Authorization: `Bearer ${token}` },
      body: form,
    });
  } catch {
    return null;
  }
}
