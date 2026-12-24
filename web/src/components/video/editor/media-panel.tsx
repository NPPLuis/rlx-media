"use client";

import { useState } from "react";
import Link from "next/link";
import { AudioLinesIcon, ImageIcon, PlusIcon, RefreshCwIcon } from "@/components/icons";

import { listMedia } from "@/app/video/actions";
import { Button } from "@/components/ui/button";
import type { Media } from "@/lib/video/api";
import { formatTime } from "@/lib/video/timeline";

import { picturesOf } from "./preview";

function details(media: Media) {
  const parts: string[] = [];
  if (media.duration_ms !== null && media.kind !== "image") parts.push(formatTime(media.duration_ms, true));
  if (media.width && media.height) parts.push(`${media.width} × ${media.height}`);
  if (media.kind === "video" && media.has_audio === false) parts.push("no sound");
  if (media.kind === "video" && media.has_video === false) parts.push("sound only");
  return parts.join(", ");
}

/** The brand's files that can go on the timeline. */
export function MediaPanel({
  brandId,
  media,
  onMedia,
  onAdd,
  readOnly,
}: {
  brandId: string;
  media: Media[] | null;
  onMedia: (media: Media[]) => void;
  onAdd: (media: Media) => void;
  readOnly: boolean;
}) {
  const [loading, setLoading] = useState(false);
  const [failed, setFailed] = useState(media === null);

  const refresh = async () => {
    setLoading(true);
    const next = await listMedia(brandId);
    setLoading(false);
    setFailed(next === null);
    if (next) onMedia(next);
  };

  const pictures = picturesOf(brandId, media ?? []);
  return (
    <section aria-labelledby="media-heading" className="flex min-h-0 flex-1 flex-col">
      <div className="flex items-center justify-between gap-2 pt-2.5 pr-2.5 pb-1 pl-4">
        <h2 id="media-heading" className="text-xs font-semibold">
          Brand files
        </h2>
        <Button variant="ghost" size="icon-xs" aria-label="Load the files again" title="Load the files again" disabled={loading} onClick={() => void refresh()}>
          <RefreshCwIcon className="size-4" />
        </Button>
      </div>
      {failed ? (
        <p role="alert" className="px-4 pb-4 text-xs text-destructive">
          The brand&apos;s files could not be loaded. Try again in a moment
        </p>
      ) : !media || media.length === 0 ? (
        <p className="px-4 pb-4 text-xs text-pretty text-muted-foreground">
          No videos, sound or images yet.{" "}
          <Link href={`/dashboard/brands/${brandId}/files`} className="text-link underline-offset-4 hover:underline">
            Upload them to the brand&apos;s files
          </Link>
          , then load the files again
        </p>
      ) : (
        <ul className="flex min-h-0 flex-col overflow-y-auto overscroll-contain px-2 pb-2 [scrollbar-width:thin]">
          {media.map((m) => {
            const picture = pictures.get(m.id);
            const content = (
              <>
                <span className="relative flex h-10 w-16 shrink-0 items-center justify-center overflow-hidden rounded-md bg-muted after:absolute after:inset-0 after:rounded-md after:inset-ring after:inset-ring-border">
                  {picture ? (
                    // eslint-disable-next-line @next/next/no-img-element -- a small picture through the web server
                    <img src={picture} alt="" loading="lazy" className="size-full object-cover" />
                  ) : m.kind === "audio" ? (
                    <AudioLinesIcon className="text-muted-foreground" />
                  ) : (
                    <ImageIcon className="text-muted-foreground" />
                  )}
                </span>
                <span className="flex min-w-0 flex-1 flex-col text-left">
                  <span className="truncate text-xs font-medium" title={m.name}>
                    {m.name}
                  </span>
                  <span className="truncate text-xs text-muted-foreground tabular-nums">{details(m)}</span>
                </span>
              </>
            );
            return (
              <li key={m.id}>
                {readOnly ? (
                  <div className="flex items-center gap-3 p-2">{content}</div>
                ) : (
                  // The whole row adds the file.
                  <button
                    type="button"
                    aria-label={`Add ${m.name} at the playhead`}
                    title="Add at the playhead"
                    onClick={() => onAdd(m)}
                    className="group flex w-full items-center gap-3 rounded-lg p-2 transition-colors hover:bg-muted focus-visible:-outline-offset-2"
                  >
                    {content}
                    <PlusIcon className="text-muted-foreground group-hover:text-foreground" />
                  </button>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
}
