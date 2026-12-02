"use client";

import { useState, type FormEvent } from "react";

import { TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { checkFrame, formatFor, frameRates, videoFormats, type Frame } from "@/lib/video/projects";

const formatItems = [
  ...videoFormats.map((f) => ({ value: f.id, label: `${f.name}, ${f.width} × ${f.height}` })),
  { value: "custom", label: "Custom size" },
];
const fpsItems = frameRates.map((r) => ({ value: String(r), label: `${r} frames per second` }));

/** A dialog that changes the project's frame size and frame rate. */
export function FrameSettings({ frame, onApply }: { frame: Frame; onApply: (frame: Frame) => void }) {
  const [open, setOpen] = useState(false);
  const [formatId, setFormatId] = useState(formatFor(frame.width, frame.height));
  const [size, setSize] = useState({ width: String(frame.width), height: String(frame.height) });
  const [fps, setFps] = useState(String(frame.fps));
  const [fields, setFields] = useState<Record<string, string>>({});

  // Each opening starts from the project as it is now.
  const openChange = (next: boolean) => {
    if (next) {
      setFormatId(formatFor(frame.width, frame.height));
      setSize({ width: String(frame.width), height: String(frame.height) });
      setFps(String(frame.fps));
      setFields({});
    }
    setOpen(next);
  };

  const submit = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault();
    const checked = checkFrame({ ...size, fps });
    if ("fields" in checked) return setFields(checked.fields);
    onApply(checked.values);
    setOpen(false);
  };

  return (
    <Dialog open={open} onOpenChange={openChange}>
      <DialogTrigger render={<Button variant="outline" size="xs" />}>Change</DialogTrigger>
      <DialogContent className="sm:max-w-md">
        <form onSubmit={submit} noValidate>
          <DialogHeader>
            <DialogTitle>Frame</DialogTitle>
            <DialogDescription>
              The size and frame rate of the finished video. Clips and texts keep their places; pictures are fitted inside the new frame
            </DialogDescription>
          </DialogHeader>
          <FieldGroup className="py-6">
            <Field>
              <FieldLabel htmlFor="frame-format">Format</FieldLabel>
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
                <SelectTrigger id="frame-format" className="w-full">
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
                id="frame-width"
                label="Width in pixels"
                inputMode="numeric"
                value={size.width}
                onChange={(e) => {
                  setSize((s) => ({ ...s, width: e.target.value }));
                  setFormatId("custom");
                }}
                error={fields.width}
              />
              <TextField
                name="height"
                id="frame-height"
                label="Height in pixels"
                inputMode="numeric"
                value={size.height}
                onChange={(e) => {
                  setSize((s) => ({ ...s, height: e.target.value }));
                  setFormatId("custom");
                }}
                error={fields.height}
              />
            </div>
            <Field data-invalid={fields.fps ? true : undefined}>
              <FieldLabel htmlFor="frame-fps">Frame rate</FieldLabel>
              <Select items={fpsItems} value={fps} onValueChange={(value) => value && setFps(value)}>
                <SelectTrigger id="frame-fps" className="w-full">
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
              {fields.fps && <FieldError>{fields.fps}</FieldError>}
            </Field>
          </FieldGroup>
          <DialogFooter>
            <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
            <Button type="submit">Apply</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
