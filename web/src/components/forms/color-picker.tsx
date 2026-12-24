"use client";

import { useState } from "react";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { BrandColor } from "@/lib/brands/api";
import { cn } from "@/lib/utils";

const HEX = /^#[0-9a-fA-F]{6}$/;

/** None, the brand's colors and any hex code. */
export function ColorPicker({
  label,
  value,
  colors,
  allowNone,
  onChange,
}: {
  label: string;
  value: string | null;
  colors: BrandColor[];
  allowNone: boolean;
  onChange: (color: string | null) => void;
}) {
  const [draft, setDraft] = useState<string | null>(null);
  const shown = draft ?? (value ?? "").toUpperCase();
  const apply = () => {
    if (draft === null) return;
    const hex = draft.startsWith("#") ? draft : `#${draft}`;
    setDraft(null);
    if (HEX.test(hex)) onChange(hex.toLowerCase());
  };
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <input
          type="color"
          aria-label={`${label} color`}
          value={value ?? "#000000"}
          onChange={(e) => onChange(e.target.value)}
          className="size-7 shrink-0 cursor-pointer rounded-md border border-input bg-transparent p-0.5"
        />
        <Input
          aria-label={`${label} hex code`}
          value={value === null && draft === null ? "" : shown}
          placeholder={value === null ? "None" : "#000000"}
          maxLength={7}
          onChange={(e) => setDraft(e.target.value)}
          onBlur={apply}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              // Takes the color; it must not send a form the picker is part of.
              e.preventDefault();
              apply();
            }
            e.stopPropagation();
          }}
          className="h-7 px-2 font-mono text-xs uppercase"
        />
        {allowNone && (
          <Button
            type="button"
            variant="ghost"
            size="xs"
            aria-pressed={value === null}
            onClick={() => onChange(null)}
            className={cn(value === null && "bg-muted")}
          >
            None
          </Button>
        )}
      </div>
      {colors.length > 0 && (
        <ul className="flex flex-wrap gap-1.5" aria-label={`Brand colors for ${label.toLowerCase()}`}>
          {colors.map((c) => (
            <li key={`${c.name}-${c.hex}`}>
              <button
                type="button"
                title={`${c.name} ${c.hex.toUpperCase()}`}
                aria-label={`${c.name}, ${c.hex.toUpperCase()}`}
                aria-pressed={value?.toLowerCase() === c.hex.toLowerCase()}
                onClick={() => onChange(c.hex.toLowerCase())}
                className={cn(
                  "size-6 rounded-md ring-1 ring-foreground/15 ring-inset outline-none focus-visible:ring-3 focus-visible:ring-ring/50",
                  value?.toLowerCase() === c.hex.toLowerCase() && "ring-2 ring-foreground ring-offset-1 ring-offset-background",
                )}
                style={{ backgroundColor: c.hex }}
              />
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
