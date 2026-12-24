"use client";

import { useState, useTransition } from "react";

import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { listButton } from "@/components/ui/list";
import { UNREACHABLE, type FormState } from "@/lib/forms";
import type { ProgramStatus } from "@/lib/loyalty/program";
import { cn } from "@/lib/utils";

/** What the button does in each state of the card, and what it says before it does. */
const steps: Record<ProgramStatus, { to: ProgramStatus; label: string; title: string; description: string }> = {
  draft: {
    to: "active",
    label: "Activate",
    title: "Activate the card",
    description: "Anyone who scans its poster or opens its address can then get one. You can pause it later, but not hide it again",
  },
  active: {
    to: "paused",
    label: "Pause",
    title: "Pause the card",
    description: "Nobody can get a new card or a new stamp until you activate it again. Customers keep their cards, and rewards they have earned can still be given",
  },
  paused: {
    to: "active",
    label: "Activate again",
    title: "Activate the card again",
    description: "Customers can get the card and collect stamps again, from where they were",
  },
};

/** Takes the card to its next state, after asking. */
export function StatusButton({
  status,
  action,
  row = false,
}: {
  status: ProgramStatus;
  action: (status: ProgramStatus) => Promise<FormState>;
  /** As a row of a list. */
  row?: boolean;
}) {
  const [open, setOpen] = useState(false);
  const [message, setMessage] = useState<string>();
  const [pending, start] = useTransition();
  const step = steps[status];

  const run = () =>
    start(async () => {
      const result = await action(step.to).catch((): FormState => ({ message: UNREACHABLE }));
      if (result.done) setOpen(false);
      else setMessage(result.message ?? UNREACHABLE);
    });

  return (
    <AlertDialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        setMessage(undefined);
      }}
    >
      {row ? (
        <AlertDialogTrigger className={cn(listButton, "text-link")}>{step.label}</AlertDialogTrigger>
      ) : (
        <AlertDialogTrigger render={<Button variant={status === "draft" ? "default" : "outline"} />}>{step.label}</AlertDialogTrigger>
      )}
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{step.title}</AlertDialogTitle>
          <AlertDialogDescription>{step.description}</AlertDialogDescription>
        </AlertDialogHeader>
        {message && (
          <p role="alert" className="text-sm text-destructive">
            {message}
          </p>
        )}
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <Button disabled={pending} aria-busy={pending} onClick={run}>
            {step.label}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
