"use client";

import { NumberField } from "@/components/editor/number-field";
import { Button } from "@/components/ui/button";

/** Closes the panel of a clip or a text, which stands in the place of the files. */
export function BackToFiles({ onClose }: { onClose: () => void }) {
  return (
    <Button variant="ghost" size="xs" onClick={onClose} className="-my-1 -mr-2.5 text-link">
      Back to files
    </Button>
  );
}

/** How long a text or a sound takes to come in and to go. */
export function Fades({
  item,
  length,
  onChange,
}: {
  item: { fade_in?: number; fade_out?: number };
  /** Of the item, in milliseconds. */
  length: number;
  onChange: (change: { fade_in: number } | { fade_out: number }) => void;
}) {
  return (
    <div className="grid grid-cols-2 gap-2">
      <NumberField
        label="Fade in"
        suffix="s"
        value={(item.fade_in ?? 0) / 1000}
        min={0}
        max={length / 1000}
        step={0.1}
        onCommit={(s) => onChange({ fade_in: s * 1000 })}
      />
      <NumberField
        label="Fade out"
        suffix="s"
        value={(item.fade_out ?? 0) / 1000}
        min={0}
        max={(length - (item.fade_in ?? 0)) / 1000}
        step={0.1}
        onCommit={(s) => onChange({ fade_out: s * 1000 })}
      />
    </div>
  );
}
