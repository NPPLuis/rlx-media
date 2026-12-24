"use client";

import { UploadIcon } from "@/components/icons";

import { uploadResource } from "@/app/dashboard/brands/library-actions";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { MAX_RESOURCE_BYTES, formatBytes } from "@/lib/brands/api";

import { FormDialog } from "./form-dialog";

/** Uploads one file into the folder being browsed. */
export function UploadFile({ brandId, folderId, folderName }: { brandId: string; folderId: string | null; folderName: string }) {
  return (
    <FormDialog
      title="Upload a file"
      description={`It goes into ${folderName}`}
      submit="Upload"
      pendingLabel="Uploading"
      action={uploadResource.bind(null, brandId, folderId)}
      trigger={<Button />}
      triggerContent={
        <>
          <UploadIcon data-icon="inline-start" />
          Upload
        </>
      }
    >
      {(state) => {
        const error = state.fields?.file;
        return (
          <Field data-invalid={error ? true : undefined}>
            <FieldLabel htmlFor="resource-file">File</FieldLabel>
            <Input
              id="resource-file"
              name="file"
              type="file"
              required
              aria-invalid={error ? true : undefined}
              aria-describedby={error ? "resource-file-error" : "resource-file-hint"}
            />
            {error ? (
              <FieldError id="resource-file-error">{error}</FieldError>
            ) : (
              <FieldDescription id="resource-file-hint">Any kind of file, up to {formatBytes(MAX_RESOURCE_BYTES)}</FieldDescription>
            )}
          </Field>
        );
      }}
    </FormDialog>
  );
}
