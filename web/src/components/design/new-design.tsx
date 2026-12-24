"use client";

import { useActionState, useState } from "react";
import { PlusIcon } from "@/components/icons";

import { createDesign } from "@/app/design/actions";
import { CUSTOM, SizePicker } from "@/components/forms/size-picker";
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
import { FieldGroup } from "@/components/ui/field";
import { formats } from "@/lib/design/formats";
import type { FormState } from "@/lib/forms";

const empty: FormState = {};

export function NewDesign({ brandId, label = "New design" }: { brandId: string; label?: string }) {
  const [state, action, pending] = useActionState(createDesign.bind(null, brandId), empty);
  const [formatId, setFormatId] = useState(formats[0].id);
  const [size, setSize] = useState({ width: String(formats[0].width), height: String(formats[0].height) });

  return (
    <Dialog>
      <DialogTrigger render={<Button />}>
        <PlusIcon data-icon="inline-start" />
        {label}
      </DialogTrigger>
      <DialogContent className="sm:max-w-md">
        <form action={action} noValidate>
          <DialogHeader>
            <DialogTitle>New design</DialogTitle>
            <DialogDescription>Choose the size of the artboard. You can change it later</DialogDescription>
          </DialogHeader>
          <FieldGroup className="py-6">
            <FormMessage>{state.message}</FormMessage>
            <TextField
              name="name"
              label="Name"
              required
              maxLength={100}
              autoComplete="off"
              placeholder="Autumn launch post"
              defaultValue={state.values?.name}
              error={state.fields?.name}
            />
            <SizePicker
              label="Format"
              sizes={formats}
              custom
              value={formatId}
              onChange={(id) => {
                setFormatId(id);
                const f = formats.find((x) => x.id === id);
                if (f) setSize({ width: String(f.width), height: String(f.height) });
              }}
            />
            {/* Sent with every format, and shown when there is something to type. */}
            <div className={formatId === CUSTOM || state.fields?.width || state.fields?.height ? "grid grid-cols-2 gap-4" : "hidden"}>
              <TextField
                name="width"
                label="Width in pixels"
                inputMode="numeric"
                value={size.width}
                onChange={(e) => {
                  setSize((s) => ({ ...s, width: e.target.value }));
                  setFormatId(CUSTOM);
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
                  setFormatId(CUSTOM);
                }}
                error={state.fields?.height}
              />
            </div>
          </FieldGroup>
          <DialogFooter>
            <DialogClose render={<Button variant="outline" type="button" />}>Cancel</DialogClose>
            <Button type="submit" disabled={pending} aria-busy={pending}>
              Create design
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
