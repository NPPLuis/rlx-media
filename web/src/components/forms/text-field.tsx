import { useId, type InputHTMLAttributes } from "react";

import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

type TextFieldProps = InputHTMLAttributes<HTMLInputElement> & {
  name: string;
  label: string;
  hint?: string;
  error?: string;
};

/** A labelled input with its hint or error, wired up for screen readers. */
export function TextField({ name, label, hint, error, id, ...input }: TextFieldProps) {
  // Not the name: the page before this one stays in the document, hidden, and may have a field of the same name.
  const own = useId();
  const fieldId = id ?? own;
  const described = error ? `${fieldId}-error` : hint ? `${fieldId}-hint` : undefined;
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldLabel htmlFor={fieldId}>{label}</FieldLabel>
      <Input id={fieldId} name={name} aria-invalid={error ? true : undefined} aria-describedby={described} {...input} />
      {error ? (
        <FieldError id={`${fieldId}-error`}>{error}</FieldError>
      ) : (
        hint && <FieldDescription id={`${fieldId}-hint`}>{hint}</FieldDescription>
      )}
    </Field>
  );
}

/** A problem with the whole form. Always rendered so screen readers announce it. */
export function FormMessage({ children, className }: { children?: string; className?: string }) {
  return (
    <p role="alert" className={children ? cn("text-sm text-destructive", className) : "sr-only"}>
      {children}
    </p>
  );
}
