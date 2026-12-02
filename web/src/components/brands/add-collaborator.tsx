"use client";

import { useActionState, useEffect, useRef, useState } from "react";

import { addCollaborator } from "@/app/dashboard/brands/actions";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { FormState } from "@/lib/forms";

const empty: FormState = {};
const roles = [
  { value: "editor", label: "Editor" },
  { value: "viewer", label: "Viewer" },
];

export function AddCollaborator({ brandId }: { brandId: string }) {
  const [state, action, pending] = useActionState(addCollaborator.bind(null, brandId), empty);
  const [role, setRole] = useState("editor");
  const form = useRef<HTMLFormElement>(null);

  useEffect(() => {
    if (state.done) form.current?.reset();
  }, [state.done]);

  const error = state.fields?.email ?? state.fields?.role ?? state.message;
  return (
    <form ref={form} action={action} noValidate>
      <Field data-invalid={error ? true : undefined}>
        <FieldLabel htmlFor="collaborator-email">Invite by email</FieldLabel>
        <div className="flex flex-col gap-2 sm:flex-row">
          <Input
            id="collaborator-email"
            name="email"
            type="email"
            autoComplete="off"
            placeholder="name@example.com"
            required
            defaultValue={state.done ? "" : state.values?.email}
            aria-invalid={error ? true : undefined}
            aria-describedby={error ? "collaborator-error" : undefined}
          />
          <input type="hidden" name="role" value={role} />
          <Select items={roles} value={role} onValueChange={(value) => value && setRole(value)}>
            <SelectTrigger aria-label="Role" className="w-full sm:w-32">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {roles.map((r) => (
                <SelectItem key={r.value} value={r.value}>
                  {r.label}
                </SelectItem>
              ))}
            </SelectContent>
          </Select>
          <Button type="submit" disabled={pending} aria-busy={pending}>
            Invite
          </Button>
        </div>
        {error && <FieldError id="collaborator-error">{error}</FieldError>}
      </Field>
    </form>
  );
}
