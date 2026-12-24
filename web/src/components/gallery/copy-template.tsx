"use client";

import { useState } from "react";
import { CopyIcon } from "@/components/icons";

import { copyTemplate } from "@/app/gallery/actions";
import { FormDialog } from "@/components/brands/form-dialog";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

type BrandOption = { value: string; label: string };

/** Picks one of the member's brands and copies the template into it as a new design. */
export function CopyTemplate({
  templateId,
  title,
  brands,
  sourceBrandId,
  images,
}: {
  templateId: string;
  title: string;
  brands: BrandOption[];
  sourceBrandId: string;
  images: number;
}) {
  return (
    <FormDialog
      title="Copy into a brand"
      description={`${title} becomes a new design in the brand you choose, and opens in the Design app`}
      submit="Copy and open"
      pendingLabel="Copying"
      action={copyTemplate.bind(null, templateId)}
      trigger={<Button />}
      triggerContent={
        <>
          <CopyIcon aria-hidden="true" />
          Copy into a brand
        </>
      }
    >
      {(state) => (
        <BrandField
          brands={brands}
          initial={state.values?.brand ?? brands[0]?.value ?? ""}
          error={state.fields?.brand}
          sourceBrandId={sourceBrandId}
          images={images}
        />
      )}
    </FormDialog>
  );
}

function BrandField({
  brands,
  initial,
  error,
  sourceBrandId,
  images,
}: {
  brands: BrandOption[];
  initial: string;
  error?: string;
  sourceBrandId: string;
  images: number;
}) {
  const [value, setValue] = useState(initial);
  const keepsImages = value === sourceBrandId;
  const described = error ? "copy-brand-error" : images > 0 ? "copy-brand-hint" : undefined;
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldLabel htmlFor="copy-brand">Brand</FieldLabel>
      <input type="hidden" name="brand" value={value} />
      <Select items={brands} value={value} onValueChange={(next) => next && setValue(next)}>
        <SelectTrigger id="copy-brand" className="w-full" aria-invalid={error ? true : undefined} aria-describedby={described}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {brands.map((brand) => (
            <SelectItem key={brand.value} value={brand.value}>
              {brand.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {error ? (
        <FieldError id="copy-brand-error">{error}</FieldError>
      ) : (
        images > 0 && (
          <FieldDescription id="copy-brand-hint">
            {keepsImages
              ? "The copy keeps the template's images, since they are this brand's files"
              : `The template's ${images === 1 ? "image stays a gray box" : `${images} images stay gray boxes`} in the copy, for you to replace with this brand's images`}
          </FieldDescription>
        )
      )}
    </Field>
  );
}
