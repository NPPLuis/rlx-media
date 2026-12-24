import { Suspense } from "react";
import { notFound } from "next/navigation";

import { FilmIcon } from "@/components/icons";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { Pagination } from "@/components/ui/pagination";
import { ExportList } from "@/components/video/exports/export-list";
import { getBrand } from "@/lib/brands/data";
import type { Page } from "@/lib/http";
import { pageOf } from "@/lib/page";
import { videoRequest, type Export, type Project } from "@/lib/video/api";
import { EXPORTS_PER_PAGE, exportsPath } from "@/lib/video/exports";

export default function ExportsPage({ params, searchParams }: PageProps<"/video/[brandId]/[projectId]/exports">) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-col gap-10">
          <HeaderPlaceholder />
          <ListPlaceholder rows={3} />
        </div>
      }
    >
      <Exports params={params} searchParams={searchParams} />
    </Suspense>
  );
}

async function Exports({ params, searchParams }: Pick<PageProps<"/video/[brandId]/[projectId]/exports">, "params" | "searchParams">) {
  const { brandId, projectId } = await params;
  const page = pageOf((await searchParams).page);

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
  const editor = `/video/${brand.id}/${project.id}`;

  return (
    <div className="flex flex-col gap-10">
      <title>{`Exports of ${project.name}, ${brand.name}, rlx media`}</title>
      <PageHeader
        title="Exports"
        description={
          allowed.edit
            ? "MP4 files rendered from the video. A finished one is saved to the brand's files while this page is open, and can be downloaded"
            : "MP4 files rendered from the video, to download once they are finished"
        }
        back={{ href: editor, label: project.name }}
      />

      {exports.length === 0 ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia><FilmIcon /></EmptyMedia>
            <EmptyTitle>{page > 1 ? "No exports on this page" : "No exports yet"}</EmptyTitle>
            <EmptyDescription>
              {allowed.edit ? "Use Export in the editor to render the video to an MP4 file" : "Editors of the brand can export the video"}
            </EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <ExportList brandId={brand.id} exports={exports} canEdit={allowed.edit} />
      )}

      <Pagination label="Export pages" page={page} pages={Math.ceil(meta.total / meta.per_page)} href={(n) => exportsPath(brand.id, project.id, n)} />
    </div>
  );
}
