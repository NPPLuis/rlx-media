"use client";

import { useState } from "react";

import { TextField } from "@/components/forms/text-field";
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Textarea } from "@/components/ui/textarea";
import type { FormState } from "@/lib/forms";
import { MAX_DESCRIPTION, MAX_TEMPLATE_TAGS, MAX_TITLE } from "@/lib/gallery/publishing";
import { categories } from "@/lib/gallery/templates";

/** What the fields start with. Tags are one line separated by commas. */
export type DetailsDefaults = { title: string; description: string; category: string; tags: string };

const categoryItems = categories.map((c) => ({ value: c.value, label: c.label }));

/** Title, description, category and tags of a template, showing the last answer's errors. */
export function TemplateFields({ state, defaults, idPrefix = "template" }: { state: FormState; defaults: DetailsDefaults; idPrefix?: string }) {
  const values = { ...defaults, ...state.values };
  const errors = state.fields ?? {};
  return (
    <>
      <TextField
        id={`${idPrefix}-title`}
        name="title"
        label="Title"
        required
        maxLength={MAX_TITLE}
        defaultValue={values.title}
        error={errors.title}
      />
      <DescriptionField id={`${idPrefix}-description`} defaultValue={values.description} error={errors.description} />
      <CategoryField id={`${idPrefix}-category`} initial={values.category} error={errors.category} />
      <TextField
        id={`${idPrefix}-tags`}
        name="tags"
        label="Tags"
        defaultValue={values.tags}
        placeholder="autumn, coffee"
        hint={`Up to ${MAX_TEMPLATE_TAGS}, separated by commas. People find templates by their tags`}
        error={errors.tags}
      />
    </>
  );
}

function DescriptionField({ id, defaultValue, error }: { id: string; defaultValue: string; error?: string }) {
  const [length, setLength] = useState([...defaultValue].length);
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldLabel htmlFor={id}>Description</FieldLabel>
      <Textarea
        id={id}
        name="description"
        rows={3}
        maxLength={MAX_DESCRIPTION}
        defaultValue={defaultValue}
        aria-invalid={error ? true : undefined}
        aria-describedby={`${id}-hint`}
        onChange={(e) => setLength([...e.target.value].length)}
      />
      {error ? (
        <FieldError id={`${id}-hint`}>{error}</FieldError>
      ) : (
        <FieldDescription id={`${id}-hint`} className="tabular-nums">
          Optional. {length} of {MAX_DESCRIPTION} characters
        </FieldDescription>
      )}
    </Field>
  );
}

function CategoryField({ id, initial, error }: { id: string; initial: string; error?: string }) {
  const [value, setValue] = useState(initial);
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldLabel htmlFor={id}>Category</FieldLabel>
      <input type="hidden" name="category" value={value} />
      <Select items={categoryItems} value={value} onValueChange={(next) => next && setValue(next)}>
        <SelectTrigger id={id} className="w-full" aria-invalid={error ? true : undefined} aria-describedby={error ? `${id}-error` : undefined}>
          <SelectValue placeholder="Choose a category" />
        </SelectTrigger>
        <SelectContent>
          {categoryItems.map((c) => (
            <SelectItem key={c.value} value={c.value}>
              {c.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {error && <FieldError id={`${id}-error`}>{error}</FieldError>}
    </Field>
  );
}
