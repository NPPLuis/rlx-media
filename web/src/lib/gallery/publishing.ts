// The rules of the template details form, the same as the gallery service's:
// a title, an optional description, a category and up to ten tags. No Next.js
// imports, so the tests can run it with node.

import { MAX_TAG_LENGTH, normalizeTag } from "../brands/library.ts";

import { isCategory, type Category } from "./templates.ts";

export const MAX_TITLE = 100;
export const MAX_DESCRIPTION = 1000;
export const MAX_TEMPLATE_TAGS = 10;

export type TemplateDetails = {
  title: string;
  description: string;
  category: Category;
  tags: string[];
};

/** What the form sends, as typed. Tags are one line separated by commas. */
export type DetailsInput = { title: string; description: string; category: string; tags: string };

const length = (value: string) => [...value].length;

/** Splits the tags line and normalizes each tag like the service does. */
export function parseTags(raw: string): { tags: string[] } | { error: string } {
  const tags: string[] = [];
  for (const part of raw.split(",")) {
    const trimmed = part.trim();
    if (!trimmed) continue;
    const tag = normalizeTag(trimmed);
    if (!tag) {
      if (length(trimmed.split(/\s+/).join(" ")) > MAX_TAG_LENGTH) {
        return { error: `Tags are at most ${MAX_TAG_LENGTH} characters` };
      }
      return { error: `"${trimmed}" is not a tag. Use letters, digits, spaces, hyphens and underscores` };
    }
    if (!tags.includes(tag)) tags.push(tag);
  }
  if (tags.length > MAX_TEMPLATE_TAGS) return { error: `Use at most ${MAX_TEMPLATE_TAGS} tags` };
  return { tags };
}

/** The tags as the form shows them. */
export const formatTags = (tags: string[]) => tags.join(", ");

/** Checks the form; the details to send, or a message per field. */
export function readTemplateDetails(input: DetailsInput): { details: TemplateDetails } | { fields: Record<string, string> } {
  const fields: Record<string, string> = {};
  const title = input.title.trim();
  const description = input.description.trim();

  if (!title) fields.title = "Enter a title";
  else if (length(title) > MAX_TITLE) fields.title = `The title is at most ${MAX_TITLE} characters`;
  if (length(description) > MAX_DESCRIPTION) fields.description = `The description is at most ${MAX_DESCRIPTION} characters`;
  if (!isCategory(input.category)) fields.category = "Choose a category";
  const tags = parseTags(input.tags);
  if ("error" in tags) fields.tags = tags.error;

  if (Object.keys(fields).length > 0 || !isCategory(input.category) || "error" in tags) return { fields };
  return { details: { title, description, category: input.category, tags: tags.tags } };
}

/** The category a new template starts with, guessed from the artboard's shape. */
export function suggestCategory(width: number, height: number): Category {
  const ratio = width / height;
  const near = (target: number) => Math.abs(ratio - target) / target < 0.01;
  if (near(1) || near(4 / 5)) return "post";
  if (ratio <= 0.6) return "story";
  if (near(Math.SQRT1_2) || near(Math.SQRT2)) return "print";
  if (near(16 / 9)) return "presentation";
  if (ratio >= 2.5) return "banner";
  return "other";
}
