import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";

import { restoreProjectVersion } from "@/app/video/actions";
import { HistoryIcon } from "@/components/icons";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { VersionList } from "@/components/versions/version-list";
import { VersionPreview } from "@/components/video/history/version-preview";
import { authRequest } from "@/lib/auth/api";
import type { Profile } from "@/lib/auth/profiles";
import { getBrand } from "@/lib/brands/data";
import type { Page } from "@/lib/http";
import { VERSIONS_PER_PAGE, isCurrent, midSentence, pickVersion, restoreText, savedBy, savedText } from "@/lib/versions";
import { readMedia, videoRequest, type Project } from "@/lib/video/api";
import { frameText, type ProjectVersion, type ProjectVersionSummary } from "@/lib/video/history";
import { missingClips, readTimeline } from "@/lib/video/timeline";

export default function HistoryPage({ params, searchParams }: PageProps<"/video/[brandId]/[projectId]/history">) {
  return (
    <Suspense
      fallback={
        <div className="flex flex-col gap-10">
          <HeaderPlaceholder />
          <ListPlaceholder title rows={5} className="xl:ml-auto xl:w-80" />
        </div>
      }
    >
      <Content params={params} searchParams={searchParams} />
    </Suspense>
  );
}

/** The names of the people who saved the versions, read from their public profiles. */
async function readNames(ids: string[], token: string) {
  const names = new Map<string, string>();
  const found = await Promise.all(ids.map((id) => authRequest<Profile>(`/users/${encodeURIComponent(id)}`, { token })));
  found.forEach((result, i) => {
    if (result.ok) names.set(ids[i], result.data.name);
  });
  return names;
}

async function Content({ params, searchParams }: PageProps<"/video/[brandId]/[projectId]/history">) {
  const { brandId, projectId } = await params;
  const query = await searchParams;
  const { brand, account, token, allowed } = await getBrand(brandId);
  const path = `/projects/${encodeURIComponent(projectId)}`;
  const [found, listed, media] = await Promise.all([
    videoRequest<Project>(path, { token }),
    videoRequest<Page<ProjectVersionSummary>>(`${path}/versions?per_page=${VERSIONS_PER_PAGE}`, { token }),
    readMedia(brand.id, token),
  ]);
  if (!found.ok) {
    if (found.status === 404 || found.status === 400) notFound();
    throw new Error("The video could not be loaded");
  }
  const project = found.data;
  if (project.brand_id !== brand.id) notFound();
  if (!listed.ok) throw new Error("The version history could not be loaded");
  const versions = listed.data.data;

  const chosen = pickVersion(versions, query.version);
  const [read, names] = await Promise.all([
    chosen ? videoRequest<ProjectVersion>(`${path}/versions/${chosen.id}`, { token }) : null,
    readNames([...new Set(versions.map((v) => v.saved_by))].filter((id) => id !== account.id), token),
  ]);
  if (read && !read.ok && read.status !== 404) throw new Error("The version could not be loaded");
  const shown = read?.ok ? read.data : null;
  const editor = `/video/${brand.id}/${project.id}`;
  const who = (v: ProjectVersionSummary) => savedBy(v.saved_by, account.id, names);
  // A version whose clips use files deleted since cannot come back; the service refuses it too.
  const missing = shown && media ? missingClips(readTimeline(shown.document), new Set(media.map((m) => m.id))).length : 0;

  return (
    <div className="flex flex-col gap-10">
      <title>{`History of ${project.name}, ${brand.name}, rlx media`}</title>
      <PageHeader
        title="Version history"
        description={`One person's saves within 10 minutes count as one version, and the newest 50 are kept`}
        back={{ href: editor, label: project.name }}
      />

      {versions.length === 0 ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia><HistoryIcon /></EmptyMedia>
            <EmptyTitle>No versions yet</EmptyTitle>
            <EmptyDescription>This video was last saved before the history existed. Its history starts with the next save</EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <div className="grid items-start gap-10 xl:grid-cols-[minmax(0,1fr)_20rem]">
          <section aria-label="The version shown" className="flex min-w-0 flex-col gap-5">
            {shown && chosen ? (
              <>
                <VersionPreview
                  // A fresh playhead for every version.
                  key={shown.id}
                  brandId={brand.id}
                  document={shown.document}
                  width={shown.width}
                  height={shown.height}
                  files={media}
                />
                <div className="flex flex-col gap-1">
                  <h2 className="text-lg font-semibold">
                    {isCurrent(chosen, project.version) ? "The video as it is now" : `Saved by ${midSentence(who(chosen))}`}
                  </h2>
                  <p className="text-sm text-muted-foreground tabular-nums">
                    {isCurrent(chosen, project.version) && `Saved by ${midSentence(who(chosen))}, `}
                    {savedText(chosen)}. {frameText(shown)}
                  </p>
                  {restoreText(chosen, versions) && <p className="text-sm text-muted-foreground tabular-nums">{restoreText(chosen, versions)}</p>}
                </div>
                {allowed.edit && !isCurrent(chosen, project.version) && (
                  missing > 0 ? (
                    <p className="text-sm text-muted-foreground">
                      This version uses {missing === 1 ? "a file" : "files"} no longer in the brand&apos;s library, so it cannot be restored
                    </p>
                  ) : (
                    <div>
                      <ConfirmButton
                        variant="outline"
                        harmless
                        title="Restore this version"
                        description={`${project.name} takes this version's frame, frame rate and timeline, and the editor opens on it. The current state stays in the history, so you can go back to it`}
                        confirm="Restore"
                        action={restoreProjectVersion.bind(null, brand.id, project.id, chosen.id, project.version)}
                      >
                        Restore this version
                      </ConfirmButton>
                    </div>
                  )
                )}
              </>
            ) : (
              <p className="text-sm text-muted-foreground">
                This version is no longer in the history.{" "}
                <Link href={`${editor}/history`} className="text-link underline-offset-4 hover:underline">
                  Show the newest
                </Link>
              </p>
            )}
          </section>

          <VersionList
            shown={chosen?.id}
            versions={versions.map((v) => ({
              id: v.id,
              href: `${editor}/history?version=${v.id}`,
              who: who(v),
              details: [savedText(v), frameText(v), ...(v.restored_from !== null ? ["Restored an earlier version"] : [])],
              current: isCurrent(v, project.version),
            }))}
          />
        </div>
      )}
    </div>
  );
}
