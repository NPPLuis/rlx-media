"use client";

import { useActionState, useState } from "react";
import { useRouter } from "next/navigation";

import type { InviteState } from "@/app/loyalty/team-actions";
import { FormMessage, TextField } from "@/components/forms/text-field";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, DialogTrigger } from "@/components/ui/dialog";
import { MAX_PHONE_NAME } from "@/lib/loyalty/team";

type Action = (previous: InviteState, form: FormData) => Promise<InviteState>;

/** Asks who has the phone and shows the link to open on it. */
export function InvitePhone({ action }: { action: Action }) {
  const [open, setOpen] = useState(false);
  const router = useRouter();
  const show = (next: boolean) => {
    setOpen(next);
    // The phone may have opened its link while this was open.
    if (!next) router.refresh();
  };
  return (
    <Dialog open={open} onOpenChange={show}>
      <DialogTrigger render={<Button />}>Add a phone</DialogTrigger>
      <DialogContent>{open && <Invite action={action} onDone={() => show(false)} />}</DialogContent>
    </Dialog>
  );
}

function Invite({ action, onDone }: { action: Action; onDone: () => void }) {
  const [state, submit, pending] = useActionState(action, {});
  const [copied, setCopied] = useState(false);

  if (state.invite) {
    const { name, url, qr } = state.invite;
    return (
      <>
        <DialogHeader>
          <DialogTitle>Open this on the phone of {name}</DialogTitle>
          <DialogDescription>The link works once, in the next 15 minutes. It is not shown again</DialogDescription>
        </DialogHeader>
        <svg role="img" aria-label="QR code of the link" viewBox={`0 0 ${qr.side} ${qr.side}`} className="mx-auto size-56 rounded-xl bg-white">
          <path d={qr.path} fill="#000000" />
        </svg>
        <p className="text-sm wrap-anywhere text-muted-foreground">{url}</p>
        <DialogFooter>
          <Button
            type="button"
            variant="outline"
            onClick={() =>
              navigator.clipboard.writeText(url).then(
                () => setCopied(true),
                () => undefined,
              )
            }
          >
            {copied ? "Copied" : "Copy link"}
          </Button>
          <Button type="button" onClick={onDone}>
            Done
          </Button>
        </DialogFooter>
      </>
    );
  }

  return (
    <form action={submit} noValidate className="contents">
      <DialogHeader>
        <DialogTitle>Add a phone</DialogTitle>
        <DialogDescription>It can scan cards, add stamps and give rewards, without an account and nothing else</DialogDescription>
      </DialogHeader>
      <FormMessage>{state.message}</FormMessage>
      <TextField
        name="name"
        label="Who has it"
        placeholder="Ana, or Counter"
        hint="The history of each card shows this name"
        maxLength={MAX_PHONE_NAME}
        required
        defaultValue={state.values?.name}
        error={state.fields?.name}
      />
      <DialogFooter>
        <Button type="submit" disabled={pending} aria-busy={pending}>
          Make a link
        </Button>
      </DialogFooter>
    </form>
  );
}
