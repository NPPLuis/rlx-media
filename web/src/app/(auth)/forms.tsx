"use client";

import { useActionState } from "react";

import { FormMessage, TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { FieldGroup } from "@/components/ui/field";

import { register, signIn, type FormState } from "./actions";

const empty: FormState = {};

export function SignInForm() {
  const [state, action, pending] = useActionState(signIn, empty);
  return (
    <form action={action} noValidate>
      <FieldGroup>
        <FormMessage>{state.message}</FormMessage>
        <TextField
          className="h-11"
          name="email"
          label="Email"
          type="email"
          autoComplete="email"
          required
          defaultValue={state.values?.email}
          error={state.fields?.email}
        />
        <TextField
          className="h-11"
          name="password"
          label="Password"
          type="password"
          autoComplete="current-password"
          required
          error={state.fields?.password}
        />
        <Button type="submit" size="lg" disabled={pending} aria-busy={pending} className="w-full">
          Sign in
        </Button>
      </FieldGroup>
    </form>
  );
}

export function RegisterForm() {
  const [state, action, pending] = useActionState(register, empty);
  return (
    <form action={action} noValidate>
      <FieldGroup>
        <FormMessage>{state.message}</FormMessage>
        <TextField
          className="h-11"
          name="name"
          label="Name"
          autoComplete="name"
          required
          maxLength={100}
          defaultValue={state.values?.name}
          error={state.fields?.name}
        />
        <TextField
          className="h-11"
          name="email"
          label="Email"
          type="email"
          autoComplete="email"
          required
          defaultValue={state.values?.email}
          error={state.fields?.email}
        />
        <TextField
          className="h-11"
          name="password"
          label="Password"
          type="password"
          autoComplete="new-password"
          required
          minLength={8}
          hint="At least 8 characters"
          error={state.fields?.password}
        />
        <Button type="submit" size="lg" disabled={pending} aria-busy={pending} className="w-full">
          Create account
        </Button>
      </FieldGroup>
    </form>
  );
}
