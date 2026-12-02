"use client";

import { useActionState, useEffect, useRef } from "react";

import { deleteBrand, removeLogo, updateDetails, uploadLogo } from "@/app/dashboard/brands/actions";
import { FormMessage, TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Separator } from "@/components/ui/separator";
import { MAX_LOGO_BYTES, formatBytes } from "@/lib/brands/api";
import type { FormState } from "@/lib/forms";

import { ConfirmButton } from "./confirm-button";
import { ShortDescriptionField } from "./short-description-field";

const empty: FormState = {};

function Row({ title, description, children }: { title: string; description: string; children: React.ReactNode }) {
  return (
    <div className="grid gap-4 py-6 sm:grid-cols-[220px_1fr] sm:gap-8">
      <div>
        <h3 className="text-sm font-medium">{title}</h3>
        <p className="mt-1 text-sm text-muted-foreground">{description}</p>
      </div>
      <div>{children}</div>
    </div>
  );
}

export function BrandSettings({
  brand,
  manage,
}: {
  brand: { id: string; name: string; short_description: string; has_logo: boolean; updated_at: string };
  manage: boolean;
}) {
  const [detailsState, saveDetails, saving] = useActionState(updateDetails.bind(null, brand.id), empty);
  const [logoState, logo, uploading] = useActionState(uploadLogo.bind(null, brand.id), empty);
  const logoForm = useRef<HTMLFormElement>(null);

  useEffect(() => {
    if (logoState.done) logoForm.current?.reset();
  }, [logoState.done]);

  const logoError = logoState.fields?.file ?? logoState.message;
  return (
    <div>
      <Row title="Details" description="The name and short description shown on the brand's overview">
        <form action={saveDetails} noValidate className="flex flex-col gap-6" key={brand.updated_at}>
          <FormMessage>{detailsState.message}</FormMessage>
          <TextField
            name="name"
            label="Name"
            required
            maxLength={100}
            defaultValue={detailsState.values?.name ?? brand.name}
            error={detailsState.fields?.name}
          />
          <ShortDescriptionField
            defaultValue={detailsState.values?.short_description ?? brand.short_description}
            error={detailsState.fields?.short_description}
          />
          <div className="flex items-center gap-4">
            <Button type="submit" variant="outline" disabled={saving} aria-busy={saving}>
              Save details
            </Button>
            <span aria-live="polite" className="text-sm text-muted-foreground">
              {detailsState.done ? "Saved" : ""}
            </span>
          </div>
        </form>
      </Row>
      <Separator />
      <Row title="Logo" description={`PNG, JPEG, WebP or SVG, up to ${formatBytes(MAX_LOGO_BYTES)}`}>
        <form ref={logoForm} action={logo} noValidate className="flex flex-col gap-3">
          <Field data-invalid={logoError ? true : undefined}>
            <FieldLabel htmlFor="logo-file">{brand.has_logo ? "Replace the logo" : "Upload a logo"}</FieldLabel>
            <div className="flex flex-col gap-2 sm:flex-row">
              <Input
                id="logo-file"
                name="file"
                type="file"
                accept="image/png,image/jpeg,image/webp,image/svg+xml"
                required
                aria-invalid={logoError ? true : undefined}
                aria-describedby={logoError ? "logo-file-error" : undefined}
              />
              <Button type="submit" variant="outline" disabled={uploading} aria-busy={uploading}>
                {uploading ? "Uploading" : "Upload"}
              </Button>
            </div>
            {logoError ? (
              <FieldError id="logo-file-error">{logoError}</FieldError>
            ) : (
              <FieldDescription>A square image looks best</FieldDescription>
            )}
          </Field>
          {brand.has_logo && (
            <div className="-ml-2.5">
              <ConfirmButton
                variant="ghost"
                title="Remove the logo"
                description="The brand will show its initials until you upload a new logo"
                confirm="Remove logo"
                action={removeLogo.bind(null, brand.id)}
              >
                Remove logo
              </ConfirmButton>
            </div>
          )}
        </form>
      </Row>
      {manage && (
        <>
          <Separator />
          <Row title="Delete brand" description="Removes the brand, its files and everyone's access to it">
            <ConfirmButton
              title={`Delete ${brand.name}`}
              description="The brand, its description and all of its files are deleted for everyone. This cannot be undone"
              confirm="Delete brand"
              action={deleteBrand.bind(null, brand.id)}
            >
              Delete brand
            </ConfirmButton>
          </Row>
        </>
      )}
    </div>
  );
}
