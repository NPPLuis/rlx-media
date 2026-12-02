"use client";

import { useActionState, useEffect, useRef, type ReactNode } from "react";

import { changePassword, deleteAccount, updateProfile } from "@/app/dashboard/account/actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { FormMessage, TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import type { FormState } from "@/lib/forms";

const empty: FormState = {};

function Row({ title, description, children }: { title: string; description: string; children: ReactNode }) {
  return (
    <div className="grid gap-4 py-8 sm:grid-cols-[220px_1fr] sm:gap-8">
      <div>
        <h2 className="text-sm font-medium">{title}</h2>
        <p className="mt-1 text-sm text-muted-foreground">{description}</p>
      </div>
      <div>{children}</div>
    </div>
  );
}

function Saved({ at }: { at?: number }) {
  return (
    <span aria-live="polite" className="text-sm text-muted-foreground">
      {at ? "Saved" : ""}
    </span>
  );
}

type Props = {
  account: { name: string; email: string; bio: string; isPrivate: boolean };
  since: string;
  role: string;
};

export function AccountSettings({ account, since, role }: Props) {
  const [profile, saveProfile, savingProfile] = useActionState(updateProfile, empty);
  const [password, savePassword, savingPassword] = useActionState(changePassword, empty);
  const passwordForm = useRef<HTMLFormElement>(null);

  useEffect(() => {
    if (password.done) passwordForm.current?.reset();
  }, [password.done]);

  return (
    <div>
      <Row title="Profile" description={`${role} since ${since}. Your email is ${account.email}`}>
        <form action={saveProfile} noValidate>
          <FieldGroup>
            <FormMessage>{profile.message}</FormMessage>
            <TextField
              name="name"
              label="Name"
              autoComplete="name"
              required
              maxLength={100}
              defaultValue={profile.values?.name ?? account.name}
              error={profile.fields?.name}
            />
            <Field data-invalid={profile.fields?.bio ? true : undefined}>
              <FieldLabel htmlFor="bio">Bio</FieldLabel>
              <Textarea
                id="bio"
                name="bio"
                maxLength={500}
                rows={4}
                defaultValue={profile.values?.bio ?? account.bio}
                aria-invalid={profile.fields?.bio ? true : undefined}
              />
              {profile.fields?.bio ? (
                <FieldError>{profile.fields.bio}</FieldError>
              ) : (
                <FieldDescription>Up to 500 characters</FieldDescription>
              )}
            </Field>
            <Field orientation="horizontal">
              <Switch id="is_private" name="is_private" defaultChecked={account.isPrivate} />
              <FieldLabel htmlFor="is_private" className="font-normal">
                Private profile, so others see only your name
              </FieldLabel>
            </Field>
            <div className="flex items-center gap-4">
              <Button type="submit" disabled={savingProfile} aria-busy={savingProfile}>
                Save profile
              </Button>
              <Saved at={profile.done} />
            </div>
          </FieldGroup>
        </form>
      </Row>
      <Separator />
      <Row title="Password" description="Changing it signs you out on every other device">
        <form ref={passwordForm} action={savePassword} noValidate>
          <FieldGroup>
            <FormMessage>{password.message}</FormMessage>
            <TextField
              name="current_password"
              label="Current password"
              type="password"
              autoComplete="current-password"
              required
              error={password.fields?.current_password}
            />
            <TextField
              name="new_password"
              label="New password"
              type="password"
              autoComplete="new-password"
              required
              minLength={8}
              hint="At least 8 characters"
              error={password.fields?.new_password}
            />
            <div className="flex items-center gap-4">
              <Button type="submit" variant="outline" disabled={savingPassword} aria-busy={savingPassword}>
                Change password
              </Button>
              <Saved at={password.done} />
            </div>
          </FieldGroup>
        </form>
      </Row>
      <Separator />
      <Row title="Delete account" description="Brands you own are deleted with it, along with their files">
        <ConfirmButton
          title="Delete your account"
          description="Your account and every brand you own are deleted for everyone. This cannot be undone"
          confirm="Delete account"
          action={deleteAccount}
        >
          Delete account
        </ConfirmButton>
      </Row>
    </div>
  );
}
