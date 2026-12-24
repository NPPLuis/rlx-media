"use client";

import { PanelSection } from "@/components/editor/panel-section";
import { Button } from "@/components/ui/button";
import { formatTime, type Clip, type Track } from "@/lib/video/timeline";

/** Clips whose file the brand no longer has, so they can be found and removed. */
export function MissingClips({
  clips,
  readOnly,
  onSelect,
  onRemoveAll,
}: {
  clips: { track: Track; item: Clip }[];
  readOnly: boolean;
  onSelect: (item: Clip) => void;
  onRemoveAll: () => void;
}) {
  if (clips.length === 0) return null;
  return (
    <div className="shrink-0 border-b">
      <PanelSection
        title="Missing files"
        action={
          !readOnly && (
            <Button variant="ghost" size="xs" onClick={onRemoveAll} className="-my-1 -mr-2.5 text-destructive">
              Remove {clips.length === 1 ? "the clip" : `all ${clips.length}`}
            </Button>
          )
        }
      >
        <p className="text-xs text-pretty text-muted-foreground">
          {clips.length === 1
            ? "A clip uses a file the brand no longer has. The preview leaves it out, and changes to the timeline are not saved until it is removed"
            : `${clips.length} clips use files the brand no longer has. The preview leaves them out, and changes to the timeline are not saved until they are removed`}
        </p>
        <ul className="-mx-2 flex max-h-32 flex-col overflow-y-auto">
          {clips.map(({ track, item }) => (
            <li key={item.id}>
              <button
                type="button"
                onClick={() => onSelect(item)}
                className="flex w-full items-center justify-between gap-2 rounded-md px-2 py-1.5 text-left text-xs transition-colors hover:bg-muted pointer-coarse:min-h-11"
              >
                <span className="truncate">{track.name}</span>
                <span className="shrink-0 text-muted-foreground tabular-nums">
                  {formatTime(item.start, true)} to {formatTime(item.end, true)}
                </span>
              </button>
            </li>
          ))}
        </ul>
      </PanelSection>
    </div>
  );
}
