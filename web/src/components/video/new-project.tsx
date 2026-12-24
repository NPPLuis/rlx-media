"use client";

import { useActionState, useState } from "react";
import { PlusIcon } from "@/components/icons";

import { createProject } from "@/app/video/actions";
import { FormMessage, TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { FormState } from "@/lib/forms";
import { frameRates, videoFormats } from "@/lib/video/projects";

const empty: FormState = {};

export function NewProject({ brandId, label = "New video" }: { brandId: string; label?: string }) {
  const [state, action, pending] = useActionState(createProject.bind(null, brandId), empty);
  const [formatId, setFormatId] = useState(videoFormats[0].id);
  const [size, setSize] = useState({ width: String(videoFormats[0].width), height: String(videoFormats[0].height) });
  const [fps, setFps] = useState(state.values?.fps ?? "30");
  const formatItems = [
    ...videoFormats.map((f) => ({ value: f.id, label: `${f.name}, ${f.width} × ${f.height}` })),
    { value: "custom", label: "Custom size" },
  ];
  const fpsItems = frameRates.map((r) => ({ value: String(r), label: `${r} frames per second` }));

  return (
    <Dialog>
      <DialogTrigger render={<Button />}>
        <PlusIcon data-icon="inline-start" />
        {label}
      </DialogTrigger>
      <DialogContent className="sm:max-w-md">
        <form action={action} noValidate>
          <DialogHeader>
            <DialogTitle>New video</DialogTitle>
            <DialogDescription>Choose the size of the frame. Sides are even numbers of pixels</DialogDescription>
          </DialogHeader>
          <FieldGroup className="py-6">
            <FormMessage>{state.message}</FormMessage>
            <TextField
              name="name"
              label="Name"
              required
              maxLength={100}
              autoComplete="off"
              placeholder="Autumn roast reel"
              defaultValue={state.values?.name}
              error={state.fields?.name}
            />
            <Field>
              <FieldLabel htmlFor="video-format">Format</FieldLabel>
              <Select
                items={formatItems}
                value={formatId}
                onValueChange={(value) => {
                  if (!value) return;
                  setFormatId(value);
                  const f = videoFormats.find((x) => x.id === value);
                  if (f) setSize({ width: String(f.width), height: String(f.height) });
                }}
              >
                <SelectTrigger id="video-format" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {formatItems.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
            </Field>
            <div className="grid grid-cols-2 gap-4">
              <TextField
                name="width"
                label="Width in pixels"
                inputMode="numeric"
                value={size.width}
                onChange={(e) => {
                  setSize((s) => ({ ...s, width: e.target.value }));
                  setFormatId("custom");
                }}
                error={state.fields?.width}
              />
              <TextField
                name="height"
                label="Height in pixels"
                inputMode="numeric"
                value={size.height}
                onChange={(e) => {
                  setSize((s) => ({ ...s, height: e.target.value }));
                  setFormatId("custom");
                }}
                error={state.fields?.height}
              />
            </div>
            <Field data-invalid={state.fields?.fps ? true : undefined}>
              <FieldLabel htmlFor="video-fps">Frame rate</FieldLabel>
              <input type="hidden" name="fps" value={fps} />
              <Select items={fpsItems} value={fps} onValueChange={(value) => value && setFps(value)}>
                <SelectTrigger id="video-fps" className="w-full">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  {fpsItems.map((item) => (
                    <SelectItem key={item.value} value={item.value}>
                      {item.label}
                    </SelectItem>
                  ))}
                </SelectContent>
              </Select>
              {state.fields?.fps && <FieldError>{state.fields.fps}</FieldError>}
            </Field>
          </FieldGroup>
          <DialogFooter>
            <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
            <Button type="submit" disabled={pending} aria-busy={pending}>
              Create video
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
