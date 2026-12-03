"use server";

import { redirect } from "next/navigation";

import { authRequest, type Session } from "@/lib/auth/api";
import { clearSession, getRefreshToken, setSession } from "@/lib/auth/session";
import { UNREACHABLE, fieldErrors, isEmail, text, type FormState } from "@/lib/forms";

export type { FormState };

const labels: Record<string, string> = { name: "Name", email: "Email", password: "Password" };

export async function signIn(_previous: FormState, form: FormData): Promise<FormState> {
  const email = text(form, "email").trim();
  const password = text(form, "password");
  const values = { email };

  const fields: Record<string, string> = {};
  if (!email) fields.email = "Enter your email";
  if (!password) fields.password = "Enter your password";
  if (Object.keys(fields).length > 0) return { fields, values };

  const result = await authRequest<Session>("/auth/login", { method: "POST", body: { email, password } });
  if (!result.ok) {
    if (result.status === 401) return { message: "The email or password is incorrect", values };
    if (result.status === 422) return { fields: fieldErrors(result.error, labels), values };
    return { message: UNREACHABLE, values };
  }

  await setSession(result.data);
  redirect("/dashboard");
}

export async function register(_previous: FormState, form: FormData): Promise<FormState> {
  const name = text(form, "name").trim();
  const email = text(form, "email").trim();
  const password = text(form, "password");
  const values = { name, email };

  const fields: Record<string, string> = {};
  if (!name) fields.name = "Enter your name";
  else if (name.length > 100) fields.name = "Name must be at most 100 characters";
  if (!email) fields.email = "Enter your email";
  else if (!isEmail(email)) fields.email = "Email must be a valid email address";
  if (password.length < 8) fields.password = "Password must be at least 8 characters";
  else if (new TextEncoder().encode(password).length > 72) fields.password = "Password must be at most 72 characters";
  if (Object.keys(fields).length > 0) return { fields, values };

  const result = await authRequest<Session>("/auth/register", { method: "POST", body: { name, email, password } });
  if (!result.ok) {
    if (result.status === 409) return { fields: { email: "This email already has an account. Sign in instead" }, values };
    if (result.status === 422) return { fields: fieldErrors(result.error, labels), values };
    return { message: UNREACHABLE, values };
  }

  await setSession(result.data);
  redirect("/dashboard");
}

export async function signOut() {
  const refreshToken = await getRefreshToken();
  if (refreshToken) {
    // Best effort: the cookies are cleared even if the service is down.
    await authRequest("/auth/logout", { method: "POST", body: { refresh_token: refreshToken } });
  }
  await clearSession();
  redirect("/login");
}
