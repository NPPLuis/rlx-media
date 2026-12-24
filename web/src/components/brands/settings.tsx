"use client";

import { startTransition, useActionState, useId, useState } from "react";

import { deleteBrand, removeLogo, updateDetails, uploadLogo } from "@/app/dashboard/brands/actions";
import { FileButton } from "@/components/forms/file-button";
import { FormActions, TextRow } from "@/components/forms/rows";
import { FormMessage } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { FieldRow, List, ListGroup, ListItem, ListNote, ListRow, RowTextarea } from "@/components/ui/list";
import { MAX_LOGO_BYTES, MAX_SHORT_DESCRIPTION, formatBytes } from "@/lib/brands/api";
import type { FormState } from "@/lib/forms";

import { BrandLogo } from "./brand-logo";
import { ConfirmButton } from "./confirm-button";

const empty: FormState = {};

type SettingsBrand = { id: string; name: string; short_description: string; has_logo: boolean; updated_at: string };

export function BrandSettings({ brand, manage }: { brand: SettingsBrand; manage: boolean }) {
  return (
    <div className="flex max-w-180 flex-col gap-11">
      {/* Starts over with what is saved, also when someone else saved it. */}
      <Details key={brand.updated_at} brand={brand} />
      <Logo brand={brand} />
      {manage && (
        <ListGroup>
          <List>
            <ListItem>
              <ConfirmButton
                row
                title={`Delete ${brand.name}`}
                description="The brand, its description and all of its files are deleted for everyone. This cannot be undone"
                confirm="Delete brand"
                action={deleteBrand.bind(null, brand.id)}
              >
                Delete brand
              </ConfirmButton>
            </ListItem>
          </List>
          <ListNote>Removes the brand, its files and everyone&apos;s access to it</ListNote>
        </ListGroup>
      )}
    </div>
  );
}

function Details({ brand }: { brand: SettingsBrand }) {
  const id = useId();
  const [state, save, saving] = useActionState(updateDetails.bind(null, brand.id), empty);
  const about = state.values?.short_description ?? brand.short_description;
  const [length, setLength] = useState([...about].length);
  const error = state.fields?.short_description;
  return (
    <ListGroup title="Details">
      <form action={save} noValidate>
        <FormMessage className="px-4 pb-3">{state.message}</FormMessage>
        <List>
          <TextRow
            name="name"
            label="Name"
            required
            maxLength={100}
            autoComplete="off"
            defaultValue={state.values?.name ?? brand.name}
            error={state.fields?.name}
          />
          <FieldRow label="Short description" htmlFor={id} error={error}>
            <RowTextarea
              id={id}
              name="short_description"
              maxLength={MAX_SHORT_DESCRIPTION}
              defaultValue={about}
              placeholder="Coffee roasted in small batches in Oslo"
              aria-invalid={error ? true : undefined}
              aria-describedby={error ? `${id}-error` : `${id}-note`}
              onChange={(e) => setLength([...e.target.value].length)}
            />
          </FieldRow>
        </List>
        <FormActions
          done={state.done}
          note={
            <span id={`${id}-note`} className="tabular-nums">
              Shown at the top of the brand&apos;s overview. The description has {length} of {MAX_SHORT_DESCRIPTION} characters
            </span>
          }
        >
          <Button type="submit" disabled={saving} aria-busy={saving}>
            Save details
          </Button>
        </FormActions>
      </form>
    </ListGroup>
  );
}

function Logo({ brand }: { brand: SettingsBrand }) {
  const problem = useId();
  const [state, send, uploading] = useActionState(uploadLogo.bind(null, brand.id), empty);
  const error = state.fields?.file ?? state.message;
  return (
    <ListGroup title="Logo">
      <List>
        <ListRow
          picture={<BrandLogo brand={brand} size="md" />}
          pictureWidth={48}
          title={brand.has_logo ? "The brand's logo" : "The brand's initials stand in for a logo"}
          detail={`PNG, JPEG, WebP or SVG, up to ${formatBytes(MAX_LOGO_BYTES)}. A square picture looks best`}
        />
        <ListItem>
          <FileButton
            row
            accept="image/png,image/jpeg,image/webp,image/svg+xml"
            disabled={uploading}
            aria-busy={uploading}
            aria-describedby={error ? problem : undefined}
            onFiles={([file]) => {
              const form = new FormData();
              form.set("file", file);
              startTransition(() => send(form));
            }}
          >
            {uploading ? "Uploading" : brand.has_logo ? "Replace the logo" : "Upload a logo"}
          </FileButton>
        </ListItem>
        {brand.has_logo && (
          <ListItem>
            <ConfirmButton
              row
              title="Remove the logo"
              description="The brand will show its initials until you upload a new logo"
              confirm="Remove logo"
              action={removeLogo.bind(null, brand.id)}
            >
              Remove the logo
            </ConfirmButton>
          </ListItem>
        )}
      </List>
      {error && (
        <p id={problem} role="alert" className="px-4 pt-2 text-xs text-destructive">
          {error}
        </p>
      )}
    </ListGroup>
  );
}
