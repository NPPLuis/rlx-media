"use server";

import { cookies, headers } from "next/headers";
import { redirect } from "next/navigation";

import { cookieIsSecure } from "@/lib/auth/api";
import { text, type FormState } from "@/lib/forms";
import { loyaltyRequest } from "@/lib/loyalty/api";
import type { Locale } from "@/lib/loyalty/card";
import { clientIp } from "@/lib/loyalty/client-ip";
import { CARD_COOKIE, REMEMBER_SECONDS, cardPath, customerWords, firstNameProblem, joinPath } from "@/lib/loyalty/customer";

/** Gives a new customer a card, remembers it on their phone and opens it. */
export async function takeCard(slug: string, locale: Locale, _previous: FormState, form: FormData): Promise<FormState> {
  const words = customerWords[locale === "en" ? "en" : "ro"];
  const values = { firstName: text(form, "firstName"), accept: text(form, "accept") };
  const fields: Record<string, string> = {};
  const problem = firstNameProblem(values.firstName, locale);
  if (problem) fields.firstName = problem;
  if (!values.accept) fields.accept = words.mustAccept;
  if (Object.keys(fields).length > 0) return { fields, values };

  const ip = clientIp((await headers()).get("x-forwarded-for"), Number(process.env.PROXIES_IN_FRONT) || 1);
  const result = await loyaltyRequest<{ token: string }>(`/public/programs/${encodeURIComponent(slug)}/cards`, {
    method: "POST",
    body: { first_name: values.firstName.trim(), accepted_terms: true },
    headers: ip ? { "X-Client-IP": ip } : undefined,
  });
  if (!result.ok) {
    if (result.error.code === "too_many_cards") return { message: words.tooMany, values };
    if (result.error.code === "program_not_active") return { message: words.paused, values };
    if (result.error.fields?.first_name) return { fields: { firstName: words.nameWrong }, values };
    return { message: words.failed, values };
  }
  const { token } = result.data;
  // Only the page that gives cards needs to know, to open this one the next time.
  (await cookies()).set(CARD_COOKIE, token, { httpOnly: true, sameSite: "lax", secure: cookieIsSecure(), path: joinPath(slug), maxAge: REMEMBER_SECONDS });
  redirect(cardPath(token));
}

/** Puts a customer's card into Google Wallet and answers with the address where they save it to their phone. */
export async function addToGoogle(token: string, locale: Locale): Promise<{ url: string } | { message: string }> {
  const result = await loyaltyRequest<{ save_url: string }>(`/public/cards/${encodeURIComponent(token)}/google`, { method: "POST" });
  return result.ok ? { url: result.data.save_url } : { message: customerWords[locale === "en" ? "en" : "ro"].walletFailed };
}

/** Deletes a customer's own card, at their wish. */
export async function removeCard(token: string, slug: string, locale: Locale): Promise<FormState> {
  const result = await loyaltyRequest(`/public/cards/${encodeURIComponent(token)}`, { method: "DELETE" });
  if (!result.ok && result.status !== 404) return { message: customerWords[locale === "en" ? "en" : "ro"].removeFailed };
  (await cookies()).delete({ name: CARD_COOKIE, path: joinPath(slug) });
  redirect(`${joinPath(slug)}?deleted=1`);
}
