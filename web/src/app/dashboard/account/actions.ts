"use server";

import { refresh } from "next/cache";
import { redirect } from "next/navigation";

import { authRequest, type Account, type Session } from "@/lib/auth/api";
import { clearSession, requireAccount, setSession } from "@/lib/auth/session";
import { done, failure, text, type FormState } from "@/lib/forms";

const labels: Record<string, string> = { name: "Name", bio: "Bio", current_password: "Current password", new_password: "New password" };

export async function updateProfile(_previous: FormState, form: FormData): Promise<FormState> {
  const name = text(form, "name").trim();
  const bio = text(form, "bio").trim();
  const isPrivate = form.get("is_private") === "on";
  const values = { name, bio };

  const fields: Record<string, string> = {};
  if (!name) fields.name = "Enter your name";
  else if (name.length > 100) fields.name = "Name must be at most 100 characters";
  if (bio.length > 500) fields.bio = "Bio must be at most 500 characters";
  if (Object.keys(fields).length > 0) return { fields, values };

  const { token } = await requireAccount();
  const result = await authRequest<Account>("/users/me", {
    method: "PATCH",
    body: { name, bio, is_private: isPrivate },
    token,
  });
  if (!result.ok) return { ...failure(result, labels), values };
  refresh();
  return done();
}

export async function changePassword(_previous: FormState, form: FormData): Promise<FormState> {
  const current = text(form, "current_password");
  const next = text(form, "new_password");

  const fields: Record<string, string> = {};
  if (!current) fields.current_password = "Enter your current password";
  if (next.length < 8) fields.new_password = "Password must be at least 8 characters";
  else if (new TextEncoder().encode(next).length > 72) fields.new_password = "Password must be at most 72 characters";
  if (Object.keys(fields).length > 0) return { fields };

  const { account, token } = await requireAccount();
  const result = await authRequest("/users/me/password", {
    method: "PUT",
    body: { current_password: current, new_password: next },
    token,
  });
  if (!result.ok) {
    if (result.error.code === "wrong_password") return { fields: { current_password: "The current password is incorrect" } };
    return failure(result, labels);
  }

  // Changing the password signs out every session, this one included, so
  // sign straight back in with the new password.
  const session = await authRequest<Session>("/auth/login", {
    method: "POST",
    body: { email: account.email, password: next },
  });
  if (!session.ok) {
    await clearSession();
    redirect("/login");
  }
  await setSession(session.data);
  return done();
}

export async function deleteAccount(): Promise<FormState> {
  const { token } = await requireAccount();
  const result = await authRequest("/users/me", { method: "DELETE", token });
  if (!result.ok) {
    if (result.error.code === "last_admin") return { message: "You are the only administrator, so this account cannot be deleted" };
    return failure(result);
  }
  await clearSession();
  redirect("/");
}
