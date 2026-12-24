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
import type { FormState } from "@/lib/forms";
import type { Locale } from "@/lib/loyalty/card";
import { customerWords } from "@/lib/loyalty/customer";
import { cn } from "@/lib/utils";

/** Lets a customer delete their own card, after asking. */
export function RemoveCard({ locale, action }: { locale: Locale; action: () => Promise<FormState> }) {
  const words = customerWords[locale];
  const [message, setMessage] = useState<string>();
  const [pending, start] = useTransition();
  return (
    <AlertDialog onOpenChange={() => setMessage(undefined)}>
      <AlertDialogTrigger className={cn(listButton, "text-destructive")}>{words.remove}</AlertDialogTrigger>
      <AlertDialogContent lang={locale}>
        <AlertDialogHeader>
          <AlertDialogTitle>{words.removeTitle}</AlertDialogTitle>
          <AlertDialogDescription>{words.removeText}</AlertDialogDescription>
        </AlertDialogHeader>
        {message && (
          <p role="alert" className="text-sm text-destructive">
            {message}
          </p>
        )}
        <AlertDialogFooter>
          <AlertDialogCancel>{words.cancel}</AlertDialogCancel>
          <Button
            variant="destructive"
            disabled={pending}
            aria-busy={pending}
            onClick={() =>
              start(async () => {
                const result = await action();
                if (result?.message) setMessage(result.message);
              })
            }
          >
            {words.remove}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
