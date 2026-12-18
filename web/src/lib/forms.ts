// Helpers shared by the Server Actions that back the forms.

import type { ApiError, Result } from "@/lib/http";

export type FormState = {
  /** A problem with the whole form. */
  message?: string;
  /** A problem with one field, keyed by its name. */
  fields?: Record<string, string>;
  /** What the person typed, so the form is not emptied by an error. Never a password. */
  values?: Record<string, string>;
  /** Set when the action succeeded, so the form can reset or close. */
  done?: number;
};

export const UNREACHABLE = "We could not reach the server. Try again in a moment";

export function text(form: FormData, key: string) {
  const value = form.get(key);
  return typeof value === "string" ? value : "";
}

/**
 * Whether the text looks like an email address. The service has the final say;
 * this lets a form show a mistyped email together with its other errors.
 */
export function isEmail(value: string) {
  return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value);
}

/** Turns the service's field errors ("must be at least 8 characters") into full sentences. */
export function fieldErrors(error: ApiError, labels: Record<string, string>) {
  const fields: Record<string, string> = {};
  for (const [name, problem] of Object.entries(error.fields ?? {})) {
    fields[name] = `${labels[name] ?? name} ${problem}`;
  }
  return fields;
}

/** The form state for a failed service call that has no field-specific meaning. */
export function failure<T>(result: Extract<Result<T>, { ok: false }>, labels: Record<string, string> = {}): FormState {
  if (result.status === 422 && result.error.fields) return { fields: fieldErrors(result.error, labels) };
  if (result.status === 0 || result.status >= 500) return { message: UNREACHABLE };
  return { message: sentence(result.error.message) };
}

/** Service messages are lowercase fragments; show them as a sentence without a trailing period. */
export function sentence(message: string) {
  const trimmed = message.trim().replace(/\.$/, "");
  return trimmed.charAt(0).toUpperCase() + trimmed.slice(1);
}

export const done = (): FormState => ({ done: Date.now() });

/** The name of a copy made at another format: "Autumn post, Story", within the services' 100 characters. */
export function copyName(name: string, format: string) {
  const suffix = `, ${format}`;
  return name.slice(0, Math.max(1, 100 - suffix.length)).trimEnd() + suffix;
}
