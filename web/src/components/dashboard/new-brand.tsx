"use client";

import { useActionState } from "react";
import { PlusIcon } from "@/components/icons";

import { createBrand } from "@/app/dashboard/brands/actions";
import { ShortDescriptionField } from "@/components/brands/short-description-field";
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
import { FieldGroup } from "@/components/ui/field";
import type { FormState } from "@/lib/forms";

const empty: FormState = {};

export function NewBrand({ label = "New brand" }: { label?: string }) {
  const [state, action, pending] = useActionState(createBrand, empty);
  return (
    <Dialog>
      <DialogTrigger render={<Button />}>
        <PlusIcon data-icon="inline-start" />
        {label}
      </DialogTrigger>
      <DialogContent className="sm:max-w-md">
        <form action={action} noValidate>
          <DialogHeader>
            <DialogTitle>New brand</DialogTitle>
            <DialogDescription>You can add the logo, colors, long description and files next</DialogDescription>
          </DialogHeader>
          <FieldGroup className="py-6">
            <FormMessage>{state.message}</FormMessage>
            <TextField
              name="name"
              label="Name"
              required
              maxLength={100}
              autoComplete="off"
              defaultValue={state.values?.name}
              error={state.fields?.name}
            />
            <ShortDescriptionField defaultValue={state.values?.short_description} error={state.fields?.short_description} />
          </FieldGroup>
          <DialogFooter>
            <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
            <Button type="submit" disabled={pending} aria-busy={pending}>
              Create brand
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
