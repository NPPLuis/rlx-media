"use client";

import { useActionState, useId, useState } from "react";
import { ScalingIcon } from "@/components/icons";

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
  DialogTrigger,
} from "@/components/ui/dialog";
import { Field, FieldError, FieldLabel } from "@/components/ui/field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { copyName, type FormState } from "@/lib/forms";

type Format = { id: string; name: string; width: number; height: number };

type CopyAtSizeProps = {
  /** The design or video being copied. */
  item: { name: string; width: number; height: number };
  formats: Format[];
  /** What it is called in the copy: "design" or "video". */
  noun: string;
  description: string;
  action: (previous: FormState, form: FormData) => Promise<FormState>;
};

const empty: FormState = {};

/** A button and dialog that copy a design or video at another preset size. */
export function CopyAtSize({ item, formats, noun, description, action }: CopyAtSizeProps) {
  const [state, submit, pending] = useActionState(action, empty);
  const choices = formats.filter((f) => f.width !== item.width || f.height !== item.height);
  const [formatId, setFormatId] = useState(choices[0]?.id ?? "");
  const format = choices.find((f) => f.id === formatId);
  // The name follows the format until the person types their own.
  const [typed, setTyped] = useState<string | null>(null);
  const name = typed ?? state.values?.name ?? (format ? copyName(item.name, format.name) : item.name);
  const id = useId();
  const items = choices.map((f) => ({ value: f.id, label: `${f.name}, ${f.width} × ${f.height}` }));

  return (
    <Dialog>
      <DialogTrigger
        render={<Button variant="ghost" size="icon-sm" aria-label={`Copy ${item.name} at another size`} title="Copy at another size" />}
      >
        <ScalingIcon />
      </DialogTrigger>
      <DialogContent className="sm:max-w-md">
        <form action={submit} noValidate>
          <DialogHeader>
            <DialogTitle>Copy at another size</DialogTitle>
            <DialogDescription>{description}</DialogDescription>
          </DialogHeader>
          <div className="flex flex-col gap-6 py-6">
            <FormMessage>{state.message}</FormMessage>
            <Field data-invalid={state.fields?.format ? true : undefined}>
              <FieldLabel htmlFor={`${id}-format`}>Format</FieldLabel>
              <input type="hidden" name="format" value={formatId} />
              <Select
                items={items}
                value={formatId}
                onValueChange={(value) => {
                  if (value) setFormatId(value);
                }}
              >
                <SelectTrigger id={`${id}-format`} className="w-full" aria-invalid={state.fields?.format ? true : undefined}>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {items.map((choice) => (
                    <SelectItem key={choice.value} value={choice.value}>
                      {choice.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {state.fields?.format && <FieldError>{state.fields.format}</FieldError>}
            </Field>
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
