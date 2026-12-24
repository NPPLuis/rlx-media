import { Suspense } from "react";
import Link from "next/link";
import { notFound } from "next/navigation";
import { ChevronRightIcon } from "lucide-react";

import { restoreDesignVersion } from "@/app/design/actions";
import { BrandLogo } from "@/components/brands/brand-logo";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { Shell } from "@/components/dashboard/shell";
import { BrandFontFaces } from "@/components/fonts/brand-font-faces";
import { TemplatePreview } from "@/components/gallery/template-preview";
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { authRequest } from "@/lib/auth/api";
import type { Profile } from "@/lib/auth/profiles";
import { getBrand } from "@/lib/brands/data";
import { readDocument } from "@/lib/design/scene";
import { designsRequest, type Design } from "@/lib/designs/api";
import type { Page } from "@/lib/http";
import { cn } from "@/lib/utils";
import { VERSIONS_PER_PAGE, isCurrent, midSentence, pickVersion, restoreText, savedBy, savedText, type VersionSummary } from "@/lib/versions";

type DesignVersion = VersionSummary & { design_id: string; document: Record<string, unknown> };

export default function HistoryPage({ params, searchParams }: PageProps<"/design/[brandId]/[designId]/history">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-96 w-full" />}>
        <Content params={params} searchParams={searchParams} />
      </Suspense>
    </Shell>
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
      <header className="flex flex-col gap-6">
        <nav aria-label="Breadcrumb" className="flex min-w-0 flex-wrap items-center gap-2 text-sm">
          <Link href={`/dashboard/brands/${brand.id}`} className="flex min-w-0 items-center gap-2 text-muted-foreground transition-colors hover:text-foreground">
            <BrandLogo brand={brand} size="xs" />
            <span className="truncate">{brand.name}</span>
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <Link href={`/design/${brand.id}`} className="text-muted-foreground transition-colors hover:text-foreground">
            Design
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <Link href={editor} className="min-w-0 truncate text-muted-foreground transition-colors hover:text-foreground">
            {design.name}
          </Link>
          <ChevronRightIcon aria-hidden="true" className="size-4 shrink-0 text-muted-foreground" />
          <span className="font-medium">History</span>
        </nav>
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Version history</h1>
          <p className="mt-1 text-sm text-pretty text-muted-foreground">
            The saved states of {design.name}. One person&apos;s saves within 10 minutes count as one version, and the newest 50 are kept
          </p>
        </div>
      </header>

      {versions.length === 0 ? (
        <Empty className="py-20">
          <EmptyHeader>
            <EmptyTitle>No versions yet</EmptyTitle>
            <EmptyDescription>This design was last saved before the history existed. Its history starts with the next save</EmptyDescription>
          </EmptyHeader>
        </Empty>
      ) : (
        <div className="grid gap-10 lg:grid-cols-[minmax(0,3fr)_minmax(0,2fr)]">
          <section aria-labelledby="shown-version" className="flex flex-col gap-4">
            {shown && chosen ? (
              <>
                <TemplatePreview
                  brandFonts
                  scene={readDocument(shown.document, shown.width, shown.height)}
                  width={shown.width}
                  height={shown.height}
                />
                <div className="flex flex-col gap-1">
                  <h2 id="shown-version" className="font-medium">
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
              <p id="shown-version" className="text-sm text-muted-foreground">
                This version is no longer in the history.{" "}
                <Link href={`${editor}/history`} className="text-foreground underline underline-offset-4">
                  Show the newest
                </Link>
              </p>
            )}
          </section>

          <section aria-labelledby="all-versions" className="flex flex-col gap-3">
            <h2 id="all-versions" className="font-medium">
              {versions.length === 1 ? "1 version" : `${versions.length} versions`}
            </h2>
            <ol className="-mx-3 flex flex-col">
              {versions.map((v) => {
                const selected = v.id === chosen?.id;
                return (
                  <li key={v.id}>
                    <Link
                      href={`${editor}/history?version=${v.id}`}
                      scroll={false}
                      aria-current={selected ? "page" : undefined}
                      className={cn(
                        "flex flex-col gap-0.5 rounded-lg px-3 py-2 text-sm transition-colors hover:bg-muted",
                        selected && "bg-muted",
                      )}
                    >
                      <span className="flex items-baseline justify-between gap-4">
                        <span className="truncate font-medium">{who(v)}</span>
                        {isCurrent(v, design.version) && <span className="shrink-0 text-xs text-muted-foreground">Current</span>}
                      </span>
                      <span className="text-muted-foreground tabular-nums">{savedText(v)}</span>
                      {v.restored_from !== null && <span className="text-muted-foreground">Restored an earlier version</span>}
                    </Link>
                  </li>
                );
              })}
            </ol>
          </section>
        </div>
      )}

      <div>
        <Link href={editor} className="text-sm text-muted-foreground transition-colors hover:text-foreground">
          Back to the editor
        </Link>
      </div>
    </div>
  );
}
