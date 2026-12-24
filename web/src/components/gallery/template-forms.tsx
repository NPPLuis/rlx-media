"use client";

import { useActionState } from "react";
import { PencilIcon } from "@/components/icons";

import { publishDesign, updateTemplateDetails } from "@/app/gallery/actions";
import { FormDialog } from "@/components/brands/form-dialog";
import { FormActions } from "@/components/forms/rows";
import { FormMessage } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import type { FormState } from "@/lib/forms";

import { TemplateFields, type DetailsDefaults } from "./template-fields";

const empty: FormState = {};

/** Publishes a design as a new template; the action opens its gallery page. */
export function PublishForm({ brandId, designId, defaults }: { brandId: string; designId: string; defaults: DetailsDefaults }) {
  const [state, run, pending] = useActionState(publishDesign.bind(null, brandId, designId), empty);
  return (
    <form action={run} noValidate>
      <FormMessage className="px-4 pb-3">{state.message}</FormMessage>
      <TemplateFields state={state} defaults={defaults} idPrefix="publish" />
      <FormActions note="You can change these later, and take the template back out of the gallery">
        <Button type="submit" disabled={pending} aria-busy={pending}>
          {pending ? "Publishing" : "Publish"}
        </Button>
      </FormActions>
    </form>
  );
}

/** The details of a published template, edited in place. */
export function DetailsForm({ templateId, defaults, version }: { templateId: string; defaults: DetailsDefaults; version: string }) {
  const [state, run, pending] = useActionState(updateTemplateDetails.bind(null, templateId), empty);
  return (
    // Keyed by the template's last change, so the fields show what was saved.
    <form action={run} noValidate key={version}>
      <FormMessage className="px-4 pb-3">{state.message}</FormMessage>
      <TemplateFields state={state} defaults={defaults} idPrefix="details" />
      <FormActions done={state.done} note="What people see and search for in the gallery">
        <Button type="submit" disabled={pending} aria-busy={pending}>
          Save details
        </Button>
      </FormActions>
    </form>
  );
}

/** The same details in a dialog, for the template's gallery page. */
export function EditTemplate({ templateId, defaults }: { templateId: string; defaults: DetailsDefaults }) {
  return (
    <FormDialog
      title="Edit the template"
      description="What people see in the gallery. The content stays as it is"
      submit="Save"
      pendingLabel="Saving"
      action={updateTemplateDetails.bind(null, templateId)}
      trigger={<Button variant="outline" />}
      triggerContent={
        <>
          <PencilIcon aria-hidden="true" />
          Edit details
        </>
      }
    >
      {(state) => <TemplateFields state={state} defaults={defaults} idPrefix="edit" />}
    </FormDialog>
  );
}
