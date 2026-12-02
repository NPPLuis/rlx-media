"use client";

import { useState } from "react";
import { MoreHorizontalIcon } from "lucide-react";

import { deleteFolder, moveFolder, renameFolder } from "@/app/dashboard/brands/library-actions";
import { TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { MAX_FOLDER_NAME, ROOT, type MoveTarget } from "@/lib/brands/library";

import { ConfirmDialog } from "./confirm-dialog";
import { FormDialog } from "./form-dialog";
import { MoveField } from "./move-field";

type FolderInfo = { id: string; name: string; parent_id: string | null; empty: boolean };

/** The menu of a folder for editors: rename, move and, when it is empty, delete. */
export function FolderActions({ brandId, folder, targets }: { brandId: string; folder: FolderInfo; targets: MoveTarget[] }) {
  const [open, setOpen] = useState<"rename" | "move" | "delete" | null>(null);
  const onOpenChange = (which: typeof open) => (next: boolean) => setOpen(next ? which : null);
  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" aria-label={`More for the folder ${folder.name}`} />}>
          <MoreHorizontalIcon />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-48">
          <DropdownMenuItem onClick={() => setOpen("rename")}>Rename</DropdownMenuItem>
          <DropdownMenuItem onClick={() => setOpen("move")}>Move</DropdownMenuItem>
          <DropdownMenuSeparator />
          {folder.empty ? (
            <DropdownMenuItem variant="destructive" onClick={() => setOpen("delete")}>
              Delete
            </DropdownMenuItem>
          ) : (
            <DropdownMenuItem disabled>Delete when empty</DropdownMenuItem>
          )}
        </DropdownMenuContent>
      </DropdownMenu>

      <FormDialog
        open={open === "rename"}
        onOpenChange={onOpenChange("rename")}
        title="Rename folder"
        submit="Rename"
        action={renameFolder.bind(null, brandId, folder.id)}
      >
        {(state) => (
          <TextField
            id={`rename-folder-${folder.id}`}
            name="name"
            label="Name"
            required
            maxLength={MAX_FOLDER_NAME}
            autoComplete="off"
            defaultValue={state.values?.name ?? folder.name}
            error={state.fields?.name}
          />
        )}
      </FormDialog>

      <FormDialog
        open={open === "move"}
        onOpenChange={onOpenChange("move")}
        title={`Move ${folder.name}`}
        description="Everything inside moves with it"
        submit="Move"
        action={moveFolder.bind(null, brandId, folder.id)}
      >
        {(state) => (
          <MoveField
            id={`move-folder-${folder.id}`}
            targets={targets}
            current={folder.parent_id ?? ROOT}
            error={state.fields?.folder}
          />
        )}
      </FormDialog>

      <ConfirmDialog
        open={open === "delete"}
        onOpenChange={onOpenChange("delete")}
        title={`Delete ${folder.name}`}
        description="The folder is empty, so no files are deleted with it"
        confirm="Delete folder"
        action={deleteFolder.bind(null, brandId, folder.id)}
      />
    </>
  );
}
