"use client";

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
    <section aria-labelledby="missing-heading" className="flex shrink-0 flex-col px-4 pt-4">
      <div className="flex items-center justify-between gap-2">
        <h2 id="missing-heading" className="text-xs font-medium text-destructive">
          Missing files
        </h2>
        {!readOnly && (
          <Button variant="ghost" size="xs" onClick={onRemoveAll}>
            Remove {clips.length === 1 ? "the clip" : `all ${clips.length}`}
          </Button>
        )}
      </div>
      <p className="pt-1 text-xs text-muted-foreground">
        {clips.length === 1
          ? "A clip uses a file the brand no longer has. The preview leaves it out, and changes to the timeline are not saved until it is removed"
          : `${clips.length} clips use files the brand no longer has. The preview leaves them out, and changes to the timeline are not saved until they are removed`}
      </p>
      <ul className="flex max-h-32 flex-col overflow-y-auto pt-1">
        {clips.map(({ track, item }) => (
          <li key={item.id}>
            <button
              type="button"
              onClick={() => onSelect(item)}
              className="flex w-full items-center justify-between gap-2 rounded-md py-1.5 text-left text-sm transition-colors outline-none hover:text-foreground focus-visible:ring-3 focus-visible:ring-ring/50"
            >
              <span className="truncate">{track.name}</span>
              <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                {formatTime(item.start, true)} to {formatTime(item.end, true)}
              </span>
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}
