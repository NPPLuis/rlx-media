"use client";

import { useState, useTransition } from "react";

import { changeCollaboratorRole } from "@/app/dashboard/brands/actions";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

const roles = [
  { value: "editor", label: "Editor" },
  { value: "viewer", label: "Viewer" },
];

export function CollaboratorRole({ brandId, userId, name, role }: { brandId: string; userId: string; name: string; role: string }) {
  const [value, setValue] = useState(role);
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
            const result = await changeCollaboratorRole(brandId, userId, next);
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
      {message && <p className="text-xs text-destructive">{message}</p>}
    </div>
  );
}
