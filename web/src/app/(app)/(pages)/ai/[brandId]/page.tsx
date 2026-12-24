import { Suspense } from "react";
import Link from "next/link";

import { GenerateForms, type SourceOption } from "@/components/ai/generate-forms";
import { JobList } from "@/components/ai/job-list";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder } from "@/components/shell/placeholders";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Pagination } from "@/components/ui/pagination";
import { Skeleton } from "@/components/ui/skeleton";
import { aiRequest, type Capabilities, type Job } from "@/lib/ai/api";
import { generatePath, JOBS_PER_PAGE, kindPlurals, kinds, readJobQuery } from "@/lib/ai/jobs";
import { readImages, readSources } from "@/lib/ai/sources";
import { formatBytes } from "@/lib/brands/api";
import { getBrand } from "@/lib/brands/data";
import type { Page } from "@/lib/http";
import { formatTime } from "@/lib/video/timeline";

export default function GeneratePage({ params, searchParams }: PageProps<"/ai/[brandId]">) {
  return (
    <Suspense
      fallback={
        <div aria-hidden="true" className="flex flex-col gap-10">
          <HeaderPlaceholder />
          <Skeleton className="h-52 w-full rounded-2xl" />
        </div>
      }
    >
      <Generate params={params} searchParams={searchParams} />
    </Suspense>
  );
}

async function Generate({ params, searchParams }: Pick<PageProps<"/ai/[brandId]">, "params" | "searchParams">) {
  const { brandId } = await params;
  const { kind, page } = readJobQuery(await searchParams);
  const { brand, token, allowed } = await getBrand(brandId);

  const query = new URLSearchParams({ sort: "-created_at", page: String(page), per_page: String(JOBS_PER_PAGE) });
  if (kind) query.set("kind", kind);
  const [caps, listed, sources, images] = await Promise.all([
    aiRequest<Capabilities>("/capabilities", { token }),
    aiRequest<Page<Job>>(`/brands/${encodeURIComponent(brand.id)}/jobs?${query}`, { token }),
    allowed.edit ? readSources(brand.id, token) : Promise.resolve([]),
    allowed.edit ? readImages(brand.id, token) : Promise.resolve([]),
  ]);
  if (!caps.ok) throw new Error("The AI service could not be reached");
  // A brand created a moment ago may not have reached the AI service yet.
  const page_ = listed.ok ? listed.data : listed.status === 404 ? { data: [], meta: { page, per_page: JOBS_PER_PAGE, total: 0 } } : null;
  if (!page_) throw new Error("The jobs could not be loaded");
  const { data: jobs, meta } = page_;
  const anyConfigured = caps.data.kinds.some((k) => k.configured);

  const sourceOptions: SourceOption[] = (sources ?? []).map((r) => {
    const parts = [r.kind === "video" ? "video" : "sound"];
    if (r.duration_ms !== null) parts.push(formatTime(r.duration_ms));
    parts.push(formatBytes(r.size_bytes));
    return { id: r.id, label: `${r.name}, ${parts.join(", ")}` };
  });
  const imageOptions: SourceOption[] = (images ?? []).map((r) => {
    const parts = r.width !== null && r.height !== null ? [`${r.width} × ${r.height}`] : [];
    parts.push(formatBytes(r.size_bytes));
    return { id: r.id, label: `${r.name}, ${parts.join(", ")}` };
  });

  return (
    <div className="flex flex-col gap-10">
      <title>{`Generate, ${brand.name}, rlx media`}</title>
      <PageHeader
        title="Generate"
        description={`Images, clips and voice from a prompt in ${brand.name}'s look, subtitles, and cutouts of its images. Results land in the brand's files`}
      />

      {allowed.edit ? (
        anyConfigured ? (
          <section aria-label="New">
            <GenerateForms brandId={brand.id} capabilities={caps.data.kinds} sources={sourceOptions} images={imageOptions} />
            {(sources === null || images === null) && (
              <p role="alert" className="px-4 pt-2 text-xs text-destructive">
                The brand&apos;s files could not be loaded, so subtitles and cutouts cannot be started right now
              </p>
            )}
          </section>
        ) : (
          <p className="max-w-prose text-sm text-muted-foreground">
            Generation is not configured on this server: no provider is set for images, videos, voice, subtitles or cutouts, so nothing can be generated
          </p>
        )
      ) : (
        <p className="text-sm text-muted-foreground">Only the brand&apos;s owner and editors can generate. You can see and download the results</p>
      )}

      <section aria-labelledby="jobs-heading" className="flex flex-col gap-6 pt-4">
        <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
          <h2 id="jobs-heading" className="text-xl font-semibold">
            Generated
          </h2>
          <nav aria-label="Filter by kind" className="-mx-5 flex gap-1 overflow-x-auto px-5 [scrollbar-width:none] sm:mx-0 sm:-mr-3 sm:px-0">
            <FilterLink href={generatePath(brand.id)} current={!kind}>
              All
            </FilterLink>
            {kinds.map((k) => (
              <FilterLink key={k} href={generatePath(brand.id, { kind: k })} current={kind === k}>
                {kindPlurals[k]}
              </FilterLink>
            ))}
          </nav>
        </div>

        {jobs.length === 0 ? (
          <Empty className="py-16">
            <EmptyHeader>
              <EmptyTitle>{page > 1 ? "Nothing on this page" : kind ? `No ${kindPlurals[kind].toLowerCase()} yet` : "Nothing generated yet"}</EmptyTitle>
              <EmptyDescription>
                {allowed.edit ? "What you generate shows here with its progress, then lands in the brand's files" : "Editors of the brand can generate"}
              </EmptyDescription>
            </EmptyHeader>
          </Empty>
        ) : (
          <JobList brandId={brand.id} jobs={jobs} canEdit={allowed.edit} />
        )}

        <Pagination label="Pages of results" page={page} pages={Math.ceil(meta.total / meta.per_page)} href={(n) => generatePath(brand.id, { kind, page: n })} />
      </section>
    </div>
  );
}

function FilterLink({ href, current, children }: { href: string; current: boolean; children: string }) {
  return (
    <Link href={href} aria-current={current ? "page" : undefined} className={buttonVariants({ variant: current ? "secondary" : "ghost", size: "sm", className: "pointer-coarse:h-11" })}>
      {children}
    </Link>
  );
}
