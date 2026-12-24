"use client";

import { useId, useRef, useState, type ReactNode } from "react";
import { ImageIcon, TriangleAlertIcon, UploadIcon } from "lucide-react";

import { imageUrl } from "@/components/design/editor/node-view";
import { ImagePicker } from "@/components/design/editor/image-picker";
import { ColorPicker } from "@/components/forms/color-picker";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel, FieldTitle } from "@/components/ui/field";
import type { BrandColor } from "@/lib/brands/api";
import type { PictureKind } from "@/lib/loyalty/card";
import type { ContrastCheck } from "@/lib/loyalty/contrast";
import { cn } from "@/lib/utils";

import { BlobImage } from "./blob-image";
import { PICTURE_TYPES, readPicture, type Picture } from "./pictures";

/** A choice between a few things, as a row of buttons. */
export function Choice<T extends string>({
  id,
  label,
  value,
  options,
  hint,
  error,
  onChange,
}: {
  id?: string;
  label: string;
  value: T;
  options: { value: T; label: string; icon?: ReactNode }[];
  hint?: string;
  error?: string;
  onChange: (value: T) => void;
}) {
  const own = useId();
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldTitle id={`${own}-label`}>{label}</FieldTitle>
      <div role="group" aria-labelledby={`${own}-label`} className="flex flex-wrap gap-1">
        {options.map((option, i) => (
          <Button
            key={option.value}
            id={i === 0 ? id : undefined}
            type="button"
            variant={option.value === value ? "secondary" : "ghost"}
            aria-pressed={option.value === value}
            aria-label={option.icon ? option.label : undefined}
            title={option.icon ? option.label : undefined}
            size={option.icon ? "icon" : "default"}
            onClick={() => onChange(option.value)}
          >
            {option.icon ?? option.label}
          </Button>
        ))}
      </div>
      {error ? <FieldError>{error}</FieldError> : hint && <FieldDescription>{hint}</FieldDescription>}
    </Field>
  );
}

/** A number picked by sliding, with its value written next to the label. */
export function Slider({
  label,
  value,
  min,
  max,
  step = 1,
  shown,
  onChange,
}: {
  label: string;
  value: number;
  min: number;
  max: number;
  step?: number;
  /** How the value reads, such as "5 of 8". */
  shown: string;
  onChange: (value: number) => void;
}) {
  const id = useId();
  return (
    <Field>
      <div className="flex items-baseline justify-between gap-4">
        <FieldLabel htmlFor={id}>{label}</FieldLabel>
        <span className="text-sm text-muted-foreground tabular-nums">{shown}</span>
      </div>
      <input
        id={id}
        type="range"
        min={min}
        max={max}
        step={step}
        value={value}
        aria-valuetext={shown}
        onChange={(e) => onChange(e.target.valueAsNumber)}
        className="h-6 w-full cursor-pointer rounded-md accent-primary outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
      />
    </Field>
  );
}

/** One of the card's colors, with a word when it is hard to see and a color that is not. */
export function ColorField({
  id,
  label,
  value,
  colors,
  hint,
  error,
  check,
  least,
  onChange,
}: {
  id: string;
  label: string;
  value: string;
  colors: BrandColor[];
  hint?: string;
  error?: string;
  /** Left out for a color that nothing has to stand out from. */
  check?: ContrastCheck;
  least?: number;
  onChange: (color: string) => void;
}) {
  return (
    <Field id={id} data-invalid={error ? true : undefined}>
      <FieldTitle>{label}</FieldTitle>
      <ColorPicker label={label} value={value} colors={colors} allowNone={false} onChange={(color) => color && onChange(color)} />
      {error && <FieldError>{error}</FieldError>}
      {hint && <FieldDescription>{hint}</FieldDescription>}
      {/* Always there, so screen readers hear a warning when it appears. */}
      <div role="status" className="empty:hidden">
        {check && !check.enough && (
          <div className="flex flex-wrap items-center gap-x-3 gap-y-2 text-sm">
            <span className="flex items-center gap-1.5">
              <TriangleAlertIcon aria-hidden="true" className="size-4 shrink-0" />
              Hard to see. The contrast is {check.ratio} to 1, and {least} is enough
            </span>
            {check.suggestion ? (
              <Button type="button" variant="outline" size="sm" onClick={() => onChange(check.suggestion!)}>
                <span
                  aria-hidden="true"
                  className="size-3.5 rounded-sm ring-1 ring-foreground/15 ring-inset"
                  style={{ backgroundColor: check.suggestion }}
                />
                Use {check.suggestion.toUpperCase()}
              </Button>
            ) : (
              <span className="text-muted-foreground">No color stands out from this picture. A stronger overlay helps</span>
            )}
          </div>
        )}
      </div>
    </Field>
  );
}

/** A picture for the card, from the device or the brand's files. It is made into a PNG as soon as it is picked. */
export function PictureField({
  id,
  brandId,
  kind,
  label,
  picture,
  behind,
  hint,
  error,
  onPick,
  children,
}: {
  id: string;
  brandId: string;
  kind: PictureKind;
  label: string;
  picture: Picture | null;
  /** What a cut-out sits on, on the card. */
  behind?: string;
  hint?: string;
  error?: string;
  onPick: (picture: Picture) => void;
  /** More to do with the picture, such as going back to the brand's logo. */
  children?: ReactNode;
}) {
  const input = useRef<HTMLInputElement>(null);
  const [library, setLibrary] = useState(false);
  const [working, setWorking] = useState(false);
  const [problem, setProblem] = useState<string>();

  const use = async (load: () => Promise<Blob>, name: string) => {
    setWorking(true);
    setProblem(undefined);
    try {
      onPick(await readPicture(await load(), kind));
    } catch {
      setProblem(`${name} could not be read as a picture. Use a PNG, JPEG, WebP or SVG file`);
    } finally {
      setWorking(false);
    }
  };

  const message = problem ?? error;
  return (
    <Field data-invalid={message ? true : undefined}>
      <FieldTitle>{label}</FieldTitle>
      <div className="flex items-center gap-4">
        <span
          className="flex size-16 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted"
          style={{ backgroundColor: picture && picture.cutout.length > 0 ? behind : undefined }}
        >
          {picture ? (
            <BlobImage blob={picture.png} className={kind === "background" ? "size-full object-cover" : cn("size-full object-contain", picture.cutout.length > 0 && "p-2")} />
          ) : (
            <ImageIcon aria-hidden="true" className="size-5 text-muted-foreground" />
          )}
        </span>
        <div className="flex flex-wrap gap-2">
          <Button id={id} type="button" variant="outline" disabled={working} aria-busy={working} onClick={() => input.current?.click()}>
            <UploadIcon data-icon="inline-start" />
            {working ? "Reading" : "Upload"}
          </Button>
          <Button type="button" variant="outline" disabled={working} onClick={() => setLibrary(true)}>
            Brand&apos;s files
          </Button>
          {children}
          <input
            ref={input}
            type="file"
            accept={PICTURE_TYPES.join(",")}
            className="sr-only"
            tabIndex={-1}
            aria-hidden="true"
            onChange={(e) => {
              const file = e.target.files?.[0];
              e.target.value = "";
              if (file) void use(async () => file, file.name);
            }}
          />
        </div>
      </div>
      {message ? <FieldError>{message}</FieldError> : hint && <FieldDescription>{hint}</FieldDescription>}
      <ImagePicker
        brandId={brandId}
        open={library}
        onOpenChange={setLibrary}
        title="Choose a picture"
        onPick={(image) =>
          void use(async () => {
            const response = await fetch(imageUrl(brandId, image.id));
            if (!response.ok) throw new Error(`The file answered ${response.status}`);
            return response.blob();
          }, image.name)
        }
      />
    </Field>
  );
}
