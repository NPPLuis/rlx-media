import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";

import { restoreDesignVersion } from "@/app/design/actions";
import { HistoryIcon } from "@/components/icons";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { BrandFontFaces } from "@/components/fonts/brand-font-faces";
import { TemplatePreview } from "@/components/gallery/template-preview";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, ListPlaceholder } from "@/components/shell/placeholders";
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { VersionList } from "@/components/versions/version-list";
import { authRequest } from "@/lib/auth/api";
import type { Profile } from "@/lib/auth/profiles";
import { getBrand } from "@/lib/brands/data";
import { readDocument } from "@/lib/design/scene";
import { designsRequest, type Design } from "@/lib/designs/api";
import type { Page } from "@/lib/http";
import { VERSIONS_PER_PAGE, isCurrent, midSentence, pickVersion, restoreText, savedBy, savedText, type VersionSummary } from "@/lib/versions";

type DesignVersion = VersionSummary & { design_id: string; document: Record<string, unknown> };

export default function HistoryPage({ params, searchParams }: PageProps<"/design/[brandId]/[designId]/history">) {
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

async function Content({ params, searchParams }: PageProps<"/design/[brandId]/[designId]/history">) {
  const { brandId, designId } = await params;
  const query = await searchParams;
  const { brand, account, token, allowed } = await getBrand(brandId);
  const path = `/designs/${encodeURIComponent(designId)}`;
  const [found, listed] = await Promise.all([
    designsRequest<Design>(path, { token }),
    designsRequest<Page<VersionSummary>>(`${path}/versions?per_page=${VERSIONS_PER_PAGE}`, { token }),
  ]);
  if (!found.ok) {
    if (found.status === 404) notFound();
    throw new Error("The design could not be loaded");
  }
  const design = found.data;
  if (design.brand_id !== brand.id) notFound();
  if (!listed.ok) throw new Error("The version history could not be loaded");
  const versions = listed.data.data;

  const chosen = pickVersion(versions, query.version);
  const [read, names] = await Promise.all([
    chosen ? designsRequest<DesignVersion>(`${path}/versions/${chosen.id}`, { token }) : null,
    readNames([...new Set(versions.map((v) => v.saved_by))].filter((id) => id !== account.id), token),
  ]);
  if (read && !read.ok && read.status !== 404) throw new Error("The version could not be loaded");
  const shown = read?.ok ? read.data : null;
  const editor = `/design/${brand.id}/${design.id}`;
  const who = (v: VersionSummary) => savedBy(v.saved_by, account.id, names);

  return (
    <div className="flex flex-col gap-10">
      <title>{`History of ${design.name}, ${brand.name}, rlx media`}</title>
      <BrandFontFaces brandId={brand.id} fonts={brand.fonts} />
      <PageHeader
        title="Version history"
        description={`One person's saves within 10 minutes count as one version, and the newest 50 are kept`}
        back={{ href: editor, label: design.name }}
      />

      {versions.length === 0 ? (
        <Empty className="py-16">
          <EmptyHeader>
            <EmptyMedia><HistoryIcon /></EmptyMedia>
            <EmptyTitle>No versions yet</EmptyTitle>
            <EmptyDescription>This design was last saved before the history existed. Its history starts with the next save</EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <div className="grid items-start gap-10 xl:grid-cols-[minmax(0,1fr)_20rem]">
          <section aria-label="The version shown" className="flex flex-col gap-5">
            {shown && chosen ? (
              <>
                <TemplatePreview
                  brandFonts
                  scene={readDocument(shown.document, shown.width, shown.height)}
                  width={shown.width}
                  height={shown.height}
                />
                <div className="flex flex-col gap-1">
                  <h2 className="text-lg font-semibold">
                    {isCurrent(chosen, design.version) ? "The design as it is now" : `Saved by ${midSentence(who(chosen))}`}
                  </h2>
                  <p className="text-sm text-muted-foreground tabular-nums">
                    {isCurrent(chosen, design.version) && `Saved by ${midSentence(who(chosen))}, `}
                    {savedText(chosen)}. {shown.width} × {shown.height} px
                  </p>
                  {restoreText(chosen, versions) && <p className="text-sm text-muted-foreground tabular-nums">{restoreText(chosen, versions)}</p>}
                </div>
                {allowed.edit && !isCurrent(chosen, design.version) && (
                  <div>
                    <ConfirmButton
                      variant="outline"
                      harmless
                      title="Restore this version"
                      description={`${design.name} takes this version's size and content, and the editor opens on it. The current state stays in the history, so you can go back to it`}
                      confirm="Restore"
                      action={restoreDesignVersion.bind(null, brand.id, design.id, chosen.id, design.version)}
                    >
                      Restore this version
                    </ConfirmButton>
                  </div>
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
              details: [savedText(v), ...(v.restored_from !== null ? ["Restored an earlier version"] : [])],
              current: isCurrent(v, design.version),
            }))}
          />
        </div>
      )}
    </div>
  );
}
