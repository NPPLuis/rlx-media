import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { ChevronRightIcon } from "lucide-react";

import { BrandLogo } from "@/components/brands/brand-logo";
import { Shell } from "@/components/dashboard/shell";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { ExportList } from "@/components/video/exports/export-list";
import { getBrand } from "@/lib/brands/data";
import type { Page } from "@/lib/http";
import { videoRequest, type Export, type Project } from "@/lib/video/api";
import { EXPORTS_PER_PAGE, exportsPath } from "@/lib/video/exports";

export default function ExportsPage({ params, searchParams }: PageProps<"/video/[brandId]/[projectId]/exports">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Exports params={params} searchParams={searchParams} />
      </Suspense>
    </Shell>
  );
}

async function Exports({ params, searchParams }: Pick<PageProps<"/video/[brandId]/[projectId]/exports">, "params" | "searchParams">) {
  const { brandId, projectId } = await params;
  const query = await searchParams;
  const raw = Array.isArray(query.page) ? query.page[0] : query.page;
  const page = Math.max(1, Math.min(10_000, Number.parseInt(raw ?? "1", 10) || 1));

  const { brand, token, allowed } = await getBrand(brandId);
  const projectPath = `/projects/${encodeURIComponent(projectId)}`;
  const [read, listed] = await Promise.all([
    videoRequest<Project>(projectPath, { token }),
    videoRequest<Page<Export>>(`${projectPath}/exports?sort=-created_at&page=${page}&per_page=${EXPORTS_PER_PAGE}`, { token }),
  ]);
  if (!read.ok) {
    if (read.status === 404 || read.status === 400) notFound();
    throw new Error("The video could not be loaded");
  }
  const project = read.data;
  if (project.brand_id !== brand.id) notFound();
  if (!listed.ok) throw new Error("The exports could not be loaded");
  const { data: exports, meta } = listed.data;
  const pages = Math.max(1, Math.ceil(meta.total / meta.per_page));
  const editor = `/video/${brand.id}/${project.id}`;

  return (
    <div className="flex flex-col gap-10">
      <title>{`Exports of ${project.name}, ${brand.name}, rlx media`}</title>
      <header className="flex flex-col gap-6">
        <nav aria-label="Breadcrumb" className="flex min-w-0 flex-wrap items-center gap-2 text-sm">
          <Link href={`/dashboard/brands/${brand.id}`} className="flex min-w-0 items-center gap-2 text-muted-foreground transition-colors hover:text-foreground">
            <BrandLogo brand={brand} size="xs" />
            <span className="truncate">{brand.name}</span>
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <Link href={`/video/${brand.id}`} className="text-muted-foreground transition-colors hover:text-foreground">
            Video
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <Link href={editor} className="min-w-0 truncate text-muted-foreground transition-colors hover:text-foreground">
            {project.name}
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <span className="font-medium">Exports</span>
        </nav>
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight">Exports</h1>
            <p className="mt-1 text-sm text-pretty text-muted-foreground">
              MP4 files rendered from {project.name}.{" "}
              {allowed.edit
                ? "A finished export is saved to the brand's files while this page is open, and can be downloaded"
                : "Finished exports can be downloaded"}
            </p>
          </div>
          <Link href={editor} className={buttonVariants({ variant: "outline" })}>
            Back to the editor
          </Link>
        </div>
      </header>

      {exports.length === 0 ? (
        <Empty className="py-20">
          <EmptyHeader>
            <EmptyTitle>{page > 1 ? "No exports on this page" : "No exports yet"}</EmptyTitle>
            <EmptyDescription>
              {allowed.edit ? "Use Export in the editor to render the video to an MP4 file" : "Editors of the brand can export the video"}
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <ExportList brandId={brand.id} exports={exports} canEdit={allowed.edit} />
      )}

      {pages > 1 && (
        <nav aria-label="Pages" className="flex items-center justify-center gap-4">
          {page > 1 && (
            <Link href={exportsPath(brand.id, project.id, page - 1)} className={buttonVariants({ variant: "outline" })}>
              Previous
            </Link>
          )}
          <span className="text-sm text-muted-foreground tabular-nums">
            Page {page} of {pages}
          </span>
          {page < pages && (
            <Link href={exportsPath(brand.id, project.id, page + 1)} className={buttonVariants({ variant: "outline" })}>
              Next
            </Link>
          )}
        </nav>
      )}
    </div>
  );
}
