"use client";

import { NumberField, quietSelect } from "@/components/editor/number-field";
import { PanelSection } from "@/components/editor/panel-section";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import {
  MAX_VOLUME,
  MIN_TRANSITION,
  needsPrevious,
  TRANSITION_LENGTH,
  type Clip,
  type ClipChange,
  type TrackKind,
  type TransitionKind,
} from "@/lib/video/timeline";

import { BackToFiles, Fades } from "./fields";

type Props = {
  item: Clip;
  trackKind: TrackKind;
  /** The file's name (empty when the list of files could not be read), or null when the brand no longer has it. */
  name: string | null;
  /** How long a transition into the clip can be (see `transitionRoom`). */
  room: { fade: number; previous: number } | null;
  readOnly: boolean;
  onChange: (change: ClipChange) => void;
  onClose: () => void;
};

const kinds: { value: TransitionKind | "none"; label: string }[] = [
  { value: "none", label: "None" },
  { value: "fade", label: "Fade" },
  { value: "dissolve", label: "Dissolve" },
  { value: "wipe", label: "Wipe" },
  { value: "slide", label: "Slide" },
];

/** The selected clip's sound and, on a video track, how it comes in. */
export function ClipPanel({ item, trackKind, name, room, readOnly, onChange, onClose }: Props) {
  const length = item.end - item.start;
  const transition = item.transition;
  const max = (kind: TransitionKind) => (room ? (needsPrevious(kind) ? room.previous : room.fade) : 0);

  const pick = (value: string | null) => {
    if (!value) return;
    if (value === "none") return onChange({ transition: null });
    const kind = value as TransitionKind;
    onChange({ transition: { kind, duration: Math.min(transition?.duration ?? TRANSITION_LENGTH, max(kind)) } });
  };

  return (
    <fieldset disabled={readOnly} className="flex min-h-0 min-w-0 flex-1 flex-col overflow-y-auto [scrollbar-width:thin]">
      <PanelSection title={name === null ? "Missing file" : name || "Clip"} action={<BackToFiles onClose={onClose} />}>
        {name === null && <p className="text-xs text-destructive">The brand no longer has the file of this clip</p>}
        {item.media !== "image" && (
          <>
            <NumberField label="Volume" suffix="%" value={(item.volume ?? 1) * 100} min={0} max={MAX_VOLUME * 100} onCommit={(v) => onChange({ volume: v / 100 })} />
            <p className="text-xs text-muted-foreground">{"From 0 to 200\u00a0%. The preview plays at most at 100\u00a0%"}</p>
          </>
        )}
        {trackKind === "audio" && <Fades item={item} length={length} onChange={onChange} />}
      </PanelSection>

      {trackKind === "video" && (
        <PanelSection title="Transition">
          {room ? (
            <>
              <div className="grid grid-cols-2 gap-2">
                <Select items={kinds} value={transition?.kind ?? "none"} onValueChange={pick} disabled={readOnly}>
                  <SelectTrigger size="sm" aria-label="Transition" className={quietSelect}>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {kinds.map((k) => (
                      <SelectItem key={k.value} value={k.value} disabled={k.value !== "none" && max(k.value) < MIN_TRANSITION}>
                        {k.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
                {transition && (
                  <NumberField
                    label="Length"
                    suffix="s"
                    value={transition.duration / 1000}
                    min={MIN_TRANSITION / 1000}
                    max={max(transition.kind) / 1000}
                    step={0.1}
                    onCommit={(s) => onChange({ transition: { kind: transition.kind, duration: s * 1000 } })}
                  />
                )}
              </div>
              <p className="text-xs text-pretty text-muted-foreground">
                How the clip comes in. A fade comes in over the tracks below, or from black. Dissolve, wipe and slide come from the last frame of
                the clip that ends where this one starts
                {room.previous === 0 && ", so they need one right before it on this track"}
              </p>
            </>
          ) : (
            <p className="text-xs text-muted-foreground">A clip shorter than a tenth of a second has no transition</p>
          )}
        </PanelSection>
      )}
    </fieldset>
  );
}
