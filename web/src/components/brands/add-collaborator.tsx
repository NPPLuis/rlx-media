"use client";

import { useActionState, useEffect, useRef, useState } from "react";

import { addCollaborator } from "@/app/dashboard/brands/actions";
import { Button } from "@/components/ui/button";
import { List, ListGroup, ListItem, RowInput, rowFocus } from "@/components/ui/list";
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
    <ListGroup title="Invite someone">
      <form ref={form} action={action} noValidate>
        <List>
          <ListItem className={rowFocus}>
            <div className="flex flex-wrap items-center justify-end gap-x-2 gap-y-1 py-2 pr-2 pl-4">
              <RowInput
                id="collaborator-email"
                name="email"
                type="email"
                autoComplete="off"
                placeholder="name@example.com"
                aria-label="Email of the person to invite"
                required
                defaultValue={state.done ? "" : state.values?.email}
                aria-invalid={error ? true : undefined}
                aria-describedby={error ? "collaborator-error" : undefined}
                className="flex-1 basis-56"
              />
              <input type="hidden" name="role" value={role} />
              <Select items={roles} value={role} onValueChange={(value) => value && setRole(value)}>
                <SelectTrigger plain aria-label="Role">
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
          </ListItem>
        </List>
        {error && (
          <p id="collaborator-error" role="alert" className="px-4 pt-2 text-xs text-destructive">
            {error}
          </p>
        )}
      </form>
    </ListGroup>
  );
}
