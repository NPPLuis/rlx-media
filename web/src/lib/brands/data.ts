// Brand reads shared by the brand layout and its pages. Deduplicated within
// one render, so the layout and the page fetch the brand once.

import { cache } from "react";
import { notFound } from "next/navigation";

import { requireAccount } from "@/lib/auth/session";

import { brandsRequest, can, type Brand } from "./api";

/** The brand, the signed-in account and what they may do. A brand they cannot see is a 404. */
export const getBrand = cache(async (id: string) => {
  const { account, token } = await requireAccount();
  const result = await brandsRequest<Brand>(`/brands/${encodeURIComponent(id)}`, { token });
  if (!result.ok) {
    if (result.status === 404) notFound();
    throw new Error("The brand could not be loaded");
  }
  return { brand: result.data, account, token, allowed: can(result.data.role, account.role === "admin") };
});
