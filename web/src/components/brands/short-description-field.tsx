"use client";

import { useState } from "react";

import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Textarea } from "@/components/ui/textarea";
import { MAX_SHORT_DESCRIPTION } from "@/lib/brands/api";

/** A line or two about the brand, shown under its logo. Counts characters as you type. */
export function ShortDescriptionField({ defaultValue = "", error }: { defaultValue?: string; error?: string }) {
  const [length, setLength] = useState([...defaultValue].length);
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldLabel htmlFor="short_description">Short description</FieldLabel>
      <Textarea
        id="short_description"
        name="short_description"
        rows={2}
        maxLength={MAX_SHORT_DESCRIPTION}
        defaultValue={defaultValue}
        placeholder="Coffee roasted in small batches in Oslo"
        aria-invalid={error ? true : undefined}
        aria-describedby="short_description-hint"
        onChange={(e) => setLength([...e.target.value].length)}
      />
      {error ? (
        <FieldError id="short_description-hint">{error}</FieldError>
      ) : (
        <FieldDescription id="short_description-hint" className="tabular-nums">
          Shown under the logo. {length} of {MAX_SHORT_DESCRIPTION} characters
        </FieldDescription>
      )}
    </Field>
  );
}
