"use client";

import { useState, useTransition } from "react";

import { setUserRole } from "@/app/dashboard/admin/actions";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { Role } from "@/lib/auth/api";
import { roles } from "@/lib/auth/admin";

/** Changes an account's role, and puts the old one back when the service refuses. */
export function UserRole({ userId, name, role }: { userId: string; name: string; role: Role }) {
  const [value, setValue] = useState<string>(role);
  const [message, setMessage] = useState<string>();
  const [pending, start] = useTransition();
  return (
    <div className="flex flex-col items-end gap-1">
      <Select
        items={roles}
        value={value}
        disabled={pending}
        onValueChange={(next) => {
          if (!next || next === value) return;
          const previous = value;
          setValue(next);
          start(async () => {
            const result = await setUserRole(userId, next);
            setMessage(result.message);
            if (result.message) setValue(previous);
          });
        }}
      >
        <SelectTrigger plain size="sm" aria-label={`Role of ${name}`} className="data-[size=sm]:text-sm">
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
      {message && (
        <p role="alert" className="max-w-48 text-right text-xs text-destructive">
          {message}
        </p>
      )}
    </div>
  );
}
