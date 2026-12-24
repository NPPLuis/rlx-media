"use client";

import { useState } from "react";

import { TextRow } from "@/components/forms/rows";
import { FieldRow, List, RowTextarea } from "@/components/ui/list";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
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
    <List>
      <TextRow id={`${idPrefix}-title`} name="title" label="Title" required maxLength={MAX_TITLE} defaultValue={values.title} error={errors.title} />
      <DescriptionRow id={`${idPrefix}-description`} defaultValue={values.description} error={errors.description} />
      <CategoryRow id={`${idPrefix}-category`} initial={values.category} error={errors.category} />
      <TextRow
        id={`${idPrefix}-tags`}
        name="tags"
        label="Tags"
        defaultValue={values.tags}
        placeholder="autumn, coffee"
        hint={`Up to ${MAX_TEMPLATE_TAGS}, separated by commas. People find templates by their tags`}
        error={errors.tags}
      />
    </List>
  );
}

function DescriptionRow({ id, defaultValue, error }: { id: string; defaultValue: string; error?: string }) {
  const [length, setLength] = useState([...defaultValue].length);
  return (
    <FieldRow label="Description" htmlFor={id} error={error} hint={<span className="tabular-nums">Optional. {length} of {MAX_DESCRIPTION} characters</span>}>
      <RowTextarea
        id={id}
        name="description"
        maxLength={MAX_DESCRIPTION}
        defaultValue={defaultValue}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : `${id}-hint`}
        onChange={(e) => setLength([...e.target.value].length)}
      />
    </FieldRow>
  );
}

function CategoryRow({ id, initial, error }: { id: string; initial: string; error?: string }) {
  const [value, setValue] = useState(initial);
  return (
    <FieldRow label="Category" htmlFor={id} error={error}>
      <input type="hidden" name="category" value={value} />
      <Select items={categoryItems} value={value} onValueChange={(next) => next && setValue(next)}>
        {/* Its words start where those of the other rows do. */}
        <SelectTrigger plain id={id} className="-ml-3" aria-invalid={error ? true : undefined} aria-describedby={error ? `${id}-error` : undefined}>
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
    </FieldRow>
  );
}
