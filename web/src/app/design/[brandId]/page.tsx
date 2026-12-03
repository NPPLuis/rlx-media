import { Suspense } from "react";
import Link from "next/link";
import { ChevronRightIcon, Trash2Icon } from "lucide-react";

import { copyDesignAtSize, deleteDesign } from "@/app/design/actions";
import { BrandLogo } from "@/components/brands/brand-logo";
import { ConfirmButton } from "@/components/brands/confirm-button";
import { Shell } from "@/components/dashboard/shell";
import { CopyAtSize } from "@/components/forms/copy-at-size";
import { NewDesign } from "@/components/design/new-design";
import { Empty, EmptyContent, EmptyDescription, EmptyHeader, EmptyTitle } from "@/components/ui/empty";
import { Skeleton } from "@/components/ui/skeleton";
import { formatDate } from "@/lib/brands/api";
import { formats } from "@/lib/design/formats";
import { getBrand } from "@/lib/brands/data";
import { designsRequest, type DesignSummary } from "@/lib/designs/api";
import type { Page } from "@/lib/http";

export default function DesignsPage({ params }: PageProps<"/design/[brandId]">) {
  return (
    <Shell>
      <Suspense fallback={<Skeleton className="h-64 w-full" />}>
        <Designs params={params} />
      </Suspense>
    </Shell>
  );
}

async function Designs({ params }: Pick<PageProps<"/design/[brandId]">, "params">) {
  const { brandId } = await params;
  const { brand, token, allowed } = await getBrand(brandId);
  const result = await designsRequest<Page<DesignSummary>>(
    `/brands/${encodeURIComponent(brand.id)}/designs?sort=-updated_at&per_page=100`,
    { token },
  );
  if (!result.ok) throw new Error("The designs could not be loaded");
  const designs = result.data.data;

  return (
    <div className="flex flex-col gap-10">
      <title>{`Designs, ${brand.name}, rlx media`}</title>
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
          <span className="font-medium">Design</span>
        </nav>
        <div className="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight">Designs</h1>
            <p className="mt-1 text-sm text-muted-foreground">Posts, stories, slides and print pieces for {brand.name}</p>
          </div>
          {allowed.edit && designs.length > 0 && <NewDesign brandId={brand.id} />}
        </div>
      </header>

      {designs.length === 0 ? (
        <Empty className="py-20">
          <EmptyHeader>
            <EmptyTitle>No designs yet</EmptyTitle>
            <EmptyDescription>
              {allowed.edit
                ? "Start with a format, then draw with shapes, the pen and text, and place the brand's images"
                : "Editors of the brand can start one"}
            </EmptyDescription>
          </EmptyHeader>
          {allowed.edit && (
            <EmptyContent>
              <NewDesign brandId={brand.id} label="Create a design" />
            </EmptyContent>
          )}
        </Empty>
      ) : (
        <ul className="grid grid-cols-2 gap-x-6 gap-y-10 sm:grid-cols-3 lg:grid-cols-4">
          {designs.map((design) => (
            <li key={design.id} className="group relative flex flex-col gap-3">
              <Link href={`/design/${brand.id}/${design.id}`} className="flex flex-col gap-3 rounded-xl outline-none focus-visible:ring-3 focus-visible:ring-ring/50">
                <span className="flex aspect-square items-center justify-center rounded-xl bg-muted/50 p-6 transition-colors group-hover:bg-muted">
                  <span
                    aria-hidden="true"
                    className="max-h-full max-w-full rounded-sm bg-foreground/10 ring-1 ring-foreground/15"
                    style={{ aspectRatio: `${design.width} / ${design.height}`, width: design.width >= design.height ? "100%" : "auto", height: design.height > design.width ? "100%" : "auto" }}
                  />
                </span>
                <span className="flex flex-col gap-0.5">
                  <span className="truncate text-sm font-medium">{design.name}</span>
                  <span className="text-xs text-muted-foreground tabular-nums">
                    {design.width} × {design.height}, edited {formatDate(design.updated_at)}
                  </span>
                </span>
              </Link>
              {allowed.edit && (
                <div className="absolute top-2 right-2 flex gap-1 transition-opacity pointer-fine:opacity-0 pointer-fine:group-hover:opacity-100 pointer-fine:group-focus-within:opacity-100">
                  <CopyAtSize
                    item={{ name: design.name, width: design.width, height: design.height }}
                    formats={formats}
                    noun="design"
                    description="A new design with the layers refitted to the new artboard. This one stays as it is"
                    action={copyDesignAtSize.bind(null, brand.id, design.id)}
                  />
                  <ConfirmButton
                    variant="ghost"
                    size="icon-sm"
                    label={`Delete ${design.name}`}
                    title={`Delete ${design.name}`}
                    description="The design is deleted for everyone who works on the brand. This cannot be undone"
                    confirm="Delete design"
                    action={deleteDesign.bind(null, brand.id, design.id)}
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
