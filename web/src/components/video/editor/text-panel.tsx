"use client";

import { useEffect, useRef, useState } from "react";
import { BoldIcon, TextAlignCenterIcon, TextAlignEndIcon, TextAlignStartIcon, type Icon } from "@/components/icons";

import { IconToggle } from "@/components/editor/icon-toggle";
import { NumberField } from "@/components/editor/number-field";
import { PanelSection } from "@/components/editor/panel-section";
import { ColorPicker } from "@/components/forms/color-picker";
import { Textarea } from "@/components/ui/textarea";
import type { BrandColor } from "@/lib/brands/api";
import { MAX_TEXT, MAX_TEXT_SIZE, MIN_TEXT_SIZE, type TextChange, type TextItem } from "@/lib/video/timeline";

import { BackToFiles, Fades } from "./fields";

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

const aligns: { value: NonNullable<TextItem["align"]>; label: string; icon: Icon }[] = [
  { value: "left", label: "Align text left", icon: TextAlignStartIcon },
  { value: "center", label: "Center text", icon: TextAlignCenterIcon },
  { value: "right", label: "Align text right", icon: TextAlignEndIcon },
];

/** The selected text's words, look, place and fades. */
export function TextPanel({ item, colors, readOnly, onChange, live, onClose }: Props) {
  const length = item.end - item.start;
  return (
    // A disabled fieldset turns every control in it off for viewers.
    <fieldset disabled={readOnly} className="flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto [scrollbar-width:thin]">
      <PanelSection title="Text" action={<BackToFiles onClose={onClose} />}>
        <Words key={item.id} item={item} live={live} />
        <div className="grid grid-cols-2 gap-2">
          <NumberField label="Size" suffix="px" value={item.size} min={MIN_TEXT_SIZE} max={MAX_TEXT_SIZE} onCommit={(size) => onChange({ size })} />
          <div className="-mr-1.5 flex items-center justify-between">
            <IconToggle label="Semibold" icon={BoldIcon} pressed={item.weight === 600} onClick={() => onChange({ weight: item.weight === 600 ? 400 : 600 })} />
            {aligns.map((a) => (
              <IconToggle key={a.value} label={a.label} icon={a.icon} pressed={(item.align ?? "center") === a.value} onClick={() => onChange({ align: a.value })} />
            ))}
          </div>
          <NumberField label="Across" suffix="%" value={item.x * 100} min={0} max={100} step={0.1} onCommit={(x) => onChange({ x: x / 100 })} />
          <NumberField label="Down" suffix="%" value={item.y * 100} min={0} max={100} step={0.1} onCommit={(y) => onChange({ y: y / 100 })} />
        </div>
        <p className="text-xs text-pretty text-muted-foreground">Drag the text in the preview to move it. The position is its center</p>
        <Fades item={item} length={length} onChange={onChange} />
      </PanelSection>
      <PanelSection title="Color">
        <ColorPicker label="Text" value={item.color} colors={colors} allowNone={false} onChange={(color) => color && onChange({ color })} />
      </PanelSection>
      <PanelSection title="Background">
        <ColorPicker label="Background" value={item.background ?? null} colors={colors} allowNone onChange={(background) => onChange({ background })} />
      </PanelSection>
    </fieldset>
  );
}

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
      <label htmlFor={`text-${item.id}`} className="sr-only">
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
        className="max-h-40 min-h-16 resize-none rounded-md bg-muted px-2.5 inset-ring-0"
      />
      {blank && (
        <p id={errorId} className="text-xs text-destructive">
          Enter some text. The last words are kept until then
        </p>
      )}
    </div>
  );
}
