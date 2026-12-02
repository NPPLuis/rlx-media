"use client";

import { useState } from "react";
import type { LucideIcon } from "lucide-react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

/** An icon button that stays pressed while its option is on. */
export function Toggle({ label, icon: Icon, pressed, onClick }: { label: string; icon: LucideIcon; pressed: boolean; onClick: () => void }) {
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      onClick={onClick}
      className={cn(pressed && "bg-muted text-foreground")}
    >
      <Icon />
    </Button>
  );
}

/** A number that is applied on Enter or when the field loses focus. */
export function NumberField({
  label,
  value,
  onCommit,
  min,
  max,
  step = 1,
  suffix,
}: {
  label: string;
  value: number;
  onCommit: (value: number) => void;
  min: number;
  max: number;
  step?: number;
  suffix: string;
}) {
  const [draft, setDraft] = useState<string | null>(null);
  const shown = String(Math.round(value * 100) / 100);
  const apply = () => {
    if (draft === null) return;
    const n = Number(draft);
    setDraft(null);
    if (draft.trim() === "" || !Number.isFinite(n)) return;
    onCommit(Math.min(max, Math.max(min, n)));
  };
  return (
    <label className="flex flex-col gap-1.5 text-xs text-muted-foreground">
      {label}
      <span className="relative">
        <Input
          type="number"
          inputMode="decimal"
          value={draft ?? shown}
          step={step}
          min={min}
          max={max}
          onChange={(e) => setDraft(e.target.value)}
          onBlur={apply}
          onKeyDown={(e) => {
            if (e.key === "Enter") apply();
            if (e.key === "Escape") setDraft(null);
          }}
          className="h-8 pr-7 tabular-nums"
        />
        <span className="pointer-events-none absolute top-1/2 right-2.5 -translate-y-1/2">{suffix}</span>
      </span>
    </label>
  );
}
