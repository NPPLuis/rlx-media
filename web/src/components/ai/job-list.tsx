"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { AudioLinesIcon, DownloadIcon, FileTextIcon, TrashIcon } from "@/components/icons";

import { deleteJob, saveJob } from "@/app/ai/actions";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { buttonVariants } from "@/components/ui/button";
import { Progress } from "@/components/ui/progress";
import type { Job } from "@/lib/ai/api";
import {
  isUnfinished,
  jobFilePath,
  kindNames,
  MAX_SAVE_BYTES,
  optionsText,
  percent,
  POLL_MS,
  previewKind,
  saveOption,
  shouldAutoSave,
  startedWhileOpen,
  statusText,
} from "@/lib/ai/jobs";
import { formatBytes } from "@/lib/brands/api";
import { formatDateTime } from "@/lib/video/exports";

type Props = { brandId: string; jobs: Job[]; canEdit: boolean };

/**
 * The brand's generation jobs. While one is unfinished the page asks the
 * server again every moment. A result the page watched finish, or that was
 * started while the page was open, is saved to the brand's files once,
 * without a click.
 */
export function JobList({ brandId, jobs, canEdit }: Props) {
  const router = useRouter();
  const watched = useRef(new Set<string>());
  const tried = useRef(new Set<string>());
  const known = useRef<Set<string> | null>(null);
  const [openedAt] = useState(() => Date.now());
  const [saving, setSaving] = useState<ReadonlySet<string>>(new Set());
  const [problems, setProblems] = useState<Record<string, string>>({});

  const unfinished = jobs.some((j) => isUnfinished(j.status));
  useEffect(() => {
    if (!unfinished) return;
    const timer = setTimeout(() => router.refresh(), POLL_MS);
    return () => clearTimeout(timer);
  }, [jobs, router, unfinished]);

  const save = async (id: string) => {
    tried.current.add(id);
    setSaving((s) => new Set(s).add(id));
    setProblems((p) => {
      const next = { ...p };
      delete next[id];
      return next;
    });
    const result = await saveJob(brandId, id);
    setSaving((s) => {
      const next = new Set(s);
      next.delete(id);
      return next;
    });
    if (result.message) setProblems((p) => ({ ...p, [id]: result.message ?? "" }));
  };

  useEffect(() => {
    const first = known.current === null;
    known.current ??= new Set();
    for (const j of jobs) {
      if (!known.current.has(j.id)) {
        known.current.add(j.id);
        if (!first && startedWhileOpen(j, openedAt)) watched.current.add(j.id);
      }
      if (isUnfinished(j.status)) watched.current.add(j.id);
      // Saving runs outside this effect; its state updates come later.
      else if (shouldAutoSave(j, canEdit, watched.current, tried.current)) void save(j.id);
    }
    // save only reads the brand and refs that do not change between renders.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [jobs, canEdit, openedAt]);

  return (
    <ul aria-label="Generated" className="grid gap-x-6 gap-y-10 sm:grid-cols-2">
      {jobs.map((j) => (
        <li key={j.id} className="min-w-0">
          <JobTile brandId={brandId} job={j} canEdit={canEdit} saving={saving.has(j.id)} problem={problems[j.id]} onSave={() => void save(j.id)} />
        </li>
      ))}
    </ul>
  );
}

type TileProps = { brandId: string; job: Job; canEdit: boolean; saving: boolean; problem?: string; onSave: () => void };

function JobTile({ brandId, job, canEdit, saving, problem, onSave }: TileProps) {
  const option = saveOption(job, canEdit);
  const running = isUnfinished(job.status);
  const details = [kindNames[job.kind], optionsText(job), formatDateTime(job.created_at)];
  if (job.size_bytes !== null) details.push(formatBytes(job.size_bytes));
  const title =
    job.kind === "subtitles" || job.kind === "cutout" ? (job.source?.name ?? "A file that was handed over") : job.prompt;

  return (
    <article className="flex flex-col gap-3">
      <div className="surface relative flex aspect-4/3 items-center justify-center overflow-hidden">
        {running ? (
          <Progress
            value={job.status === "running" && job.progress > 0 ? percent(job.progress) : null}
            aria-label={statusText(job)}
            className="w-3/5 flex-col-reverse gap-2.5"
          >
            <span className="text-center text-xs text-muted-foreground tabular-nums" aria-live="polite">
              {statusText(job)}
            </span>
          </Progress>
        ) : job.status === "failed" ? (
          <p className="max-w-[80%] text-center text-sm text-pretty text-destructive">{job.error ?? "The job failed"}</p>
        ) : (
          <Result job={job} />
        )}
      </div>
      <div className="flex items-start gap-1 pl-1">
        <div className="flex min-w-0 flex-1 flex-col gap-0.5 pt-0.5">
          <p className="line-clamp-2 text-sm font-medium break-words">{title}</p>
          {job.kind === "subtitles" && job.prompt && <p className="text-xs break-words text-muted-foreground">Words to spell: {job.prompt}</p>}
          <p className="text-xs text-muted-foreground tabular-nums">{details.filter(Boolean).join(", ")}</p>
          {job.status === "done" && (
            <p className="text-xs text-muted-foreground" aria-live="polite">
              {option === "saved" ? (
                <>
                  Saved to the{" "}
                  <Link href={`/dashboard/brands/${brandId}/files`} className="text-link underline-offset-4 hover:underline">
                    brand&apos;s files
                  </Link>
                </>
              ) : saving ? (
                "Saving to the brand's files"
              ) : option === "too-large" ? (
                `Larger than the ${formatBytes(MAX_SAVE_BYTES)} the brand's files take, so it can only be downloaded`
              ) : (
                option === "save" && (
                  <button type="button" onClick={onSave} className="text-link underline-offset-4 hover:underline pointer-coarse:min-h-11">
                    Save to the brand&apos;s files
                  </button>
                )
              )}
            </p>
          )}
          {problem && (
            <p role="alert" className="text-xs text-destructive">
              {problem}
            </p>
          )}
        </div>
        {job.status === "done" && (
          <a href={jobFilePath(job.id)} download aria-label="Download" title="Download" className={buttonVariants({ variant: "ghost", size: "icon-sm" })}>
            <DownloadIcon />
          </a>
        )}
        {canEdit && <DeleteJob id={job.id} running={running} />}
      </div>
    </article>
  );
}

/** What came out: the image, or a player for a video or a voice. */
function Result({ job }: { job: Job }) {
  const kind = previewKind(job);
  const src = jobFilePath(job.id);
  if (kind === "image") {
    return (
      // eslint-disable-next-line @next/next/no-img-element -- a generated file through the web server
      <img
        src={src}
        alt={job.kind === "cutout" ? `${job.source?.name ?? "The image"} with its background removed` : `Generated from: ${job.prompt}`}
        loading="lazy"
        className="size-full object-contain"
      />
    );
  }
  if (kind === "video") {
    return <video src={src} controls preload="metadata" className="size-full object-contain" aria-label={`Generated video: ${job.prompt}`} />;
  }
  if (kind === "audio") {
    return (
      <div className="flex w-4/5 flex-col items-center gap-6">
        <AudioLinesIcon className="size-10 text-muted-foreground" />
        <audio src={src} controls preload="none" className="w-full" aria-label={`Generated voice: ${job.prompt}`} />
      </div>
    );
  }
  return <FileTextIcon className="size-10 text-muted-foreground" />;
}

function DeleteJob({ id, running }: { id: string; running: boolean }) {
  const label = running ? "Cancel the job" : "Delete the job";
  return (
    <ConfirmButton
      variant="ghost"
      size="icon-sm"
      label={label}
      title={label}
      description={
        running
          ? "The job is abandoned and nothing it makes is kept. A provider may still count the request"
          : "The result is deleted here. A copy saved to the brand's files stays there. This cannot be undone"
      }
      confirm={running ? "Cancel job" : "Delete job"}
      action={() => deleteJob(id)}
    >
      <TrashIcon />
    </ConfirmButton>
  );
}
