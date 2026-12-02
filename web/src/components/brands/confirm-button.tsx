"use client";

import { useState, useTransition, type ReactNode } from "react";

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
import type { FormState } from "@/lib/forms";

type ConfirmButtonProps = {
  /** The trigger's content. */
  children: ReactNode;
  title: string;
  description: string;
  confirm: string;
  action: () => Promise<FormState>;
  variant?: "destructive" | "ghost" | "outline";
  size?: "default" | "sm" | "icon-sm";
  label?: string;
};

/** A button that asks before it runs a destructive action. */
export function ConfirmButton({
  children,
  title,
  description,
  confirm,
  action,
  variant = "destructive",
  size = "default",
  label,
}: ConfirmButtonProps) {
  const [open, setOpen] = useState(false);
  const [message, setMessage] = useState<string>();
  const [pending, start] = useTransition();

  return (
    <AlertDialog
      open={open}
      onOpenChange={(next) => {
        setOpen(next);
        setMessage(undefined);
      }}
    >
      <AlertDialogTrigger render={<Button variant={variant} size={size} aria-label={label} />}>
        {children}
      </AlertDialogTrigger>
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>{title}</AlertDialogTitle>
          <AlertDialogDescription>{description}</AlertDialogDescription>
        </AlertDialogHeader>
        {message && (
          <p role="alert" className="text-sm text-destructive">
            {message}
          </p>
        )}
        <AlertDialogFooter>
          <AlertDialogCancel>Cancel</AlertDialogCancel>
          <Button
            variant="destructive"
            disabled={pending}
            aria-busy={pending}
            onClick={() =>
              start(async () => {
                const result = await action();
                if (result.message) setMessage(result.message);
                else setOpen(false);
              })
            }
          >
            {confirm}
          </Button>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  );
}
