"use client";

import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { Separator } from "@/components/ui/separator";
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

import { NumberField } from "./fields";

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
    <div className="flex min-h-0 flex-1 flex-col overflow-y-auto">
      <div className="flex items-center justify-between gap-2 px-4 pt-3">
        <h2 className="text-xs font-medium text-muted-foreground">Clip</h2>
        <Button variant="ghost" size="xs" onClick={onClose}>
          Back to files
        </Button>
      </div>
      <fieldset disabled={readOnly} className="flex min-w-0 flex-col gap-4 p-4 pt-2">
        {name !== "" && <p className={name === null ? "text-sm text-destructive" : "truncate text-sm"}>{name ?? "Missing file"}</p>}

        {item.media !== "image" && (
          <div className="flex flex-col gap-2">
            <div className="grid grid-cols-2 gap-2">
              <NumberField
                label="Volume"
                suffix="%"
                value={(item.volume ?? 1) * 100}
                min={0}
                max={MAX_VOLUME * 100}
                onCommit={(v) => onChange({ volume: v / 100 })}
              />
            </div>
            <p className="text-xs text-muted-foreground">{"From 0 to 200\u00a0%. The preview plays at most at 100\u00a0%."}</p>
          </div>
        )}

        {trackKind === "audio" && (
          <>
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
          </>
        )}

        {trackKind === "video" && (
          <>
            {item.media !== "image" && <Separator />}
            {room ? (
              <div className="flex flex-col gap-2">
                <div className="grid grid-cols-2 gap-2">
                  <label className="flex flex-col gap-1.5 text-xs text-muted-foreground">
                    Transition
                    <Select items={kinds} value={transition?.kind ?? "none"} onValueChange={pick} disabled={readOnly}>
                      <SelectTrigger size="sm" className="w-full">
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
                  </label>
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
                <p className="text-xs text-muted-foreground">
                  How the clip comes in. A fade comes in over the tracks below, or from black. Dissolve, wipe and slide come from the last frame of
                  the clip that ends where this one starts
                  {room.previous === 0 ? ", so they need one right before it on this track." : "."}
                </p>
              </div>
            ) : (
              <p className="text-xs text-muted-foreground">A clip shorter than a tenth of a second has no transition.</p>
            )}
          </>
        )}
      </fieldset>
    </div>
  );
}
