// Reads shared by the pages of the Loyalty app.

import { getBrand } from "@/lib/brands/data";

import { loyaltyRequest, type LoyaltyStats, type WalletStates } from "./api";
import type { Program } from "./program";

const NO_STATS: LoyaltyStats = { cards: 0, cards_in_round: 0, stamps: 0, rewards_earned: 0, rewards_claimed: 0 };

/**
 * The brand with its loyalty program. `known` is false while the loyalty
 * service has not heard of the brand: it was made a moment ago, or before
 * there were loyalty cards and has not changed since.
 */
export async function getLoyalty(brandId: string) {
  const { brand, account, token, allowed } = await getBrand(brandId);
  const path = `/brands/${encodeURIComponent(brand.id)}`;
  const [found, counted, wallets] = await Promise.all([
    loyaltyRequest<Program>(`${path}/program`, { token }),
    loyaltyRequest<LoyaltyStats>(`${path}/loyalty-stats`, { token }),
    loyaltyRequest<WalletStates>(`${path}/wallets`, { token }),
  ]);
  if (!found.ok && found.status !== 404) throw new Error("The loyalty card could not be loaded");
  return {
    brand,
    account,
    token,
    allowed,
    program: found.ok ? found.data : null,
    stats: counted.ok ? counted.data : NO_STATS,
    /** Null when there is no program or the service did not say. */
    wallets: wallets.ok ? wallets.data : null,
    known: found.ok || found.error.code !== "brand_not_found",
  };
}
