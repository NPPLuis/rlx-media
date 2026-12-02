"use server";

import { refresh } from "next/cache";
import { redirect } from "next/navigation";

import { requireAccount } from "@/lib/auth/session";
import {
  HEX_COLOR,
  MAX_COLORS,
  MAX_LOGO_BYTES,
  MAX_RESOURCE_BYTES,
  MAX_SHORT_DESCRIPTION,
  brandsRequest,
  formatBytes,
  type Brand,
  type BrandColor,
} from "@/lib/brands/api";
import { done, failure, text, type FormState } from "@/lib/forms";

const brandPath = (id: string) => `/brands/${encodeURIComponent(id)}`;

/** Sends the member away when the session ended while they were on the page. */
async function token() {
  return (await requireAccount()).token;
}

function file(form: FormData, key: string) {
  const value = form.get(key);
  return value instanceof File && value.size > 0 ? value : null;
}

const detailLabels = { name: "Name", short_description: "Short description" };

/** Checks the name and short description; returns the problems keyed by field. */
function checkDetails(name: string, shortDescription: string) {
  const fields: Record<string, string> = {};
  if (!name) fields.name = "Enter a name";
  else if (name.length > 100) fields.name = "Name must be at most 100 characters";
  if ([...shortDescription].length > MAX_SHORT_DESCRIPTION) {
    fields.short_description = `Short description must be at most ${MAX_SHORT_DESCRIPTION} characters`;
  }
  return Object.keys(fields).length > 0 ? fields : undefined;
}

export async function createBrand(_previous: FormState, form: FormData): Promise<FormState> {
  const name = text(form, "name").trim();
  const shortDescription = text(form, "short_description").trim();
  const values = { name, short_description: shortDescription };
  const fields = checkDetails(name, shortDescription);
  if (fields) return { fields, values };

  const result = await brandsRequest<Brand>("/brands", {
    method: "POST",
    body: { name, short_description: shortDescription },
    token: await token(),
  });
  if (!result.ok) return { ...failure(result, detailLabels), values };
  redirect(`/dashboard/brands/${result.data.id}`);
}

export async function updateDetails(id: string, _previous: FormState, form: FormData): Promise<FormState> {
  const name = text(form, "name").trim();
  const shortDescription = text(form, "short_description").trim();
  const values = { name, short_description: shortDescription };
  const fields = checkDetails(name, shortDescription);
  if (fields) return { fields, values };

  const result = await brandsRequest<Brand>(brandPath(id), {
    method: "PATCH",
    body: { name, short_description: shortDescription },
    token: await token(),
  });
  if (!result.ok) return { ...failure(result, detailLabels), values };
  refresh();
  return done();
}

export type ColorsState = { message?: string; errors?: Record<number, string>; done?: number };

export async function saveColors(id: string, colors: BrandColor[]): Promise<ColorsState> {
  if (colors.length > MAX_COLORS) return { message: `A brand can have at most ${MAX_COLORS} colors` };
  const cleaned = colors.map((c) => ({ name: c.name.trim(), hex: c.hex.trim().toLowerCase() }));
  const errors: Record<number, string> = {};
  cleaned.forEach((c, i) => {
    if (!c.name) errors[i] = "Give the color a name";
    else if (c.name.length > 40) errors[i] = "Names are at most 40 characters";
    else if (!HEX_COLOR.test(c.hex)) errors[i] = "Use a hex code such as #1a2b3c";
  });
  if (Object.keys(errors).length > 0) return { errors };

  const result = await brandsRequest<Brand>(brandPath(id), {
    method: "PATCH",
    body: { colors: cleaned },
    token: await token(),
  });
  if (!result.ok) return { message: failure(result).message ?? "Some colors are invalid" };
  refresh();
  return { done: Date.now() };
}

/** Saves the description. Called by the editor as the member types, so it does not re-render the page. */
export async function saveDescription(id: string, blocks: unknown[]): Promise<{ ok: boolean }> {
  if (!Array.isArray(blocks)) return { ok: false };
  const result = await brandsRequest<Brand>(brandPath(id), {
    method: "PATCH",
    body: { description: blocks },
    token: await token(),
  });
  return { ok: result.ok };
}

const LOGO_TYPES = ["image/png", "image/jpeg", "image/webp", "image/svg+xml"];

export async function uploadLogo(id: string, _previous: FormState, form: FormData): Promise<FormState> {
  const logo = file(form, "file");
  if (!logo) return { fields: { file: "Choose an image" } };
  if (logo.size > MAX_LOGO_BYTES) return { fields: { file: `The logo must be at most ${formatBytes(MAX_LOGO_BYTES)}` } };
  if (logo.type && !LOGO_TYPES.includes(logo.type)) return { fields: { file: "Use a PNG, JPEG, WebP or SVG image" } };

  const body = new FormData();
  body.set("file", logo, logo.name);
  const result = await brandsRequest<Brand>(`${brandPath(id)}/logo`, { method: "PUT", body, token: await token() });
  if (!result.ok) {
    if (result.status === 415) return { fields: { file: "Use a PNG, JPEG, WebP or SVG image" } };
    if (result.status === 413) return { fields: { file: `The logo must be at most ${formatBytes(MAX_LOGO_BYTES)}` } };
    return failure(result);
  }
  refresh();
  return done();
}

export async function removeLogo(id: string): Promise<FormState> {
  const result = await brandsRequest<Brand>(`${brandPath(id)}/logo`, { method: "DELETE", token: await token() });
  if (!result.ok) return failure(result);
  refresh();
  return done();
}

export async function uploadResource(id: string, _previous: FormState, form: FormData): Promise<FormState> {
  const upload = file(form, "file");
  if (!upload) return { fields: { file: "Choose a file" } };
  if (upload.size > MAX_RESOURCE_BYTES) {
    return { fields: { file: `Files can be at most ${formatBytes(MAX_RESOURCE_BYTES)}` } };
  }

  const body = new FormData();
  body.set("file", upload, upload.name);
  const result = await brandsRequest(`${brandPath(id)}/resources`, { method: "POST", body, token: await token() });
  if (!result.ok) {
    if (result.status === 413) return { fields: { file: `Files can be at most ${formatBytes(MAX_RESOURCE_BYTES)}` } };
    return failure(result, { file: "File" });
  }
  refresh();
  return done();
}

export async function deleteResource(id: string, resourceId: string): Promise<FormState> {
  const result = await brandsRequest(`${brandPath(id)}/resources/${encodeURIComponent(resourceId)}`, {
    method: "DELETE",
    token: await token(),
  });
  if (!result.ok && result.status !== 404) return failure(result);
  refresh();
  return done();
}

const COLLABORATOR_ROLES = ["editor", "viewer"];

export async function addCollaborator(id: string, _previous: FormState, form: FormData): Promise<FormState> {
  const email = text(form, "email").trim();
  const role = text(form, "role");
  const values = { email, role };
  const fields: Record<string, string> = {};
  if (!email) fields.email = "Enter their email";
  else if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email)) fields.email = "Enter a valid email address";
  if (!COLLABORATOR_ROLES.includes(role)) fields.role = "Choose editor or viewer";
  if (Object.keys(fields).length > 0) return { fields, values };

  const result = await brandsRequest(`${brandPath(id)}/collaborators`, {
    method: "POST",
    body: { email, role },
    token: await token(),
  });
  if (!result.ok) {
    if (result.error.code === "user_not_found") {
      return { fields: { email: "No one has an account with this email yet" }, values };
    }
    if (result.status === 409) return { fields: { email: "This person already works on the brand" }, values };
    return { ...failure(result, { email: "Email", role: "Role" }), values };
  }
  refresh();
  return { done: Date.now(), values: { role } };
}

export async function changeCollaboratorRole(id: string, userId: string, role: string): Promise<FormState> {
  if (!COLLABORATOR_ROLES.includes(role)) return { message: "Choose editor or viewer" };
  const result = await brandsRequest(`${brandPath(id)}/collaborators/${encodeURIComponent(userId)}`, {
    method: "PATCH",
    body: { role },
    token: await token(),
  });
  if (!result.ok) return failure(result);
  refresh();
  return done();
}

export async function removeCollaborator(id: string, userId: string): Promise<FormState> {
  const { account, token } = await requireAccount();
  const result = await brandsRequest(`${brandPath(id)}/collaborators/${encodeURIComponent(userId)}`, {
    method: "DELETE",
    token,
  });
  if (!result.ok && result.status !== 404) return failure(result);
  if (userId === account.id) redirect("/dashboard");
  refresh();
  return done();
}

export async function deleteBrand(id: string): Promise<FormState> {
  const result = await brandsRequest(brandPath(id), { method: "DELETE", token: await token() });
  if (!result.ok && result.status !== 404) return failure(result);
  redirect("/dashboard");
}
