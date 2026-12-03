import { Suspense } from "react";
import Link from "next/link";
import { ChevronRightIcon } from "lucide-react";

import { GenerateForms, type SourceOption } from "@/components/ai/generate-forms";
import { JobList } from "@/components/ai/job-list";
import { BrandLogo } from "@/components/brands/brand-logo";
import { Shell } from "@/components/dashboard/shell";
import { buttonVariants } from "@/components/ui/button";
import { Empty, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Separator } from "@/components/ui/separator";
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
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Generate params={params} searchParams={searchParams} />
      </Suspense>
    </Shell>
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
  const pages = Math.max(1, Math.ceil(meta.total / meta.per_page));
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
          <span className="font-medium">Generate</span>
        </nav>
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Generate</h1>
          <p className="mt-1 text-sm text-pretty text-muted-foreground">
            Images, video clips and voice made from a prompt in {brand.name}&apos;s look, subtitles for the brand&apos;s videos and sound, and
            cutouts of the brand&apos;s images with the background removed. Results are saved to the brand&apos;s files
          </p>
        </div>
      </header>

      {allowed.edit ? (
        anyConfigured ? (
          <section aria-labelledby="new-heading" className="flex flex-col gap-4">
            <h2 id="new-heading" className="text-lg font-semibold">
              New
            </h2>
            <GenerateForms brandId={brand.id} capabilities={caps.data.kinds} sources={sourceOptions} images={imageOptions} />
            {(sources === null || images === null) && (
              <p className="text-sm text-destructive">The brand&apos;s files could not be loaded, so subtitles and cutouts cannot be started right now</p>
            )}
          </section>
        ) : (
          <p className="text-sm text-muted-foreground">
            Generation is not configured on this server: no provider is set for images, videos, voice, subtitles or cutouts, so nothing can be generated
          </p>
        )
      ) : (
        <p className="text-sm text-muted-foreground">Only the brand&apos;s owner and editors can generate. You can see and download the results</p>
      )}

      <Separator />

      <section aria-labelledby="jobs-heading" className="flex flex-col gap-6">
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <h2 id="jobs-heading" className="text-lg font-semibold">
            Generated
          </h2>
          <nav aria-label="Filter by kind" className="-mx-2 flex flex-wrap gap-1">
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

        {pages > 1 && (
          <nav aria-label="Pages" className="flex items-center justify-center gap-4">
            {page > 1 && (
              <Link href={generatePath(brand.id, { kind, page: page - 1 })} className={buttonVariants({ variant: "outline" })}>
                Previous
              </Link>
            )}
            <span className="text-sm text-muted-foreground tabular-nums">
              Page {page} of {pages}
            </span>
            {page < pages && (
              <Link href={generatePath(brand.id, { kind, page: page + 1 })} className={buttonVariants({ variant: "outline" })}>
                Next
              </Link>
            )}
          </nav>
        )}
      </section>
    </div>
  );
}

function FilterLink({ href, current, children }: { href: string; current: boolean; children: string }) {
  return (
    <Link href={href} aria-current={current ? "page" : undefined} className={buttonVariants({ variant: current ? "secondary" : "ghost", size: "sm" })}>
      {children}
    </Link>
  );
}
