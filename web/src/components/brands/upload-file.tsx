"use client";

import { useActionState, useEffect, useRef } from "react";

import { uploadResource } from "@/app/dashboard/brands/actions";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { MAX_RESOURCE_BYTES, formatBytes } from "@/lib/brands/api";
import type { FormState } from "@/lib/forms";

const empty: FormState = {};

export function UploadFile({ brandId }: { brandId: string }) {
  const [state, action, pending] = useActionState(uploadResource.bind(null, brandId), empty);
  const form = useRef<HTMLFormElement>(null);

  useEffect(() => {
    if (state.done) form.current?.reset();
  }, [state.done]);

  const error = state.fields?.file ?? state.message;
  return (
    <form ref={form} action={action} noValidate>
      <Field data-invalid={error ? true : undefined}>
        <FieldLabel htmlFor="resource-file">Add a file</FieldLabel>
        <div className="flex flex-col gap-2 sm:flex-row">
          <Input
            id="resource-file"
            name="file"
            type="file"
            required
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? "resource-file-error" : "resource-file-hint"}
          />
          <Button type="submit" disabled={pending} aria-busy={pending}>
            {pending ? "Uploading" : "Upload"}
          </Button>
        </div>
        {error ? (
          <FieldError id="resource-file-error">{error}</FieldError>
        ) : (
          <FieldDescription id="resource-file-hint">Any kind of file, up to {formatBytes(MAX_RESOURCE_BYTES)}</FieldDescription>
        )}
      </Field>
    </form>
  );
}
