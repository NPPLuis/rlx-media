"use client";

import { useActionState, useState } from "react";
import Link from "next/link";

import { startJob } from "@/app/ai/actions";
import { FormMessage, TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { Textarea } from "@/components/ui/textarea";
import type { JobKind, KindCapability } from "@/lib/ai/api";
import { imageSizes, kindNames, kinds, promptLimits, subtitleFormats, videoOrientations, videoSeconds } from "@/lib/ai/jobs";
import type { FormState } from "@/lib/forms";

/** A brand file the subtitle or cutout form offers, with a line about it. */
export type SourceOption = { id: string; label: string };

type Props = {
  brandId: string;
  capabilities: KindCapability[];
  /** The videos and sound files subtitles can be made for. */
  sources: SourceOption[];
  /** The images a cutout can be made from. */
  images: SourceOption[];
};

/** One form per kind of generation, in tabs. A kind without a provider says so instead of showing a form. */
export function GenerateForms({ brandId, capabilities, sources, images }: Props) {
  return (
    // Opens on the first kind that can be used.
    <Tabs defaultValue={capabilities.find((c) => c.configured)?.kind ?? kinds[0]}>
      <TabsList aria-label="What to generate" className="w-full sm:w-fit">
        {kinds.map((kind) => (
          <TabsTrigger key={kind} value={kind}>
            {kindNames[kind]}
          </TabsTrigger>
        ))}
      </TabsList>
      {kinds.map((kind) => {
        const capability = capabilities.find((c) => c.kind === kind);
        return (
          // Kept mounted so a prompt typed on one tab survives a look at another.
          <TabsContent key={kind} value={kind} keepMounted className="pt-4">
            {capability?.configured ? (
              <KindForm brandId={brandId} kind={kind} capability={capability} sources={kind === "cutout" ? images : sources} />
            ) : (
              <p className="text-sm text-muted-foreground">{notConfigured[kind]}</p>
            )}
          </TabsContent>
        );
      })}
    </Tabs>
  );
}

const notConfigured: Record<JobKind, string> = {
  image: "Image generation is not configured on this server, so nothing can be generated here",
  video: "Video generation is not configured on this server, so nothing can be generated here",
  voice: "Voice generation is not configured on this server, so nothing can be generated here",
  subtitles: "Subtitles are not configured on this server, so nothing can be transcribed here",
  cutout: "Background removal is not configured on this server, so no cutouts can be made here",
};

const promptLabels: Record<JobKind, string> = {
  image: "Describe the image",
  video: "Describe the clip",
  voice: "Text to read",
  subtitles: "Words to spell right",
  cutout: "",
};

const placeholders: Record<JobKind, string> = {
  image: "The product on a plain table in soft morning light",
  video: "A slow pan across the product on a shop shelf",
  voice: "The words exactly as they should be spoken",
  subtitles: "Names of people, places and products",
  cutout: "",
};

const hints: Record<JobKind, string> = {
  image: `At most ${promptLimits.image} characters. The brand's name, short description and colors are added to the prompt`,
  video: `At most ${promptLimits.video} characters. The brand's name, short description and colors are added to the prompt. A clip can take several minutes`,
  voice: `At most ${promptLimits.voice} characters, read as written`,
  subtitles: `Optional. Names and words the transcription should spell right, at most ${promptLimits.subtitles} characters`,
  cutout: "",
};

const submitLabels: Record<JobKind, string> = {
  image: "Generate image",
  video: "Generate video",
  voice: "Generate voice",
  subtitles: "Make subtitles",
  cutout: "Remove background",
};

const empty: FormState = {};

function KindForm({ brandId, kind, capability, sources }: { brandId: string; kind: JobKind; capability: KindCapability; sources: SourceOption[] }) {
  const [state, action, pending] = useActionState(startJob.bind(null, brandId, kind), empty);
  const id = (name: string) => `${kind}-${name}`;

  if (kind === "subtitles" && sources.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        The brand has no video or sound files with sound yet. Upload one on the{" "}
        <Link href={`/dashboard/brands/${brandId}/files`} className="text-foreground underline-offset-4 hover:underline">
          Files page
        </Link>{" "}
        to transcribe it
      </p>
    );
  }

  if (kind === "cutout" && sources.length === 0) {
    return (
      <p className="text-sm text-muted-foreground">
        The brand has no PNG, JPEG or WebP images of up to 20 MB yet. Upload one on the{" "}
        <Link href={`/dashboard/brands/${brandId}/files`} className="text-foreground underline-offset-4 hover:underline">
          Files page
        </Link>{" "}
        to cut it out
      </p>
    );
  }

  if (kind === "cutout") {
    return (
      <form action={action} noValidate className="max-w-xl">
        <FieldGroup>
          <FormMessage>{state.message}</FormMessage>
          <SelectField
            id={id("source")}
            name="source"
            label="Image"
            hint="The subject is kept and the background becomes transparent. The result is a PNG"
            items={sources.map((s) => ({ value: s.id, label: s.label }))}
            defaultValue={state.values?.source || sources[0].id}
            error={state.fields?.source}
          />
          <div>
            <Button type="submit" disabled={pending} aria-busy={pending}>
              {submitLabels[kind]}
            </Button>
          </div>
        </FieldGroup>
      </form>
    );
  }

  const promptError = state.fields?.prompt;
  return (
    <form action={action} noValidate className="max-w-xl">
      <FieldGroup>
        <FormMessage>{state.message}</FormMessage>
        {kind === "subtitles" && (
          <SelectField
            id={id("source")}
            name="source"
            label="File to transcribe"
            items={sources.map((s) => ({ value: s.id, label: s.label }))}
            defaultValue={state.values?.source || sources[0].id}
            error={state.fields?.source}
          />
        )}
        <Field data-invalid={promptError ? true : undefined}>
          <FieldLabel htmlFor={id("prompt")}>{promptLabels[kind]}</FieldLabel>
          <Textarea
            id={id("prompt")}
            name="prompt"
            rows={kind === "subtitles" ? 2 : 4}
            placeholder={placeholders[kind]}
            defaultValue={state.values?.prompt}
            aria-invalid={promptError ? true : undefined}
            aria-describedby={promptError ? id("prompt-error") : id("prompt-hint")}
          />
          {promptError ? (
            <FieldError id={id("prompt-error")}>{promptError}</FieldError>
          ) : (
            <FieldDescription id={id("prompt-hint")}>{hints[kind]}</FieldDescription>
          )}
        </Field>
        {kind === "image" && (
          <SelectField id={id("size")} name="size" label="Size" items={[...imageSizes]} defaultValue={state.values?.size || "square"} error={state.fields?.size} />
        )}
        {kind === "video" && (
          <div className="grid gap-4 sm:grid-cols-2">
            <SelectField
              id={id("orientation")}
              name="orientation"
              label="Orientation"
              items={[...videoOrientations]}
              defaultValue={state.values?.orientation || "landscape"}
              error={state.fields?.orientation}
            />
            <SelectField
              id={id("seconds")}
              name="seconds"
              label="Length"
              items={videoSeconds.map((s) => ({ value: s, label: `${s} seconds` }))}
              defaultValue={state.values?.seconds || "4"}
              error={state.fields?.seconds}
            />
          </div>
        )}
        {kind === "voice" && (
          <SelectField
            id={id("voice")}
            name="voice"
            label="Voice"
            items={(capability.voices ?? []).map((v) => ({ value: v, label: v }))}
            defaultValue={state.values?.voice || capability.voices?.[0] || ""}
            error={state.fields?.voice}
          />
        )}
        {kind === "subtitles" && (
          <div className="grid gap-4 sm:grid-cols-2">
            <SelectField
              id={id("format")}
              name="format"
              label="Format"
              items={[...subtitleFormats]}
              defaultValue={state.values?.format || "srt"}
              error={state.fields?.format}
            />
            <TextField
              id={id("language")}
              name="language"
              label="Language spoken"
              hint="Two letters, such as en. Empty lets the provider tell"
              maxLength={2}
              autoComplete="off"
              defaultValue={state.values?.language}
              error={state.fields?.language}
            />
          </div>
        )}
        <div>
          <Button type="submit" disabled={pending} aria-busy={pending}>
            {submitLabels[kind]}
          </Button>
        </div>
      </FieldGroup>
    </form>
  );
}

type SelectFieldProps = {
  id: string;
  name: string;
  label: string;
  items: { value: string; label: string }[];
  defaultValue: string;
  hint?: string;
  error?: string;
};

/** A labelled select that sends its value with the form. */
function SelectField({ id, name, label, items, defaultValue, hint, error }: SelectFieldProps) {
  const [value, setValue] = useState(defaultValue);
  return (
    <Field data-invalid={error ? true : undefined}>
      <FieldLabel htmlFor={id}>{label}</FieldLabel>
      <input type="hidden" name={name} value={value} />
      <Select items={items} value={value} onValueChange={(v) => v && setValue(v)}>
        <SelectTrigger id={id} className="w-full min-w-0" aria-invalid={error ? true : undefined}>
          <SelectValue className="truncate" />
        </SelectTrigger>
        <SelectContent>
          {items.map((item) => (
            <SelectItem key={item.value} value={item.value}>
              {item.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
      {error ? <FieldError>{error}</FieldError> : hint && <FieldDescription>{hint}</FieldDescription>}
    </Field>
  );
}
