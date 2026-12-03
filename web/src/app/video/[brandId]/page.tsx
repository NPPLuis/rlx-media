import { Suspense } from "react";
import Link from "next/link";
import { ChevronRightIcon, Trash2Icon } from "lucide-react";

import { copyProjectAtSize, deleteProject } from "@/app/video/actions";
import { BrandLogo } from "@/components/brands/brand-logo";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { Shell } from "@/components/dashboard/shell";
import { CopyAtSize } from "@/components/forms/copy-at-size";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { NewProject } from "@/components/video/new-project";
import { formatDate } from "@/lib/brands/api";
import { getBrand } from "@/lib/brands/data";
import type { Page } from "@/lib/http";
import { videoRequest, type ProjectSummary } from "@/lib/video/api";
import { videoFormats } from "@/lib/video/projects";
import { formatTime } from "@/lib/video/timeline";

export default function VideoProjectsPage({ params }: PageProps<"/video/[brandId]">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Projects params={params} />
      </Suspense>
    </Shell>
  );
}

async function Projects({ params }: Pick<PageProps<"/video/[brandId]">, "params">) {
  const { brandId } = await params;
  const { brand, token, allowed } = await getBrand(brandId);
  const result = await videoRequest<Page<ProjectSummary>>(
    `/brands/${encodeURIComponent(brand.id)}/projects?sort=-updated_at&per_page=100`,
    { token },
  );
  // A brand created a moment ago may not have reached the video service yet.
  const projects = result.ok ? result.data.data : result.status === 404 ? [] : null;
  if (!projects) throw new Error("The videos could not be loaded");

  return (
    <div className="flex flex-col gap-10">
      <title>{`Videos, ${brand.name}, rlx media`}</title>
      <header className="flex flex-col gap-6">
        <nav aria-label="Breadcrumb" className="flex min-w-0 items-center gap-2 text-sm">
          <Link href="/dashboard" className="text-muted-foreground transition-colors hover:text-foreground">
            Brands
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <Link href={`/dashboard/brands/${brand.id}`} className="flex min-w-0 items-center gap-2 text-muted-foreground transition-colors hover:text-foreground">
            <BrandLogo brand={brand} size="xs" />
            <span className="truncate">{brand.name}</span>
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <span className="font-medium">Video</span>
        </nav>
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight">Videos</h1>
            <p className="mt-1 text-sm text-muted-foreground">Reels, stories and clips cut from {brand.name}&apos;s files</p>
          </div>
          {allowed.edit && projects.length > 0 && <NewProject brandId={brand.id} />}
        </div>
      </header>

      {projects.length === 0 ? (
        <Empty className="py-20">
          <EmptyHeader>
            <EmptyTitle>No videos yet</EmptyTitle>
            <EmptyDescription>
              {allowed.edit
                ? "Pick a size, then place the brand's videos, sound and images on the timeline"
                : "Editors of the brand can start one"}
            </EmptyDescription>
          </EmptyHeader>
          {allowed.edit && (
            <EmptyContent>
              <NewProject brandId={brand.id} label="Create a video" />
            </EmptyContent>
          )}
        </Empty>
      ) : (
        <ul className="grid grid-cols-2 gap-x-6 gap-y-10 sm:grid-cols-3 lg:grid-cols-4">
          {projects.map((project) => (
            <li key={project.id} className="group relative flex flex-col gap-3">
              <Link href={`/video/${brand.id}/${project.id}`} className="flex flex-col gap-3 rounded-xl outline-none focus-visible:ring-3 focus-visible:ring-ring/50">
                <span className="flex aspect-square items-center justify-center rounded-xl bg-muted/50 p-6 transition-colors group-hover:bg-muted">
                  <span
                    aria-hidden="true"
                    className="max-h-full max-w-full rounded-sm bg-foreground/10 ring-1 ring-foreground/15"
                    style={{
                      aspectRatio: `${project.width} / ${project.height}`,
                      width: project.width >= project.height ? "100%" : "auto",
                      height: project.height > project.width ? "100%" : "auto",
                    }}
                  />
                </span>
                <span className="flex flex-col gap-0.5">
                  <span className="truncate text-sm font-medium">{project.name}</span>
                  <span className="text-xs text-muted-foreground tabular-nums">
                    {formatTime(project.duration)}, {project.width} × {project.height}, edited {formatDate(project.updated_at)}
                  </span>
                </span>
              </Link>
              {allowed.edit && (
                <div className="absolute top-2 right-2 flex gap-1 transition-opacity pointer-fine:opacity-0 pointer-fine:group-hover:opacity-100 pointer-fine:group-focus-within:opacity-100">
                  <CopyAtSize
                    item={{ name: project.name, width: project.width, height: project.height }}
                    formats={videoFormats}
                    noun="video"
                    description="A new video with the same timeline and its texts resized for the new frame. This one stays as it is"
                    action={copyProjectAtSize.bind(null, brand.id, project.id)}
                  />
                  <ConfirmButton
                    variant="ghost"
                    size="icon-sm"
                    label={`Delete ${project.name}`}
                    title={`Delete ${project.name}`}
                    description="The video is deleted for everyone who works on the brand. Its files stay in the brand's library. This cannot be undone"
                    confirm="Delete video"
                    action={deleteProject.bind(null, brand.id, project.id)}
                  >
                    <Trash2Icon />
                  </ConfirmButton>
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
