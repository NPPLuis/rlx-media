"use client";

import { useActionState, useState, useTransition } from "react";
import { MoreHorizontalIcon, XIcon } from "lucide-react";

import {
  addTag,
  deleteResource,
  moveResource,
  removeTag,
  renameResource,
} from "@/app/dashboard/brands/library-actions";
import { FormMessage, TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { MAX_TAGS_PER_FILE, MAX_TAG_LENGTH, ROOT, type MoveTarget } from "@/lib/brands/library";
import type { FormState } from "@/lib/forms";

import { ConfirmDialog } from "./confirm-dialog";
import { FormDialog } from "./form-dialog";
import { MoveField } from "./move-field";

type FileInfo = { id: string; name: string; folder_id: string | null; tags: string[] };

/** The menu of a file for editors: rename, move, tags and delete, each in its own dialog. */
export function FileActions({ brandId, file, targets }: { brandId: string; file: FileInfo; targets: MoveTarget[] }) {
  const [open, setOpen] = useState<"rename" | "move" | "tags" | "delete" | null>(null);
  const onOpenChange = (which: typeof open) => (next: boolean) => setOpen(next ? which : null);
  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" aria-label={`More for ${file.name}`} />}>
          <MoreHorizontalIcon />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-40">
          <DropdownMenuItem onClick={() => setOpen("rename")}>Rename</DropdownMenuItem>
          <DropdownMenuItem onClick={() => setOpen("move")}>Move</DropdownMenuItem>
          <DropdownMenuItem onClick={() => setOpen("tags")}>Tags</DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem variant="destructive" onClick={() => setOpen("delete")}>
            Delete
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <FormDialog
        open={open === "rename"}
        onOpenChange={onOpenChange("rename")}
        title="Rename file"
        submit="Rename"
        action={renameResource.bind(null, brandId, file.id)}
      >
        {(state) => (
          <TextField
            id={`rename-${file.id}`}
            name="name"
            label="Name"
            required
            autoComplete="off"
            defaultValue={state.values?.name ?? file.name}
            error={state.fields?.name}
          />
        )}
      </FormDialog>

      <FormDialog
        open={open === "move"}
        onOpenChange={onOpenChange("move")}
        title={`Move ${file.name}`}
        submit="Move"
        action={moveResource.bind(null, brandId, file.id)}
      >
        {(state) => (
          <MoveField id={`move-${file.id}`} targets={targets} current={file.folder_id ?? ROOT} error={state.fields?.folder} />
        )}
      </FormDialog>

      <Dialog open={open === "tags"} onOpenChange={onOpenChange("tags")}>
        <DialogContent className="sm:max-w-md">
          <TagsForm brandId={brandId} file={file} />
        </DialogContent>
      </Dialog>

      <ConfirmDialog
        open={open === "delete"}
        onOpenChange={onOpenChange("delete")}
        title={`Delete ${file.name}`}
        description="The file is removed from the brand for everyone. This cannot be undone"
        confirm="Delete file"
        action={deleteResource.bind(null, brandId, file.id)}
      />
    </>
  );
}

/** The tags of one file. Stays open while tags are added and removed; the page refreshes the list. */
function TagsForm({ brandId, file }: { brandId: string; file: FileInfo }) {
  const [state, action, pending] = useActionState(addTag.bind(null, brandId, file.id), {} as FormState);
  const [removing, startRemove] = useTransition();
  const [message, setMessage] = useState<string>();
  const full = file.tags.length >= MAX_TAGS_PER_FILE;
  return (
    <div className="flex flex-col gap-6">
      <DialogHeader>
        <DialogTitle>Tags</DialogTitle>
        <DialogDescription>Tags of {file.name}. Filter the library by a tag to find every file that has it</DialogDescription>
      </DialogHeader>
      <FormMessage>{message ?? state.message}</FormMessage>
      {file.tags.length === 0 ? (
        <p className="text-sm text-muted-foreground">No tags yet</p>
      ) : (
        <ul aria-label="Tags" className="flex flex-wrap gap-2">
          {file.tags.map((tag) => (
            <li key={tag}>
              <Button
                variant="outline"
                size="sm"
                disabled={removing}
                aria-label={`Remove the tag ${tag}`}
                onClick={() =>
                  startRemove(async () => {
                    setMessage((await removeTag(brandId, file.id, tag)).message);
                  })
                }
              >
                {tag}
                <XIcon data-icon="inline-end" aria-hidden="true" />
              </Button>
            </li>
          ))}
        </ul>
      )}
      {full ? (
        <p className="text-sm text-muted-foreground">A file can have at most {MAX_TAGS_PER_FILE} tags</p>
      ) : (
        <form action={action} noValidate className="flex flex-col gap-2 sm:flex-row sm:items-start">
          <div className="flex-1">
            <TextField
              id={`tag-${file.id}`}
              name="tag"
              label="Add a tag"
              hint="Letters, digits, spaces, hyphens and underscores"
              required
              maxLength={MAX_TAG_LENGTH}
              autoComplete="off"
              defaultValue={state.done ? "" : state.values?.tag}
              error={state.fields?.tag}
            />
          </div>
          <Button type="submit" disabled={pending} aria-busy={pending} className="sm:mt-7">
            Add
          </Button>
        </form>
      )}
    </div>
  );
}
