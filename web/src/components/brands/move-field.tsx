"use client";

import { useState } from "react";

import { Field, FieldError, FieldLabel } from "@/components/ui/field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { MoveTarget } from "@/lib/brands/library";

/** Picks where a file or folder goes. Sent as the form field `folder`. */
export function MoveField({ id, targets, current, error }: { id: string; targets: MoveTarget[]; current: string; error?: string }) {
  const [value, setValue] = useState(current);
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldLabel htmlFor={id}>Move to</FieldLabel>
      <input type="hidden" name="folder" value={value} />
      <Select items={targets} value={value} onValueChange={(next) => next && setValue(next)}>
        <SelectTrigger
          id={id}
          className="w-full"
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? `${id}-error` : undefined}
        >
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {targets.map((target) => (
            <SelectItem key={target.value} value={target.value}>
              {target.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {error && <FieldError id={`${id}-error`}>{error}</FieldError>}
    </Field>
  );
}
