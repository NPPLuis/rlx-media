"use client";

import { useActionState, useState } from "react";

import { startJob } from "@/app/ai/actions";
import { TextRow } from "@/components/forms/rows";
import { FormMessage } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { FieldRow, List, ListItem, ListNote, ListRow, RowTextarea, rowFocus } from "@/components/ui/list";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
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
          <TabsTrigger key={kind} value={kind} className="max-sm:px-1 max-sm:text-xs">
            {kindNames[kind]}
          </TabsTrigger>
        ))}
      </TabsList>
      {kinds.map((kind) => {
        const capability = capabilities.find((c) => c.kind === kind);
        return (
          // Kept mounted so a prompt typed on one tab survives a look at another.
          <TabsContent key={kind} value={kind} keepMounted className="pt-2">
            {capability?.configured ? (
              <KindForm brandId={brandId} kind={kind} capability={capability} sources={kind === "cutout" ? images : sources} />
            ) : (
              <p className="px-4 pt-2 text-sm text-muted-foreground">{notConfigured[kind]}</p>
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

/** Where a form that needs one of the brand's files leads when there is none. */
function NoFile({ brandId, children }: { brandId: string; children: string }) {
  return (
    <List>
      <ListRow title={children} href={`/dashboard/brands/${brandId}/files`} />
    </List>
  );
}

function KindForm({ brandId, kind, capability, sources }: { brandId: string; kind: JobKind; capability: KindCapability; sources: SourceOption[] }) {
  const [state, action, pending] = useActionState(startJob.bind(null, brandId, kind), empty);
  const id = (name: string) => `${kind}-${name}`;
  const values = state.values ?? {};
  const errors = state.fields ?? {};

  if (kind === "subtitles" && sources.length === 0) return <NoFile brandId={brandId}>Upload a video or a sound file to transcribe it</NoFile>;
  if (kind === "cutout" && sources.length === 0) return <NoFile brandId={brandId}>Upload a PNG, JPEG or WebP image to cut it out</NoFile>;

  const files = sources.map((s) => ({ value: s.id, label: s.label }));
  const note = kind === "cutout" ? "The subject is kept and the background becomes transparent. The result is a PNG" : hints[kind];
  return (
    <form action={action} noValidate>
      <FormMessage className="px-4 pb-3">{state.message}</FormMessage>
      <List>
        {(kind === "subtitles" || kind === "cutout") && (
          <FieldRow label={kind === "cutout" ? "Image" : "File to transcribe"} htmlFor={id("source")} error={errors.source}>
            <Choice id={id("source")} name="source" items={files} defaultValue={values.source || sources[0].id} invalid={!!errors.source} className="-ml-3 max-w-full" />
          </FieldRow>
        )}
        {kind !== "cutout" && (
          <ListItem className={rowFocus}>
            <div className="flex flex-col px-4 pt-3 pb-1.5">
              <label htmlFor={id("prompt")} className="w-fit text-xs text-muted-foreground">
                {promptLabels[kind]}
              </label>
              <RowTextarea
                id={id("prompt")}
                name="prompt"
                placeholder={placeholders[kind]}
                defaultValue={values.prompt}
                aria-invalid={errors.prompt ? true : undefined}
                aria-describedby={errors.prompt ? id("prompt-error") : id("note")}
                className={kind === "subtitles" ? undefined : "min-h-24 text-base"}
              />
              {errors.prompt && (
                <p id={id("prompt-error")} role="alert" className="pb-1.5 text-xs text-destructive">
                  {errors.prompt}
                </p>
              )}
            </div>
          </ListItem>
        )}
        {kind === "subtitles" && (
          <TextRow
            id={id("language")}
            name="language"
            label="Language spoken"
            placeholder="Two letters, such as en"
            hint="Leave it empty to have it recognized"
            maxLength={2}
            autoComplete="off"
            defaultValue={values.language}
            error={errors.language}
          />
        )}
        <ListItem>
          <div className="flex flex-wrap items-center gap-x-1 gap-y-2 py-2 pr-2 pl-1">
            {kind === "image" && <Choice label="Size" name="size" items={[...imageSizes]} defaultValue={values.size || "square"} invalid={!!errors.size} />}
            {kind === "video" && (
              <>
                <Choice label="Orientation" name="orientation" items={[...videoOrientations]} defaultValue={values.orientation || "landscape"} invalid={!!errors.orientation} />
                <Choice
                  label="Length"
                  name="seconds"
                  items={videoSeconds.map((s) => ({ value: s, label: `${s} seconds` }))}
                  defaultValue={values.seconds || "4"}
                  invalid={!!errors.seconds}
                />
              </>
            )}
            {kind === "voice" && (
              <Choice
                label="Voice"
                name="voice"
                items={(capability.voices ?? []).map((v) => ({ value: v, label: `Voice: ${v}` }))}
                defaultValue={values.voice || capability.voices?.[0] || ""}
                invalid={!!errors.voice}
              />
            )}
            {kind === "subtitles" && <Choice label="Format" name="format" items={[...subtitleFormats]} defaultValue={values.format || "srt"} invalid={!!errors.format} />}
            <Button type="submit" disabled={pending} aria-busy={pending} className="ml-auto">
              {submitLabels[kind]}
            </Button>
          </div>
        </ListItem>
      </List>
      {/* The choices of the last row are the app's own, so an error of theirs is rare. */}
      {[errors.size, errors.orientation, errors.seconds, errors.voice, errors.format].filter(Boolean).map((error) => (
        <p key={error} role="alert" className="px-4 pt-2 text-xs text-destructive">
          {error}
        </p>
      ))}
      <ListNote id={id("note")}>{note}</ListNote>
    </form>
  );
}

/** A choice in a row, sent with the form. */
function Choice({
  id,
  label,
  name,
  items,
  defaultValue,
  invalid,
  className,
}: {
  id?: string;
  /** For screen readers, when no row names it. */
  label?: string;
  name: string;
  items: { value: string; label: string }[];
  defaultValue: string;
  invalid: boolean;
  className?: string;
}) {
  const [value, setValue] = useState(defaultValue);
  return (
    <>
      <input type="hidden" name={name} value={value} />
      <Select items={items} value={value} onValueChange={(v) => v && setValue(v)}>
        <SelectTrigger plain id={id} aria-label={label} aria-invalid={invalid ? true : undefined} className={className}>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          {items.map((item) => (
            <SelectItem key={item.value} value={item.value}>
              {item.label}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>
    </>
  );
}
