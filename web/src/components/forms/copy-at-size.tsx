"use client";

import { useActionState, useId, useState } from "react";

import { SizePicker, type Size } from "@/components/forms/size-picker";
import { FormMessage, TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { copyName, type FormState } from "@/lib/forms";

type CopyAtSizeProps = {
  /** The design or video being copied. */
  item: { name: string; width: number; height: number };
  formats: Size[];
  /** What it is called in the copy: "design" or "video". */
  noun: string;
  description: string;
  action: (previous: FormState, form: FormData) => Promise<FormState>;
  open: boolean;
  onOpenChange: (open: boolean) => void;
};

const empty: FormState = {};

/** Copies a design or video at another of the offered sizes. Opened from a menu. */
export function CopyAtSize({ item, formats, noun, description, action, open, onOpenChange }: CopyAtSizeProps) {
  const [state, submit, pending] = useActionState(action, empty);
  const choices = formats.filter((f) => f.width !== item.width || f.height !== item.height);
  const [formatId, setFormatId] = useState(choices[0]?.id ?? "");
  const format = choices.find((f) => f.id === formatId);
  // The name follows the format until the person types their own.
  const [typed, setTyped] = useState<string | null>(null);
  const name = typed ?? state.values?.name ?? (format ? copyName(item.name, format.name) : item.name);
  const id = useId();

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <form action={submit} noValidate>
          <DialogHeader>
            <DialogTitle>Copy at another size</DialogTitle>
            <DialogDescription>{description}</DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-6 py-6">
            <FormMessage>{state.message}</FormMessage>
            <div>
              <input type="hidden" name="format" value={formatId} />
              <SizePicker label="Format" sizes={choices} value={formatId} onChange={setFormatId} />
              {state.fields?.format && (
                <p role="alert" className="pt-2 text-xs text-destructive">
                  {state.fields.format}
                </p>
              )}
            </div>
            <TextField
              id={`${id}-name`}
              name="name"
              label={`Name of the new ${noun}`}
              required
              maxLength={100}
              autoComplete="off"
              value={name}
              onChange={(e) => setTyped(e.target.value)}
              error={state.fields?.name}
            />
          </div>
          <DialogFooter>
            <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
            <Button type="submit" disabled={pending || !format} aria-busy={pending}>
              Make a copy
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
