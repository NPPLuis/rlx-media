"use client";

import { useState } from "react";

import { cn } from "@/lib/utils";

/** The box of a small control in a panel: gray, without an outline. */
export const quietBox =
  "h-8 rounded-md bg-muted text-xs outline-offset-0 focus-within:outline-2 focus-within:outline-ring pointer-coarse:h-11 pointer-coarse:text-sm";

/** A choice in a panel, as quiet as the numbers next to it. */
export const quietSelect = "w-full rounded-md bg-muted px-2.5 inset-ring-0 data-[size=sm]:h-8 pointer-coarse:data-[size=sm]:h-11";

/** A number with its name in front of it. It applies on Enter or when it loses the focus. */
export function NumberField({
  label,
  name,
  value,
  onCommit,
  min,
  max,
  step = 1,
  suffix,
  disabled,
  className,
}: {
  label: string;
  /** The whole name for screen readers, where the label is a letter. */
  name?: string;
  value: number;
  onCommit: (value: number) => void;
  min?: number;
  max?: number;
  step?: number;
  suffix?: string;
  disabled?: boolean;
  className?: string;
}) {
  const shown = String(Math.round(value * 100) / 100);
  const [draft, setDraft] = useState<string | null>(null);
  const apply = () => {
    if (draft === null) return;
    const n = Number(draft);
    setDraft(null);
    if (draft.trim() === "" || !Number.isFinite(n)) return;
    onCommit(Math.min(max ?? Infinity, Math.max(min ?? -Infinity, n)));
  };
  return (
    <label className={cn(quietBox, "flex min-w-0 items-center gap-1.5 px-2.5 has-disabled:opacity-50", className)}>
      <span className="shrink-0 text-muted-foreground">{label}</span>
      <input
        type="number"
        inputMode="decimal"
        value={draft ?? shown}
        step={step}
        min={min}
        max={max}
        disabled={disabled}
        aria-label={name}
        onChange={(e) => setDraft(e.target.value)}
        onBlur={apply}
        onKeyDown={(e) => {
          if (e.key === "Enter") apply();
          if (e.key === "Escape") setDraft(null);
          e.stopPropagation();
        }}
        className="w-full min-w-0 [appearance:textfield] bg-transparent text-right tabular-nums outline-none [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
      />
      {suffix && <span className="shrink-0 text-muted-foreground">{suffix}</span>}
    </label>
  );
}
