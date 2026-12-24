"use client";

import { FolderPlusIcon } from "@/components/icons";

import { createFolder } from "@/app/dashboard/brands/library-actions";
import { TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { MAX_FOLDER_NAME } from "@/lib/brands/library";

import { FormDialog } from "./form-dialog";

/** Creates a folder inside the folder being browsed. */
export function NewFolder({ brandId, parentId, parentName }: { brandId: string; parentId: string | null; parentName: string }) {
  return (
    <FormDialog
      title="New folder"
      description={`It goes into ${parentName}`}
      submit="Create folder"
      action={createFolder.bind(null, brandId, parentId)}
      trigger={<Button variant="outline" />}
      triggerContent={
        <>
          <FolderPlusIcon data-icon="inline-start" />
          New folder
        </>
      }
    >
      {(state) => (
        <TextField
          id="new-folder-name"
          name="name"
          label="Name"
          required
          maxLength={MAX_FOLDER_NAME}
          autoComplete="off"
          defaultValue={state.values?.name}
          error={state.fields?.name}
        />
      )}
    </FormDialog>
  );
}
