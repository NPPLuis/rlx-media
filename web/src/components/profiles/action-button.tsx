"use client";

import { useActionState } from "react";

import { Button } from "@/components/ui/button";
import type { FormState } from "@/lib/forms";

/** A one-click follow action that shows the service's answer when it fails. */
export function ActionButton({
  action,
  children,
  label,
  variant = "default",
  size = "default",
}: {
  action: () => Promise<FormState>;
  children: string;
  /** A longer accessible name, for buttons whose text needs the person's name to make sense. */
  label?: string;
  variant?: "default" | "outline" | "ghost";
  size?: "default" | "sm";
}) {
  const [state, run, pending] = useActionState(async () => action(), {});
  return (
    <form action={run} className="flex flex-col items-start gap-1 sm:items-end">
      <Button type="submit" variant={variant} size={size} disabled={pending} aria-busy={pending} aria-label={label}>
        {children}
      </Button>
      {state.message && (
        <p role="alert" className="text-xs text-destructive sm:text-right">
          {state.message}
        </p>
      )}
    </form>
  );
}
