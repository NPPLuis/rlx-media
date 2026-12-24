"use client";

import { useActionState } from "react";
import Link from "next/link";

import { takeCard } from "@/app/join/actions";
import { FormMessage, TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import type { FormState } from "@/lib/forms";
import type { Locale } from "@/lib/loyalty/card";
import { MAX_FIRST_NAME, customerWords, joinPath } from "@/lib/loyalty/customer";

const empty: FormState = {};

/** A first name and a yes, and the card is theirs. */
export function JoinForm({ slug, locale }: { slug: string; locale: Locale }) {
  const words = customerWords[locale];
  const [state, action, pending] = useActionState(takeCard.bind(null, slug, locale), empty);
  return (
    <form action={action} noValidate>
      <FieldGroup>
        <FormMessage>{state.message}</FormMessage>
        <TextField
          name="firstName"
          label={words.firstName}
          hint={words.firstNameHint}
          autoComplete="given-name"
          autoCapitalize="words"
          required
          maxLength={MAX_FIRST_NAME}
          defaultValue={state.values?.firstName}
          error={state.fields?.firstName}
          className="h-11"
        />
        <Field data-invalid={state.fields?.accept ? true : undefined}>
          <FieldLabel htmlFor="accept" className="items-start gap-3 font-normal">
            <input
              id="accept"
              name="accept"
              type="checkbox"
              value="yes"
              required
              defaultChecked={!!state.values?.accept}
              aria-invalid={state.fields?.accept ? true : undefined}
              aria-describedby={state.fields?.accept ? "accept-error" : undefined}
              className="mt-0.5 size-5 shrink-0 accent-primary"
            />
            {words.accept}
          </FieldLabel>
          {state.fields?.accept && <FieldError id="accept-error">{state.fields.accept}</FieldError>}
          <Link href={`${joinPath(slug)}/privacy`} className="w-fit pl-8 text-sm underline underline-offset-4">
            {words.privacy}
          </Link>
        </Field>
        <Button type="submit" size="lg" disabled={pending} aria-busy={pending} className="h-12 w-full text-base">
          {words.get}
        </Button>
      </FieldGroup>
    </form>
  );
}
