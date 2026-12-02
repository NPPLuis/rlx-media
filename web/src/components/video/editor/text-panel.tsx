"use client";

import { useEffect, useRef, useState } from "react";
import { BoldIcon, TextAlignCenterIcon, TextAlignEndIcon, TextAlignStartIcon, type LucideIcon } from "lucide-react";

import { ColorPicker } from "@/components/forms/color-picker";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Separator } from "@/components/ui/separator";
import { Textarea } from "@/components/ui/textarea";
import type { BrandColor } from "@/lib/brands/api";
import { MAX_TEXT, MAX_TEXT_SIZE, MIN_TEXT_SIZE, type TextChange, type TextItem } from "@/lib/video/timeline";
import { cn } from "@/lib/utils";

/** Typing previews the text and ends as one undo step when the field loses focus. */
export type LiveEdit = { begin: () => void; preview: (change: TextChange) => void; end: () => void };

type Props = {
  item: TextItem;
  colors: BrandColor[];
  readOnly: boolean;
  onChange: (change: TextChange) => void;
  live: LiveEdit;
  onClose: () => void;
};

const aligns: { value: NonNullable<TextItem["align"]>; label: string; icon: LucideIcon }[] = [
  { value: "left", label: "Align text left", icon: TextAlignStartIcon },
  { value: "center", label: "Center text", icon: TextAlignCenterIcon },
  { value: "right", label: "Align text right", icon: TextAlignEndIcon },
];

/** The selected text's words, look, place and fades. */
export function TextPanel({ item, colors, readOnly, onChange, live, onClose }: Props) {
  const length = item.end - item.start;
  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-y-auto">
      <div className="flex items-center justify-between gap-2 px-4 pt-3">
        <h2 className="text-xs font-medium text-muted-foreground">Text</h2>
        <Button variant="ghost" size="xs" onClick={onClose}>
          Back to files
        </Button>
      </div>
      {/* A disabled fieldset turns every control in it off for viewers. */}
      <fieldset disabled={readOnly} className="flex min-w-0 flex-col gap-4 p-4 pt-2">
        <Words key={item.id} item={item} live={live} />

        <div className="grid grid-cols-2 gap-2">
          <NumberField label="Size" suffix="px" value={item.size} min={MIN_TEXT_SIZE} max={MAX_TEXT_SIZE} onCommit={(size) => onChange({ size })} />
          <div className="flex items-end gap-0.5">
            <Toggle label="Semibold" icon={BoldIcon} pressed={item.weight === 600} onClick={() => onChange({ weight: item.weight === 600 ? 400 : 600 })} />
            {aligns.map((a) => (
              <Toggle key={a.value} label={a.label} icon={a.icon} pressed={(item.align ?? "center") === a.value} onClick={() => onChange({ align: a.value })} />
            ))}
          </div>
          <NumberField label="Across" suffix="%" value={item.x * 100} min={0} max={100} step={0.1} onCommit={(x) => onChange({ x: x / 100 })} />
          <NumberField label="Down" suffix="%" value={item.y * 100} min={0} max={100} step={0.1} onCommit={(y) => onChange({ y: y / 100 })} />
        </div>
        <p className="text-xs text-muted-foreground">Drag the text in the preview to move it. The position is its centre.</p>

        <Separator />
        <div className="flex flex-col gap-2">
          <h3 className="text-xs font-medium text-muted-foreground">Color</h3>
          <ColorPicker label="Text" value={item.color} colors={colors} allowNone={false} onChange={(color) => color && onChange({ color })} />
        </div>
        <div className="flex flex-col gap-2">
          <h3 className="text-xs font-medium text-muted-foreground">Background</h3>
          <ColorPicker label="Background" value={item.background ?? null} colors={colors} allowNone onChange={(background) => onChange({ background })} />
        </div>

        <Separator />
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
      </fieldset>
    </div>
  );
}

/** The words, shown in the preview as they are typed. A blank text is not kept. */
function Words({ item, live }: { item: TextItem; live: LiveEdit }) {
  const [draft, setDraft] = useState<string | null>(null);
  // The undo step starts with the first change rather than on focus, and
  // ends on blur or when the panel goes away mid-edit.
  const editing = useRef(false);
  const { begin, end } = live;
  const finish = () => {
    if (!editing.current) return;
    editing.current = false;
    end();
  };
  useEffect(
    () => () => {
      if (editing.current) end();
    },
    [end],
  );
  const value = draft ?? item.text;
  const blank = value.trim() === "";
  const errorId = `text-${item.id}-error`;
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={`text-${item.id}`} className="text-xs text-muted-foreground">
        Words
      </label>
      <Textarea
        id={`text-${item.id}`}
        value={value}
        maxLength={MAX_TEXT}
        rows={2}
        aria-invalid={blank || undefined}
        aria-describedby={blank ? errorId : undefined}
        onChange={(e) => {
          const next = e.target.value;
          setDraft(next);
          if (!editing.current) {
            editing.current = true;
            begin();
          }
          if (next.trim()) live.preview({ text: next });
        }}
        onBlur={() => {
          setDraft(null);
          finish();
        }}
        className="max-h-40 resize-none"
      />
      {blank && (
        <p id={errorId} className="text-xs text-destructive">
          Enter some text. The last words are kept until then
        </p>
      )}
    </div>
  );
}

function Toggle({ label, icon: Icon, pressed, onClick }: { label: string; icon: LucideIcon; pressed: boolean; onClick: () => void }) {
  return (
    <Button
      type="button"
      variant="ghost"
      size="icon-sm"
      aria-label={label}
      title={label}
      aria-pressed={pressed}
      onClick={onClick}
      className={cn(pressed && "bg-muted text-foreground")}
    >
      <Icon />
    </Button>
  );
}

/** A number that is applied on Enter or when the field loses focus. */
function NumberField({
  label,
  value,
  onCommit,
  min,
  max,
  step = 1,
  suffix,
}: {
  label: string;
  value: number;
  onCommit: (value: number) => void;
  min: number;
  max: number;
  step?: number;
  suffix: string;
}) {
  const [draft, setDraft] = useState<string | null>(null);
  const shown = String(Math.round(value * 100) / 100);
  const apply = () => {
    if (draft === null) return;
    const n = Number(draft);
    setDraft(null);
    if (draft.trim() === "" || !Number.isFinite(n)) return;
    onCommit(Math.min(max, Math.max(min, n)));
  };
  return (
    <label className="flex flex-col gap-1.5 text-xs text-muted-foreground">
      {label}
      <span className="relative">
        <Input
          type="number"
          inputMode="decimal"
          value={draft ?? shown}
          step={step}
          min={min}
          max={max}
          onChange={(e) => setDraft(e.target.value)}
          onBlur={apply}
          onKeyDown={(e) => {
            if (e.key === "Enter") apply();
            if (e.key === "Escape") setDraft(null);
          }}
          className="h-8 pr-7 tabular-nums"
        />
        <span className="pointer-events-none absolute top-1/2 right-2.5 -translate-y-1/2">{suffix}</span>
      </span>
    </label>
  );
}
