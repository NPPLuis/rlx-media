import { Suspense } from "react";

import { BrandsIcon } from "@/components/icons";
import { StatList, type Stat } from "@/components/brands/stat-list";
import { BrandGrid, brandGrid, brandTile } from "@/components/dashboard/brand-grid";
import { BrandSelect } from "@/components/dashboard/brand-select";
import { NewBrand } from "@/components/dashboard/new-brand";
import { PageHeader } from "@/components/shell/page-header";
import { HeaderPlaceholder, TilesPlaceholder } from "@/components/shell/placeholders";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from "@/components/ui/empty";
import { Pagination } from "@/components/ui/pagination";
import { Skeleton } from "@/components/ui/skeleton";
import { requireAccount } from "@/lib/auth/session";
import { brandsRequest, formatBytes, type Brand, type BrandSummary, type Stats } from "@/lib/brands/api";
import type { Page } from "@/lib/http";

const PER_PAGE = 24;

export default function DashboardPage({ searchParams }: PageProps<"/dashboard">) {
  return (
    <Suspense fallback={<Placeholder />}>
      <Overview searchParams={searchParams} />
    </Suspense>
  );
}

function one(value: string | string[] | undefined) {
  return Array.isArray(value) ? value[0] : value;
}

async function Overview({ searchParams }: Pick<PageProps<"/dashboard">, "searchParams">) {
  const params = await searchParams;
  const page = Math.max(1, Number.parseInt(one(params.page) ?? "1", 10) || 1);
  const selected = one(params.brand);
  const { token } = await requireAccount();

  const [list, options] = await Promise.all([
    brandsRequest<Page<BrandSummary>>(`/brands?sort=name&page=${page}&per_page=${PER_PAGE}`, { token }),
    brandsRequest<Page<BrandSummary>>("/brands?sort=name&per_page=100", { token }),
  ]);
  if (!list.ok || !options.ok) {
    throw new Error("The brands could not be loaded");
  }

  const { data: brands, meta } = list.data;
  const choices = options.data.data;
  const current = selected ? choices.find((b) => b.id === selected) : undefined;

  if (meta.total === 0) {
    return (
      <Empty className="py-24">
        <EmptyHeader>
          <EmptyMedia><BrandsIcon /></EmptyMedia>
          <EmptyTitle level={1}>No brands yet</EmptyTitle>
          <EmptyDescription>
            A brand keeps its logo, colors, description and files in one place. Create one, or ask someone to add you
            to theirs
          </EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <NewBrand label="Create a brand" />
        </EmptyContent>
      </Empty>
    );
  }

  return (
    <div className="flex flex-col gap-16">
      <section className="flex flex-col gap-10">
        <PageHeader title="Brands" count={meta.total}>
          <NewBrand />
        </PageHeader>
        <BrandGrid brands={brands} />
        <Pagination label="Brand pages" page={page} pages={Math.ceil(meta.total / meta.per_page)} href={(n) => `/dashboard?page=${n}`} />
      </section>

      <section aria-label="Totals" className="flex flex-col gap-6">
        <div className="flex min-h-9 items-center justify-between gap-4">
          <h2 className="text-xl font-semibold">Totals</h2>
          <BrandSelect brands={choices} selected={current?.id ?? "all"} />
        </div>
        <Suspense key={current?.id ?? "all"} fallback={<StatsPlaceholder />}>
          <Figures token={token} brandId={current?.id} />
        </Suspense>
      </section>
    </div>
  );
}

/** Totals across every brand, or the figures of the one brand that is selected. */
async function Figures({ token, brandId }: { token: string; brandId?: string }) {
  let stats: Stat[];
  if (brandId) {
    const result = await brandsRequest<Brand>(`/brands/${encodeURIComponent(brandId)}`, { token });
    if (!result.ok) throw new Error("The brand could not be loaded");
    const brand = result.data;
    stats = [
      { label: "Files", value: brand.resource_count.toLocaleString("en-GB") },
      { label: "Storage", value: formatBytes(brand.storage_bytes) },
      { label: "People", value: brand.collaborator_count.toLocaleString("en-GB") },
      { label: "Colors", value: brand.colors.length.toLocaleString("en-GB") },
    ];
  } else {
    const result = await brandsRequest<Stats>("/stats", { token });
    if (!result.ok) throw new Error("The figures could not be loaded");
    const totals = result.data;
    stats = [
      { label: "Brands", value: totals.brands.toLocaleString("en-GB") },
      { label: "Files", value: totals.resources.toLocaleString("en-GB") },
      { label: "Storage", value: formatBytes(totals.storage_bytes) },
      { label: "Collaborators", value: totals.collaborators.toLocaleString("en-GB") },
    ];
  }
  return <StatList stats={stats} />;
}

function StatsPlaceholder() {
  return (
    <div className="grid grid-cols-2 gap-x-6 gap-y-8 sm:grid-cols-4" aria-hidden="true">
      {[0, 1, 2, 3].map((i) => (
        <div key={i} className="flex flex-col gap-2">
          <Skeleton className="h-4 w-16" />
          <Skeleton className="h-9 w-20" />
        </div>
      ))}
    </div>
  );
}

function Placeholder() {
  return (
    <div className="flex flex-col gap-10">
      <HeaderPlaceholder action />
      <TilesPlaceholder tiles={3} className={brandGrid} tile={brandTile} />
    </div>
  );
}
