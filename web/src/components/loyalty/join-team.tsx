"use client";

import { useActionState } from "react";

import { FormMessage } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import type { FormState } from "@/lib/forms";

/**
 * Opens the link of a phone when someone taps, not when the page loads: a
 * messenger that looks at the link to show a preview would use it up.
 */
export function JoinTeam({ action }: { action: () => Promise<FormState> }) {
  const [state, submit, pending] = useActionState(action, {});
  return (
    <form action={submit} className="flex flex-col gap-4">
      <FormMessage>{state.message}</FormMessage>
      <Button type="submit" size="lg" className="h-14 w-full rounded-xl text-base" disabled={pending} aria-busy={pending}>
        Use this phone
      </Button>
    </form>
  );
}
