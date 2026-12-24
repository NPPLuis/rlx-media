"use server";

import { refresh } from "next/cache";

import { requireAccount } from "@/lib/auth/session";
import { done, failure, text, type FormState } from "@/lib/forms";
import { loyaltyRequest } from "@/lib/loyalty/api";
import { qrPath } from "@/lib/loyalty/qr";
import { MAX_PHONE_NAME, type TeamDevice } from "@/lib/loyalty/team";

const devicesPath = (brandId: string) => `/brands/${encodeURIComponent(brandId)}/team-devices`;

export type InviteState = FormState & {
  /** The link to open on the phone, also as a QR code. It works once and is not shown again. */
  invite?: { name: string; url: string; qr: { side: number; path: string } };
};

/** Makes the link that lets a phone scan the brand's cards. */
export async function invitePhone(brandId: string, _previous: InviteState, form: FormData): Promise<InviteState> {
  const values = { name: text(form, "name") };
  const name = values.name.trim();
  if (!name) return { fields: { name: "Enter who has the phone" }, values };
  if ([...name].length > MAX_PHONE_NAME) return { fields: { name: `Use at most ${MAX_PHONE_NAME} characters` }, values };

  const { token } = await requireAccount();
  const result = await loyaltyRequest<{ device: TeamDevice; invite_url: string }>(devicesPath(brandId), { method: "POST", body: { name }, token });
  if (!result.ok) return { ...failure(result, { name: "The name" }), values };
  refresh();
  const { device, invite_url: url } = result.data;
  return { ...done(), invite: { name: device.name, url, qr: qrPath(url) } };
}

/** Takes a phone off the team. From then on it can do nothing. */
export async function removePhone(brandId: string, id: string): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await loyaltyRequest(`${devicesPath(brandId)}/${encodeURIComponent(id)}`, { method: "DELETE", token });
  if (!result.ok && result.status !== 404) return failure(result);
  refresh();
  return done();
}
