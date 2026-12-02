"use client";

import { useState } from "react";
import Link from "next/link";
import { AudioLinesIcon, ImageIcon, PlusIcon, RefreshCwIcon } from "lucide-react";

import { listMedia } from "@/app/video/actions";
import { Button } from "@/components/ui/button";
import type { Media } from "@/lib/video/api";
import { formatTime } from "@/lib/video/timeline";

import { fileUrl, thumbnailUrl } from "./preview";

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

  return (
    <section aria-labelledby="media-heading" className="flex min-h-0 flex-col">
      <div className="flex items-center justify-between gap-2 px-4 pt-4 pb-2">
        <h2 id="media-heading" className="text-xs font-medium text-muted-foreground">
          Brand files
        </h2>
        <Button variant="ghost" size="icon-xs" aria-label="Load the files again" title="Load the files again" disabled={loading} onClick={() => void refresh()}>
          <RefreshCwIcon />
        </Button>
      </div>
      {failed ? (
        <p role="alert" className="px-4 text-sm text-destructive">
          The brand&apos;s files could not be loaded. Try again in a moment
        </p>
      ) : !media || media.length === 0 ? (
        <p className="px-4 text-sm text-muted-foreground">
          No videos, sound or images yet.{" "}
          <Link href={`/dashboard/brands/${brandId}/files`} className="text-foreground underline underline-offset-4">
            Upload them to the brand&apos;s files
          </Link>
          , then load the files again
        </p>
      ) : (
        <ul className="flex min-h-0 flex-col overflow-y-auto pb-2">
          {media.map((m) => (
            <li key={m.id} className="flex items-center gap-3 px-4 py-1.5">
              <span className="flex h-9 w-16 shrink-0 items-center justify-center overflow-hidden rounded-sm bg-muted">
                {m.kind === "video" && m.has_thumbnail ? (
                  // eslint-disable-next-line @next/next/no-img-element -- a thumbnail through the web server
                  <img src={thumbnailUrl(brandId, m.id)} alt="" className="size-full object-cover" />
                ) : m.kind === "image" ? (
                  // eslint-disable-next-line @next/next/no-img-element -- a brand image through the web server
                  <img src={fileUrl(brandId, m.id)} alt="" className="size-full object-cover" />
                ) : m.kind === "audio" ? (
                  <AudioLinesIcon aria-hidden="true" className="size-4 text-muted-foreground" />
                ) : (
                  <ImageIcon aria-hidden="true" className="size-4 text-muted-foreground" />
                )}
              </span>
              <span className="flex min-w-0 flex-1 flex-col">
                <span className="truncate text-sm" title={m.name}>
                  {m.name}
                </span>
                <span className="truncate text-xs text-muted-foreground tabular-nums">{details(m)}</span>
              </span>
              {!readOnly && (
                <Button variant="ghost" size="icon-sm" aria-label={`Add ${m.name} at the playhead`} title="Add at the playhead" onClick={() => onAdd(m)}>
                  <PlusIcon />
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}
