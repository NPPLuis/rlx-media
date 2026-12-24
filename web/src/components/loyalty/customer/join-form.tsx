"use client";

import { useActionState, useId } from "react";

import { takeCard } from "@/app/join/actions";
import { TextRow } from "@/components/forms/rows";
import { FormMessage } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { List, ListItem, ListRow } from "@/components/ui/list";
import type { FormState } from "@/lib/forms";
import type { Locale } from "@/lib/loyalty/card";
import { MAX_FIRST_NAME, customerWords, joinPath } from "@/lib/loyalty/customer";

const empty: FormState = {};

/** A first name and a yes, and the card is theirs. */
export function JoinForm({ slug, locale }: { slug: string; locale: Locale }) {
  const words = customerWords[locale];
  const accept = useId();
  const [state, action, pending] = useActionState(takeCard.bind(null, slug, locale), empty);
  return (
    <form action={action} noValidate className="flex flex-col gap-5">
      <FormMessage className="px-4">{state.message}</FormMessage>
      <div>
        <List>
          <TextRow
            name="firstName"
            label={words.firstName}
            hint={words.firstNameHint}
            placeholder={words.firstNameExample}
            autoComplete="given-name"
            autoCapitalize="words"
            enterKeyHint="done"
            required
            maxLength={MAX_FIRST_NAME}
            defaultValue={state.values?.firstName}
            error={state.fields?.firstName}
          />
          <ListItem>
            <label htmlFor={accept} className="flex items-start gap-3 px-4 py-3.5 text-sm text-pretty">
              <input
                id={accept}
                name="accept"
                type="checkbox"
                value="yes"
                required
                defaultChecked={!!state.values?.accept}
                aria-invalid={state.fields?.accept ? true : undefined}
                aria-describedby={state.fields?.accept ? `${accept}-error` : undefined}
                className="size-[22px] shrink-0 accent-primary"
              />
              {words.accept}
            </label>
          </ListItem>
          <ListRow href={`${joinPath(slug)}/privacy`} title={words.privacy} />
        </List>
        {state.fields?.accept && (
          <p id={`${accept}-error`} role="alert" className="px-4 pt-2 text-xs text-destructive">
            {state.fields.accept}
          </p>
        )}
      </div>
      <Button type="submit" size="lg" disabled={pending} aria-busy={pending} className="h-14 w-full rounded-xl text-base">
        {words.get}
      </Button>
    </form>
  );
}
