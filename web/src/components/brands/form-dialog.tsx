"use client";

import { useActionState, useState, type ReactElement, type ReactNode } from "react";

import { FormMessage } from "@/components/forms/text-field";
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

type FormDialogProps = {
  title: string;
  description?: string;
  submit: string;
  pendingLabel?: string;
  action: (previous: FormState, form: FormData) => Promise<FormState>;
  /** The fields, given the last answer so they can show its errors. */
  children: (state: FormState) => ReactNode;
  /** A trigger makes the dialog open itself; without one, pass `open` and `onOpenChange`. */
  trigger?: ReactElement;
  triggerContent?: ReactNode;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
};

/** A dialog with one form that closes once the action succeeds. */
export function FormDialog({ trigger, triggerContent, open, onOpenChange, ...form }: FormDialogProps) {
  const [own, setOwn] = useState(false);
  const isOpen = open ?? own;
  const setOpen = onOpenChange ?? setOwn;
  return (
    <Dialog open={isOpen} onOpenChange={setOpen}>
      {trigger && <DialogTrigger render={trigger}>{triggerContent}</DialogTrigger>}
      <DialogContent className="sm:max-w-md">
        {/* Mounted only while open, so a dialog opened again starts without the last error. */}
        <DialogForm {...form} onDone={() => setOpen(false)} />
      </DialogContent>
    </Dialog>
  );
}

function DialogForm({
  title,
  description,
  submit,
  pendingLabel,
  action,
  children,
  onDone,
}: Omit<FormDialogProps, "trigger" | "triggerContent" | "open" | "onOpenChange"> & { onDone: () => void }) {
  const [state, formAction, pending] = useActionState(async (previous: FormState, data: FormData) => {
    const result = await action(previous, data);
    if (result.done) onDone();
    return result;
  }, {});
  return (
    <form action={formAction} noValidate>
      <DialogHeader>
        <DialogTitle>{title}</DialogTitle>
        {description && <DialogDescription>{description}</DialogDescription>}
      </DialogHeader>
      <FieldGroup className="py-6">
        <FormMessage>{state.message}</FormMessage>
        {children(state)}
      </FieldGroup>
      <DialogFooter>
        <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
        <Button type="submit" disabled={pending} aria-busy={pending}>
          {pending && pendingLabel ? pendingLabel : submit}
        </Button>
      </DialogFooter>
    </form>
  );
}
