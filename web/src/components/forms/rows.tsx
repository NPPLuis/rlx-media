import type { ComponentProps, ReactNode } from "react";

import { FieldRow, RowInput } from "@/components/ui/list";

/** A field of a grouped list, with its hint or error wired up for screen readers. */
export function TextRow({
  name,
  label,
  hint,
  error,
  id = name,
  ...input
}: { name: string; label: string; hint?: string; error?: string } & Omit<ComponentProps<"input">, "name">) {
  return (
    <FieldRow label={label} htmlFor={id} hint={hint} error={error}>
      <RowInput
        id={id}
        name={name}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : hint ? `${id}-hint` : undefined}
        {...input}
      />
    </FieldRow>
  );
}

/** Under a group of fields: whether they are saved, and the button that does it. */
export function FormActions({ done, note, children }: { done?: unknown; note?: ReactNode; children: ReactNode }) {
  return (
    <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3 pt-3">
      <p className="min-w-0 flex-1 basis-60 px-4 text-xs text-pretty text-muted-foreground">{note}</p>
      <div className="ml-auto flex items-center gap-4">
        <span role="status" className="text-sm text-muted-foreground">
          {done ? "Saved" : ""}
        </span>
        {children}
      </div>
    </div>
  );
}
