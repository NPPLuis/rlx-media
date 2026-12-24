"use client";

import { useState, useTransition } from "react";
import { PlusIcon, XIcon } from "@/components/icons";

import { saveColors, type ColorsState } from "@/app/dashboard/brands/actions";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { HEX_COLOR, MAX_COLORS, type BrandColor } from "@/lib/brands/api";

type Row = BrandColor & { key: number };

let nextKey = 0;
const withKeys = (colors: BrandColor[]): Row[] => colors.map((c) => ({ ...c, key: nextKey++ }));

/** Swatches for everyone; editable rows for members who may change the brand. */
export function ColorsEditor({ brandId, colors, editable }: { brandId: string; colors: BrandColor[]; editable: boolean }) {
  const [editing, setEditing] = useState(false);
  const [rows, setRows] = useState<Row[]>(() => withKeys(colors));
  const [state, setState] = useState<ColorsState>({});
  const [pending, start] = useTransition();

  if (!editing) {
    return (
      <div className="flex flex-col gap-6">
        {colors.length === 0 ? (
          <p className="text-sm text-muted-foreground">No colors yet</p>
        ) : (
          <ul className="grid grid-cols-2 gap-6 sm:grid-cols-4">
            {colors.map((color, i) => (
              <li key={`${color.hex}-${i}`} className="flex flex-col gap-2">
                <span
                  aria-hidden="true"
                  className="h-20 w-full rounded-xl ring-1 ring-foreground/10 ring-inset"
                  style={{ backgroundColor: color.hex }}
                />
                <span className="truncate text-sm">{color.name}</span>
                <span className="-mt-1 font-mono text-xs text-muted-foreground uppercase">{color.hex}</span>
              </li>
            ))}
          </ul>
        )}
        {editable && (
          <div>
            <Button
              variant="outline"
              onClick={() => {
                setRows(withKeys(colors));
                setState({});
                setEditing(true);
              }}
            >
              Edit colors
            </Button>
          </div>
        )}
      </div>
    );
  }

  const update = (key: number, patch: Partial<BrandColor>) =>
    setRows((current) => current.map((r) => (r.key === key ? { ...r, ...patch } : r)));

  return (
    <form
      className="flex flex-col gap-4"
      onSubmit={(event) => {
        event.preventDefault();
        start(async () => {
          const result = await saveColors(
            brandId,
            rows.map(({ name, hex }) => ({ name, hex })),
          );
          setState(result);
          if (result.done) setEditing(false);
        });
      }}
    >
      {rows.length === 0 && <p className="text-sm text-muted-foreground">No colors. Add one below</p>}
      <ul className="flex flex-col gap-3">
        {rows.map((row, i) => {
          const error = state.errors?.[i];
          const valid = HEX_COLOR.test(row.hex);
          // One message per row, so mark only the input it is about.
          const name = row.name.trim();
          const badName = !!error && (!name || name.length > 40);
          const badHex = !!error && !badName && !HEX_COLOR.test(row.hex.trim().toLowerCase());
          return (
            <li key={row.key} className="flex flex-col gap-1">
              <div className="flex items-center gap-2">
                <input
                  type="color"
                  aria-label={`Pick color ${i + 1}`}
                  value={valid ? row.hex : "#000000"}
                  onChange={(e) => update(row.key, { hex: e.target.value })}
                  className="size-8 shrink-0 cursor-pointer rounded-lg border border-input bg-transparent p-0.5"
                />
                <Input
                  aria-label={`Name of color ${i + 1}`}
                  placeholder="Name"
                  maxLength={40}
                  value={row.name}
                  aria-invalid={badName || undefined}
                  aria-describedby={badName ? `color-error-${row.key}` : undefined}
                  onChange={(e) => update(row.key, { name: e.target.value })}
                />
                <Input
                  aria-label={`Hex code of color ${i + 1}`}
                  placeholder="#000000"
                  maxLength={7}
                  value={row.hex}
                  aria-invalid={badHex || undefined}
                  aria-describedby={badHex ? `color-error-${row.key}` : undefined}
                  onChange={(e) => update(row.key, { hex: e.target.value })}
                  className="w-28 shrink-0 font-mono"
                />
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  aria-label={`Remove color ${i + 1}`}
                  onClick={() => setRows((current) => current.filter((r) => r.key !== row.key))}
                >
                  <XIcon />
                </Button>
              </div>
              {error && (
                <p id={`color-error-${row.key}`} className="text-sm text-destructive">
                  {error}
                </p>
              )}
            </li>
          );
        })}
      </ul>
      {state.message && (
        <p role="alert" className="text-sm text-destructive">
          {state.message}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <Button
          type="button"
          variant="outline"
          disabled={rows.length >= MAX_COLORS}
          onClick={() => setRows((current) => [...current, { name: "", hex: "#000000", key: nextKey++ }])}
        >
          <PlusIcon data-icon="inline-start" />
          Add color
        </Button>
        <div className="flex-1" />
        <Button type="button" variant="ghost" onClick={() => setEditing(false)}>
          Cancel
        </Button>
        <Button type="submit" disabled={pending} aria-busy={pending}>
          Save colors
        </Button>
      </div>
    </form>
  );
}
