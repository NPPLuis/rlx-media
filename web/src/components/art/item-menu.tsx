"use client";

import { useState, type ComponentProps } from "react";

import { ConfirmDialog } from "@/components/brands/confirm-dialog";
import { CopyAtSize } from "@/components/forms/copy-at-size";
import { MoreIcon } from "@/components/icons";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";

type Closed<T> = Omit<T, "open" | "onOpenChange">;

/** What can be done with a design or a video from the list it is in. */
export function ItemMenu({ copy, remove }: { copy: Closed<ComponentProps<typeof CopyAtSize>>; remove: Closed<ComponentProps<typeof ConfirmDialog>> }) {
  const [open, setOpen] = useState<"copy" | "remove" | null>(null);
  return (
    <>
      <DropdownMenu>
        <DropdownMenuTrigger render={<Button variant="ghost" size="icon-sm" aria-label={`More for ${copy.item.name}`} />}>
          <MoreIcon />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" className="w-52">
          <DropdownMenuItem onClick={() => setOpen("copy")}>Copy at another size</DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem variant="destructive" onClick={() => setOpen("remove")}>
            Delete
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
      <CopyAtSize {...copy} open={open === "copy"} onOpenChange={(next) => setOpen(next ? "copy" : null)} />
      <ConfirmDialog {...remove} open={open === "remove"} onOpenChange={(next) => setOpen(next ? "remove" : null)} />
    </>
  );
}
