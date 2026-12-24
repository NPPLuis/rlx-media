"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { DownloadIcon, TrashIcon } from "@/components/icons";

import { deleteExport, saveExport } from "@/app/video/export-actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { Button, buttonVariants } from "@/components/ui/button";
import { List, ListItem } from "@/components/ui/list";
import { Progress } from "@/components/ui/progress";
import { formatBytes } from "@/lib/brands/api";
import type { Export } from "@/lib/video/api";
import {
  exportFilePath,
  formatDateTime,
  isUnfinished,
  MAX_SAVE_BYTES,
  percent,
  POLL_MS,
  saveOption,
  shouldAutoSave,
  statusText,
} from "@/lib/video/exports";
import { formatTime } from "@/lib/video/timeline";

type Props = { brandId: string; exports: Export[]; canEdit: boolean };

/**
 * The project's exports. While one is unfinished the page asks the server
 * again every moment; an export it watched finish is saved to the brand's
 * files once, without a click.
 */
export function ExportList({ brandId, exports, canEdit }: Props) {
  const router = useRouter();
  const watched = useRef(new Set<string>());
  const tried = useRef(new Set<string>());
  const [saving, setSaving] = useState<ReadonlySet<string>>(new Set());
  const [problems, setProblems] = useState<Record<string, string>>({});

  const unfinished = exports.some((e) => isUnfinished(e.status));
  useEffect(() => {
    if (!unfinished) return;
    const timer = setTimeout(() => router.refresh(), POLL_MS);
    return () => clearTimeout(timer);
  }, [exports, router, unfinished]);

  const save = async (id: string) => {
    tried.current.add(id);
    setSaving((s) => new Set(s).add(id));
    setProblems((p) => {
      const next = { ...p };
      delete next[id];
      return next;
    });
    const result = await saveExport(brandId, id);
    setSaving((s) => {
      const next = new Set(s);
      next.delete(id);
      return next;
    });
    if (result.message) setProblems((p) => ({ ...p, [id]: result.message ?? "" }));
  };

  useEffect(() => {
    for (const e of exports) {
      if (isUnfinished(e.status)) watched.current.add(e.id);
      // Saving runs outside this effect; its state updates come later.
      else if (shouldAutoSave(e, canEdit, watched.current, tried.current)) void save(e.id);
    }
    // save only reads the brand and refs that do not change between renders.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [exports, canEdit]);

  return (
    <List aria-label="Exports">
      {exports.map((e) => (
        <ListItem key={e.id}>
          <ExportRow brandId={brandId} item={e} canEdit={canEdit} saving={saving.has(e.id)} problem={problems[e.id]} onSave={() => void save(e.id)} />
        </ListItem>
      ))}
    </List>
  );
}

type RowProps = { brandId: string; item: Export; canEdit: boolean; saving: boolean; problem?: string; onSave: () => void };

function ExportRow({ brandId, item, canEdit, saving, problem, onSave }: RowProps) {
  const option = saveOption(item, canEdit);
  const running = isUnfinished(item.status);
  const details = [`${item.width} × ${item.height}`, `${item.fps} fps`, formatTime(item.duration)];
  if (item.size_bytes !== null) details.push(formatBytes(item.size_bytes));

  return (
    <div className="flex flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between">
      <div className="flex min-w-0 flex-1 flex-col">
        <p className="text-sm font-medium tabular-nums">{formatDateTime(item.created_at)}</p>
        <p className="text-xs text-muted-foreground tabular-nums">{details.join(", ")}</p>
        {running ? (
          <Progress
            value={item.status === "rendering" ? percent(item.progress) : null}
            aria-label={statusText(item)}
            className="mt-2 max-w-sm gap-1.5"
          >
            <span className="text-xs text-muted-foreground tabular-nums" aria-live="polite">
              {statusText(item)}
            </span>
          </Progress>
        ) : item.status === "failed" ? (
          <p className="text-xs text-destructive">{item.error ?? "The video could not be rendered"}</p>
        ) : option === "saved" ? (
          <p className="text-xs text-muted-foreground">
            Saved to the{" "}
            <Link href={`/dashboard/brands/${brandId}/files`} className="text-link underline-offset-4 hover:underline">
              brand&apos;s files
            </Link>
          </p>
        ) : saving ? (
          <p className="text-xs text-muted-foreground" aria-live="polite">
            Saving to the brand&apos;s files
          </p>
        ) : option === "too-large" ? (
          <p className="text-xs text-muted-foreground">
            Larger than the {formatBytes(MAX_SAVE_BYTES)} the brand&apos;s files take, so it can only be downloaded
          </p>
        ) : (
          <p className="text-xs text-muted-foreground">Done, not in the brand&apos;s files</p>
        )}
        {problem && (
          <p role="alert" className="text-xs text-destructive">
            {problem}
          </p>
        )}
      </div>
      <div className="flex flex-wrap items-center gap-2">
        {item.status === "done" && (
          <a href={exportFilePath(item.id)} download className={buttonVariants({ variant: "outline", size: "sm" })}>
            <DownloadIcon data-icon="inline-start" />
            Download
          </a>
        )}
        {option === "save" && (
          <Button variant="outline" size="sm" disabled={saving} aria-busy={saving} onClick={onSave}>
            Save to the brand
          </Button>
        )}
        {canEdit && <DeleteExport id={item.id} running={running} />}
      </div>
    </div>
  );
}

function DeleteExport({ id, running }: { id: string; running: boolean }) {
  const label = running ? "Cancel the export" : "Delete the export";
  return (
    <ConfirmButton
      variant="ghost"
      size="icon-sm"
      label={label}
      title={label}
      description={
        running
          ? "The render stops and the export is removed. The video project stays as it is"
          : "The rendered file is deleted here. A copy saved to the brand's files stays there. This cannot be undone"
      }
      confirm={running ? "Cancel export" : "Delete export"}
      action={() => deleteExport(id)}
    >
      <TrashIcon />
    </ConfirmButton>
  );
}
