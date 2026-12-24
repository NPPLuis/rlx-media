// Reads of the pages customers open, without an account.

import { cache } from "react";
import { notFound } from "next/navigation";

import { loyaltyRequest } from "./api";
import type { CustomerCard, PublicProgram } from "./customer";

/** A program customers can see. A draft, or an address that names none, is a 404. */
export const getPublicProgram = cache(async (slug: string) => {
  const result = await loyaltyRequest<PublicProgram>(`/public/programs/${encodeURIComponent(slug)}`);
  if (result.ok) return result.data;
  if (result.status === 404) notFound();
  throw new Error("The loyalty card could not be loaded");
});

/** The card a token opens, or null when it was deleted or never was one. */
export const findCustomerCard = cache(async (token: string) => {
  const result = await loyaltyRequest<CustomerCard>(`/public/cards/${encodeURIComponent(token)}`);
  if (result.ok) return result.data;
  if (result.status === 404) return null;
  throw new Error("The loyalty card could not be loaded");
});
