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
  // From the field itself: Enter can come before the last letter is in the state.
  const apply = (typed: string) => {
    const hex = `#${typed.trim().replace(/^#/, "")}`.toLowerCase();
    setDraft(null);
    if (HEX.test(hex) && hex !== value?.toLowerCase()) onChange(hex);
  };
  return (
    <div className="flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <input
          type="color"
          aria-label={`${label} color`}
          value={value ?? "#000000"}
          onChange={(e) => onChange(e.target.value)}
          className="color-well size-8"
        />
        <Input
          aria-label={`${label} hex code`}
          value={value === null && draft === null ? "" : shown}
          placeholder={value === null ? "None" : "#000000"}
          onChange={(e) => setDraft(e.target.value)}
          onBlur={(e) => apply(e.currentTarget.value)}
          onKeyDown={(e) => {
            if (e.key === "Enter") {
              // Takes the color; it must not send a form the picker is part of.
              e.preventDefault();
              apply(e.currentTarget.value);
            }
            e.stopPropagation();
          }}
          className="h-8 rounded-md bg-muted px-2.5 text-xs uppercase tabular-nums inset-ring-0 pointer-coarse:h-11"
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
        <ul className="-ml-1 flex flex-wrap gap-1" aria-label={`Brand colors for ${label.toLowerCase()}`}>
          {colors.map((c) => (
            <li key={`${c.name}-${c.hex}`}>
              <button
                type="button"
                title={`${c.name} ${c.hex.toUpperCase()}`}
                aria-label={`${c.name}, ${c.hex.toUpperCase()}`}
                aria-pressed={value?.toLowerCase() === c.hex.toLowerCase()}
                onClick={() => onChange(c.hex.toLowerCase())}
                className={cn("block size-8 rounded-full p-1 pointer-coarse:size-11", value?.toLowerCase() === c.hex.toLowerCase() && "inset-ring-2 inset-ring-primary")}
              >
                <span className="block size-full rounded-full inset-ring inset-ring-border" style={{ backgroundColor: c.hex }} />
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
