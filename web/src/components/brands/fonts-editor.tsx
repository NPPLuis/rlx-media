"use client";

import { useRef, useState, useTransition } from "react";
import { PlusIcon, XIcon } from "@/components/icons";

import { saveFonts, uploadFont, type FontsState } from "@/app/dashboard/brands/actions";
import { PageSection } from "@/components/brands/page-section";
import { useBrandFonts } from "@/components/fonts/use-brand-fonts";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { FONT_EXTENSIONS, MAX_FONTS, MAX_FONT_NAME, fontFamilies, fontKey, fontWeights, guessFont, isFontFile, type BrandFont } from "@/lib/brands/fonts";

type Row = BrandFont & { key: number };

let nextKey = 0;
const withKeys = (fonts: BrandFont[]): Row[] => fonts.map((f) => ({ ...f, key: nextKey++ }));

const weightItems = fontWeights.map((w) => ({ value: String(w.value), label: w.label }));
const weightLabel = (weight: number) => (weight === 0 ? "Variable" : (fontWeights.find((w) => w.value === weight)?.label.split(",")[0] ?? String(weight)));

/** The brand's fonts drawn in themselves for everyone; editable rows for members who may change the brand. */
export function FontsEditor({ brandId, fonts, editable }: { brandId: string; fonts: BrandFont[]; editable: boolean }) {
  const [editing, setEditing] = useState(false);
  const [rows, setRows] = useState<Row[]>(() => withKeys(fonts));
  const [state, setState] = useState<FontsState>({});
  const [uploading, setUploading] = useState(false);
  const [pending, start] = useTransition();
  const picker = useRef<HTMLInputElement>(null);
  useBrandFonts(brandId, fonts);

  if (!editing) {
    const families = fontFamilies(fonts);
    return (
      <PageSection
        title="Fonts"
        action={
          editable && (
            <Button
              variant="outline"
              onClick={() => {
                setRows(withKeys(fonts));
                setState({});
                setEditing(true);
              }}
            >
              Edit fonts
            </Button>
          )
        }
      >
        {families.length === 0 ? (
          <p className="max-w-prose text-sm text-pretty text-muted-foreground">
            No fonts yet{editable ? ". Upload the brand's TTF, OTF, WOFF or WOFF2 files and the Design app offers them for text" : ""}
          </p>
        ) : (
          <ul className="flex flex-col gap-6">
            {families.map((family) => (
              <li key={family.name} className="flex min-w-0 flex-col gap-1">
                <span
                  className="truncate text-4xl"
                  style={{ fontFamily: `"${fontKey(family.name)}", var(--font-sans)`, fontWeight: family.faces[0].weight || 400 }}
                >
                  {family.name}
                </span>
                <span className="text-xs text-muted-foreground">{family.faces.map((f) => weightLabel(f.weight)).join(", ")}</span>
              </li>
            ))}
          </ul>
        )}
      </PageSection>
    );
  }

  const update = (key: number, patch: Partial<Row>) => setRows((current) => current.map((r) => (r.key === key ? { ...r, ...patch } : r)));

  const upload = async (files: File[]) => {
    setUploading(true);
    setState({});
    const problems: string[] = [];
    let room = MAX_FONTS - rows.length;
    for (const file of files) {
      if (room <= 0) {
        problems.push(`A brand can have at most ${MAX_FONTS} font files`);
        break;
      }
      if (!isFontFile(file)) {
        problems.push(`${file.name} is not a TTF, OTF, WOFF or WOFF2 file`);
        continue;
      }
      const form = new FormData();
      form.set("file", file);
      const result = await uploadFont(brandId, form);
      if (!result.file) {
        problems.push(result.message ?? `${file.name} could not be uploaded`);
        continue;
      }
      const uploaded = result.file;
      const guess = guessFont(uploaded.name);
      setRows((current) => [
        ...current,
        { key: nextKey++, name: guess.name, weight: guess.weight, resource_id: uploaded.id, file_name: uploaded.name, content_type: uploaded.content_type },
      ]);
      room -= 1;
    }
    setUploading(false);
    if (problems.length > 0) setState({ message: problems.join(". ") });
  };

  return (
    <PageSection title="Fonts">
      <form
        className="flex flex-col gap-5"
        onSubmit={(event) => {
          event.preventDefault();
          start(async () => {
            const result = await saveFonts(
              brandId,
              rows.map(({ name, weight, resource_id }) => ({ name, weight, resource_id })),
            );
            setState(result);
            if (result.done) setEditing(false);
          });
        }}
      >
        {rows.length === 0 && <p className="text-sm text-muted-foreground">No fonts. Upload a font file below</p>}
        <ul className="surface flex flex-col gap-3 p-4 empty:hidden">
          {rows.map((row, i) => {
            const error = state.errors?.[i];
            return (
              <li key={row.key} className="flex flex-col gap-1">
                <div className="flex flex-wrap items-center gap-2 sm:flex-nowrap">
                  <Input
                    aria-label={`Family name of font file ${i + 1}`}
                    placeholder="Family name"
                    maxLength={MAX_FONT_NAME}
                    value={row.name}
                    aria-invalid={!!error || undefined}
                    aria-describedby={error ? `font-error-${row.key}` : `font-file-${row.key}`}
                    onChange={(e) => update(row.key, { name: e.target.value })}
                    className="min-w-0 flex-1 basis-full sm:basis-40"
                  />
                  <Select items={weightItems} value={String(row.weight)} onValueChange={(v) => v && update(row.key, { weight: Number(v) })}>
                    <SelectTrigger aria-label={`Weight of font file ${i + 1}`} className="min-w-0 flex-1 sm:w-52 sm:flex-none">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      {weightItems.map((w) => (
                        <SelectItem key={w.value} value={w.value}>
                          {w.label}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    aria-label={`Remove font file ${i + 1}`}
                    onClick={() => setRows((current) => current.filter((r) => r.key !== row.key))}
                  >
                    <XIcon />
                  </Button>
                </div>
                <p id={`font-file-${row.key}`} className="truncate text-xs text-muted-foreground">
                  {row.file_name}
                </p>
                {error && (
                  <p id={`font-error-${row.key}`} className="text-sm text-destructive">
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
        <p className="text-xs text-muted-foreground">Uploaded files also go to the brand&apos;s files. Removing a font here keeps its file there</p>
        <input
          ref={picker}
          type="file"
          multiple
          accept={FONT_EXTENSIONS.join(",")}
          className="sr-only"
          tabIndex={-1}
          aria-hidden="true"
          onChange={(e) => {
            const files = [...(e.target.files ?? [])];
            e.target.value = "";
            if (files.length > 0) void upload(files);
          }}
        />
        <div className="flex flex-wrap gap-2">
          <Button
            type="button"
            variant="outline"
            disabled={uploading || rows.length >= MAX_FONTS}
            aria-busy={uploading}
            onClick={() => picker.current?.click()}
          >
            <PlusIcon data-icon="inline-start" />
            {uploading ? "Uploading" : "Upload font files"}
          </Button>
          <div className="flex-1" />
          <Button type="button" variant="ghost" onClick={() => setEditing(false)}>
            Cancel
          </Button>
          <Button type="submit" disabled={pending || uploading} aria-busy={pending}>
            Save fonts
          </Button>
        </div>
      </form>
    </PageSection>
  );
}
