import { Suspense } from "react";

import { copyProjectAtSize, deleteProject } from "@/app/video/actions";
import { ArtFrame } from "@/components/art/art-frame";
import { ArtShelf, ArtTile, artColumns } from "@/components/art/art-shelf";
import { ItemMenu } from "@/components/art/item-menu";
import { FilmIcon } from "@/components/icons";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, TilesPlaceholder } from "@/components/shell/placeholders";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { Pagination } from "@/components/ui/pagination";
import { NewProject } from "@/components/video/new-project";
import { formatDate } from "@/lib/brands/api";
import { getBrand } from "@/lib/brands/data";
import type { Page } from "@/lib/http";
import { pageOf } from "@/lib/page";
import { readMedia, videoRequest, type Media, type Project, type ProjectSummary } from "@/lib/video/api";
import { firstPicture } from "@/lib/video/poster";
import { videoFormats } from "@/lib/video/projects";
import { formatTime, readTimeline } from "@/lib/video/timeline";
import { unbroken } from "@/lib/utils";

const PER_PAGE = 24;

export default function VideoProjectsPage({ params, searchParams }: PageProps<"/video/[brandId]">) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-col gap-10">
          <HeaderPlaceholder action />
          <TilesPlaceholder tiles={6} className={artColumns} tile="aspect-4/3" />
        </div>
      }
    >
      <Projects params={params} searchParams={searchParams} />
    </Suspense>
  );
}

async function Projects({ params, searchParams }: Pick<PageProps<"/video/[brandId]">, "params" | "searchParams">) {
  const { brandId } = await params;
  const page = pageOf((await searchParams).page);
  const { brand, token, allowed } = await getBrand(brandId);
  const result = await videoRequest<Page<ProjectSummary>>(
    `/brands/${encodeURIComponent(brand.id)}/projects?sort=-updated_at&page=${page}&per_page=${PER_PAGE}`,
    { token },
  );
  // A brand created a moment ago may not have reached the video service yet.
  const listed = result.ok ? result.data : result.status === 404 ? { data: [], meta: { page, per_page: PER_PAGE, total: 0 } } : null;
  if (!listed) throw new Error("The videos could not be loaded");
  const { data: projects, meta } = listed;
  // Read once for all the pictures, while the list is already shown.
  const media = readMedia(brand.id, token);

  return (
    <div className="flex flex-col gap-10">
      <title>{`Videos, ${brand.name}, rlx media`}</title>
      <PageHeader title="Videos" description={`Reels, stories and clips cut from ${brand.name}'s files`}>
        {allowed.edit && projects.length > 0 && <NewProject brandId={brand.id} />}
      </PageHeader>

      {projects.length === 0 ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia><FilmIcon /></EmptyMedia>
            <EmptyTitle>{page > 1 ? "No videos on this page" : "No videos yet"}</EmptyTitle>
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
        <ArtShelf label="Videos">
          {projects.map((project) => (
            <ArtTile
              key={project.id}
              href={`/video/${brand.id}/${project.id}`}
              name={project.name}
              detail={`${formatTime(project.duration)}, ${unbroken(`${project.width} × ${project.height}`)}, ${unbroken(formatDate(project.updated_at))}`}
              menu={
                allowed.edit && (
                  <ItemMenu
                    copy={{
                      item: { name: project.name, width: project.width, height: project.height },
                      formats: videoFormats,
                      noun: "video",
                      description: "A new video with the same timeline and its texts resized for the new frame. This one stays as it is",
                      action: copyProjectAtSize.bind(null, brand.id, project.id),
                    }}
                    remove={{
                      title: `Delete ${project.name}`,
                      description: "The video is deleted for everyone who works on the brand. Its files stay in the brand's library. This cannot be undone",
                      confirm: "Delete video",
                      action: deleteProject.bind(null, brand.id, project.id),
                    }}
                  />
                )
              }
            >
              <Suspense fallback={<ArtFrame width={project.width} height={project.height} />}>
                <VideoArt project={project} media={media} token={token} />
              </Suspense>
            </ArtTile>
          ))}
        </ArtShelf>
      )}

      <Pagination label="Video pages" page={page} pages={Math.ceil(meta.total / meta.per_page)} href={(n) => `/video/${brand.id}?page=${n}`} />
    </div>
  );
}

/** A picture this large is not worth loading for a glance. */
const GLANCE_BYTES = 2 * 1024 * 1024;

/** What the video opens with. A listing has no timelines, so each one is read on its own. */
async function VideoArt({ project, media, token }: { project: ProjectSummary; media: Promise<Media[] | null>; token: string }) {
  const [read, files] = await Promise.all([videoRequest<Project>(`/projects/${encodeURIComponent(project.id)}`, { token }), media]);
  const id = read.ok ? firstPicture(readTimeline(read.data.document)) : null;
  const file = files?.find((m) => m.id === id);
  const address = `/dashboard/brands/${project.brand_id}/files/${id}`;
  const picture = file?.has_thumbnail ? `${address}/thumbnail` : file?.kind === "image" && file.size_bytes <= GLANCE_BYTES ? address : null;
  return (
    <ArtFrame width={project.width} height={project.height}>
      {picture ? (
        // A thumbnail, or a picture that is already small. On black, like the frame of the video.
        // eslint-disable-next-line @next/next/no-img-element
        <img src={picture} alt="" loading="lazy" className="size-full bg-black object-contain" />
      ) : (
        <span className="flex size-full items-center justify-center">
          <FilmIcon className="size-8 text-muted-foreground" />
        </span>
      )}
    </ArtFrame>
  );
}
