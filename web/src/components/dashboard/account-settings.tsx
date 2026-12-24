"use client";

import { useActionState, useEffect, useId, useRef } from "react";

import { changePassword, deleteAccount, updateProfile } from "@/app/dashboard/account/actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { FormActions, TextRow } from "@/components/forms/rows";
import { FormMessage } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { FieldRow, List, ListGroup, ListItem, ListNote, ListRow, RowTextarea } from "@/components/ui/list";
import { Switch } from "@/components/ui/switch";
import type { FormState } from "@/lib/forms";

const empty: FormState = {};

type Props = {
  account: { name: string; email: string; bio: string; isPrivate: boolean };
  since: string;
  role: string;
};

export function AccountSettings({ account, since, role }: Props) {
  return (
    <div className="flex max-w-180 flex-col gap-11">
      <Profile account={account} />
      <ListGroup title="Account">
        <List>
          <ListRow title="Email" value={account.email} />
          <ListRow title={role} value={`Since ${since}`} />
        </List>
      </ListGroup>
      <Password />
      <ListGroup>
        <List>
          <ListItem>
            <ConfirmButton
              row
              title="Delete your account"
              description="Your account and every brand you own are deleted for everyone. This cannot be undone"
              confirm="Delete account"
              action={deleteAccount}
            >
              Delete account
            </ConfirmButton>
          </ListItem>
        </List>
        <ListNote>Brands you own are deleted with it, along with their files</ListNote>
      </ListGroup>
    </div>
  );
}

function Profile({ account }: Pick<Props, "account">) {
  const id = useId();
  const [state, save, saving] = useActionState(updateProfile, empty);
  const error = state.fields?.bio;
  return (
    <ListGroup title="Profile">
      <form action={save} noValidate>
        <FormMessage className="px-4 pb-3">{state.message}</FormMessage>
        <List>
          <TextRow
            name="name"
            label="Name"
            autoComplete="name"
            required
            maxLength={100}
            defaultValue={state.values?.name ?? account.name}
            error={state.fields?.name}
          />
          <FieldRow label="Bio" htmlFor={id} error={error}>
            <RowTextarea
              id={id}
              name="bio"
              maxLength={500}
              placeholder="A few words about you"
              defaultValue={state.values?.bio ?? account.bio}
              aria-invalid={error ? true : undefined}
              aria-describedby={error ? `${id}-error` : `${id}-note`}
            />
          </FieldRow>
          <ListItem>
            <label htmlFor={`${id}-private`} className="flex min-h-13 items-center gap-4 px-4 py-2.5">
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="text-sm">Private profile</span>
                <span className="text-xs text-pretty text-muted-foreground">Others see only your name</span>
              </span>
              <Switch id={`${id}-private`} name="is_private" defaultChecked={account.isPrivate} />
            </label>
          </ListItem>
        </List>
        <FormActions done={state.done} note={<span id={`${id}-note`}>The bio can have up to 500 characters</span>}>
          <Button type="submit" disabled={saving} aria-busy={saving}>
            Save profile
          </Button>
        </FormActions>
      </form>
    </ListGroup>
  );
}

function Password() {
  const [state, save, saving] = useActionState(changePassword, empty);
  const form = useRef<HTMLFormElement>(null);

  useEffect(() => {
    if (state.done) form.current?.reset();
  }, [state.done]);

  return (
    <ListGroup title="Password">
      <form ref={form} action={save} noValidate>
        <FormMessage className="px-4 pb-3">{state.message}</FormMessage>
        <List>
          <TextRow
            name="current_password"
            label="Current password"
            type="password"
            autoComplete="current-password"
            required
            error={state.fields?.current_password}
          />
          <TextRow
            name="new_password"
            label="New password"
            type="password"
            autoComplete="new-password"
            required
            minLength={8}
            placeholder="At least 8 characters"
            error={state.fields?.new_password}
          />
        </List>
        <FormActions done={state.done} note="Changing it signs you out on every other device">
          <Button type="submit" variant="outline" disabled={saving} aria-busy={saving}>
            Change password
          </Button>
        </FormActions>
      </form>
    </ListGroup>
  );
}
