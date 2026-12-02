"use server";

import { refresh } from "next/cache";

import { authRequest, type Account } from "@/lib/auth/api";
import { isRole } from "@/lib/auth/admin";
import { isUserId } from "@/lib/auth/profiles";
import { requireAccount } from "@/lib/auth/session";
import { done, failure, sentence, type FormState } from "@/lib/forms";

/**
 * Checks the arguments before anything reaches the service. Whether the caller
 * is an administrator is decided by the service on every call.
 */
async function adminCall(userId: string): Promise<{ token: string } | FormState> {
  if (!isUserId(userId)) return { message: "This account does not exist" };
  const { account, token } = await requireAccount();
  if (account.role !== "admin") return { message: "Only administrators can manage accounts" };
  if (account.id === userId) return { message: "Change your own account from account settings" };
  return { token };
}

function answer(result: Extract<Awaited<ReturnType<typeof authRequest>>, { ok: false }>): FormState {
  switch (result.error.code) {
    case "user_not_found":
      refresh();
      return { message: "This account no longer exists" };
    case "last_admin":
      return { message: sentence(result.error.message) };
    default:
      if (result.status === 403) return { message: "Only administrators can manage accounts" };
      return failure(result);
  }
}

export async function setUserRole(userId: string, role: string): Promise<FormState> {
  if (!isRole(role)) return { message: "Choose member or administrator" };
  const call = await adminCall(userId);
  if (!("token" in call)) return call;
  const result = await authRequest<Account>(`/admin/users/${encodeURIComponent(userId)}/role`, {
    method: "PATCH",
    body: { role },
    token: call.token,
  });
  if (!result.ok) return answer(result);
  refresh();
  return done();
}

export async function deleteUser(userId: string): Promise<FormState> {
  const call = await adminCall(userId);
  if (!("token" in call)) return call;
  const result = await authRequest(`/admin/users/${encodeURIComponent(userId)}`, {
    method: "DELETE",
    token: call.token,
  });
  if (!result.ok) return answer(result);
  refresh();
  return done();
}
