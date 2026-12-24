"use client";

import { useState, useTransition } from "react";
import { PlusIcon, XIcon } from "@/components/icons";

import { saveColors, type ColorsState } from "@/app/dashboard/brands/actions";
import { PageSection } from "@/components/brands/page-section";
import { Palette } from "@/components/brands/palette";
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
      <PageSection
        title="Colors"
        action={
          editable && (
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
          )
        }
      >
        {colors.length === 0 ? <p className="text-sm text-muted-foreground">No colors yet</p> : <Palette colors={colors} />}
      </PageSection>
    );
  }

  const update = (key: number, patch: Partial<BrandColor>) => setRows((current) => current.map((r) => (r.key === key ? { ...r, ...patch } : r)));

  return (
    <PageSection title="Colors">
      <form
        className="flex flex-col gap-5"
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
        <ul className="surface flex flex-col gap-3 p-4 empty:hidden">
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
                    className="color-well"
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
                    className="w-28 shrink-0 tabular-nums"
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
                  <p id={`color-error-${row.key}`} className="text-xs text-destructive">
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
    </PageSection>
  );
}
