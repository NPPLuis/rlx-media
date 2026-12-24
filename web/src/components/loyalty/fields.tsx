"use client";

import { useId, useRef, useState, type CSSProperties, type ReactNode } from "react";

import { imageUrl } from "@/components/design/editor/node-view";
import { ImagePicker } from "@/components/design/editor/image-picker";
import { ColorPicker } from "@/components/forms/color-picker";
import { ChevronDownIcon, ImageIcon, TriangleAlertIcon, UploadIcon } from "@/components/icons";

import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel, FieldTitle } from "@/components/ui/field";
import type { BrandColor } from "@/lib/brands/api";
import type { PictureKind } from "@/lib/loyalty/card";
import type { ContrastCheck } from "@/lib/loyalty/contrast";
import { cn } from "@/lib/utils";

import { BlobImage } from "./blob-image";
import { PICTURE_TYPES, readPicture, type Picture } from "./pictures";

/** A choice between a few things, as a segmented control. The knob slides to what is pressed. */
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
  const chosen = options.findIndex((option) => option.value === value);
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldTitle id={`${own}-label`}>{label}</FieldTitle>
      <div
        role="group"
        aria-labelledby={`${own}-label`}
        className="relative isolate grid h-9 auto-cols-fr grid-flow-col rounded-lg bg-muted p-1 pointer-coarse:h-11"
      >
        {chosen >= 0 && (
          <span
            aria-hidden="true"
            className="absolute inset-y-1 left-1 -z-10 rounded-md bg-thumb shadow-[0_1px_3px_rgb(0_0_0/0.12)] transition-transform duration-280"
            style={{ width: `calc((100% - 8px) / ${options.length})`, transform: `translateX(${chosen * 100}%)` }}
          />
        )}
        {options.map((option, i) => (
          <button
            key={option.value}
            id={i === 0 ? id : undefined}
            type="button"
            aria-pressed={option.value === value}
            aria-label={option.icon ? option.label : undefined}
            title={option.icon ? option.label : undefined}
            onClick={() => onChange(option.value)}
            className="flex min-w-0 items-center justify-center rounded-md px-1.5 text-xs font-medium whitespace-nowrap"
          >
            {option.icon ?? <span className="truncate">{option.label}</span>}
          </button>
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
  // The knob's middle is at the end of the fill, and stays inside the track.
  const part = (value - min) / (max - min || 1);
  const fill = { "--fill": `calc(11px + ${part} * (100% - 22px))` } as CSSProperties;
  return (
    <Field className="gap-0.5">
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
        className="range pointer-coarse:h-11"
        style={fill}
      />
    </Field>
  );
}

/**
 * One of the card's colors on one line, which opens where it is pressed. A word
 * about a color that is hard to see, and one that is not, stay in sight.
 */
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
  const [open, setOpen] = useState(false);
  const panel = useId();
  const shownOpen = open || !!error;
  return (
    <Field data-invalid={error ? true : undefined} className="gap-0">
      <button
        id={id}
        type="button"
        aria-expanded={shownOpen}
        aria-controls={panel}
        onClick={() => setOpen(!open)}
        className="-mx-2 flex h-11 items-center gap-3 rounded-lg px-2 text-left text-sm transition-colors hover:bg-muted"
        style={{ width: "calc(100% + 16px)" }}
      >
        <span className="min-w-0 flex-1 truncate">{label}</span>
        <span className="text-xs text-muted-foreground tabular-nums">{value.toUpperCase()}</span>
        <span aria-hidden="true" className="size-6 rounded-full inset-ring inset-ring-border" style={{ backgroundColor: value }} />
        <ChevronDownIcon className={cn("-ml-1 text-muted-foreground transition-transform duration-280", shownOpen && "rotate-180")} />
      </button>
      <div id={panel} inert={!shownOpen} className={cn("grid transition-[grid-template-rows,opacity] duration-280", shownOpen ? "grid-rows-[1fr]" : "grid-rows-[0fr] opacity-0")}>
        {/* The room around it is for the ring of the chosen color. */}
        <div className="-mx-1.5 flex flex-col gap-3 overflow-hidden px-1.5">
          <div className="pt-1.5" />
          <ColorPicker label={label} value={value} colors={colors} allowNone={false} onChange={(color) => color && onChange(color)} />
          {error && <FieldError>{error}</FieldError>}
          {hint && <FieldDescription>{hint}</FieldDescription>}
          <div className="pb-2" />
        </div>
      </div>
      {/* Always there, so screen readers hear a warning when it appears. */}
      <div role="status" className="empty:hidden">
        {check && !check.enough && (
          <div className="flex flex-col items-start gap-2 pt-1 pb-3 text-xs text-pretty text-muted-foreground">
            <span className="flex gap-2">
              <TriangleAlertIcon className="-my-px text-link" />
              Hard to see. The contrast is {check.ratio} to 1, and {least} is enough
            </span>
            {check.suggestion ? (
              <Button type="button" variant="outline" size="sm" className="ml-7" onClick={() => onChange(check.suggestion!)}>
                <span aria-hidden="true" className="size-4 rounded-full inset-ring inset-ring-border" style={{ backgroundColor: check.suggestion }} />
                Use {check.suggestion.toUpperCase()}
              </Button>
            ) : (
              <span className="ml-7">No color stands out from this picture. A stronger overlay helps</span>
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
          className="flex size-16 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-muted inset-ring inset-ring-border"
          style={{ backgroundColor: picture && picture.cutout.length > 0 ? behind : undefined }}
        >
          {picture ? (
            <BlobImage blob={picture.png} className={kind === "background" ? "size-full object-cover" : cn("size-full object-contain", picture.cutout.length > 0 && "p-2")} />
          ) : (
            <ImageIcon className="text-muted-foreground" />
          )}
        </span>
        <div className="flex flex-wrap gap-2">
          <Button id={id} type="button" variant="outline" size="sm" disabled={working} aria-busy={working} onClick={() => input.current?.click()}>
            <UploadIcon data-icon="inline-start" />
            {working ? "Reading" : "Upload"}
          </Button>
          <Button type="button" variant="outline" size="sm" disabled={working} onClick={() => setLibrary(true)}>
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
