"use client";

import { useId } from "react";

import { cn } from "@/lib/utils";

export type Size = { id: string; name: string; width: number; height: number };

/** The choice that is not one of the offered sizes. */
export const CUSTOM = "custom";

/** Chooses the size of a design or a video by its shape. */
export function SizePicker({
  label,
  sizes,
  value,
  onChange,
  custom = false,
}: {
  label: string;
  sizes: Size[];
  value: string;
  onChange: (id: string) => void;
  /** Whether any other size can be typed too. */
  custom?: boolean;
}) {
  const name = useId();
  const choices = [...sizes.map((size) => ({ ...size, detail: `${size.width} × ${size.height}` })), ...(custom ? [{ id: CUSTOM, name: "Custom size", detail: "Any pixels", width: 0, height: 0 }] : [])];
  return (
    <fieldset>
      <legend className="pb-2 text-sm font-medium">{label}</legend>
      <div className="grid grid-cols-3 gap-2">
        {choices.map((choice) => (
          <label
            key={choice.id}
            className="flex min-w-0 cursor-pointer flex-col items-center gap-2 rounded-lg bg-muted px-1.5 pt-3 pb-2 text-center transition-colors hover:bg-secondary has-checked:bg-primary/10 has-checked:inset-ring-2 has-checked:inset-ring-primary has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-ring"
          >
            <input type="radio" name={name} value={choice.id} checked={choice.id === value} onChange={() => onChange(choice.id)} className="sr-only" />
            <span aria-hidden="true" className="flex size-10 items-center justify-center">
              <span
                className={cn("block rounded-[3px] inset-ring-[1.5px] inset-ring-foreground/70", choice.id === CUSTOM && "size-7 rounded-none border-[1.5px] border-dashed border-foreground/70 inset-ring-0")}
                style={
                  choice.id === CUSTOM
                    ? undefined
                    : { width: `${Math.min(1, choice.width / choice.height) * 40}px`, height: `${Math.min(1, choice.height / choice.width) * 40}px` }
                }
              />
            </span>
            <span className="flex w-full min-w-0 flex-col">
              <span className="truncate text-xs font-medium">{choice.name}</span>
              <span className="truncate text-xs text-muted-foreground tabular-nums">{choice.detail}</span>
            </span>
          </label>
        ))}
      </div>
    </fieldset>
  );
}
